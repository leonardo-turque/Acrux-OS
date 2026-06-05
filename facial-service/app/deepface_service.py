import base64
import binascii
import logging
from dataclasses import dataclass

import cv2
import numpy as np
from deepface import DeepFace

from .config import Settings

logger = logging.getLogger("facial-service")


class FaceServiceError(Exception):
    def __init__(self, message: str, status_code: int = 422):
        super().__init__(message)
        self.message = message
        self.status_code = status_code


@dataclass
class FaceEmbedding:
    embedding: list[float]
    model: str
    detector_backend: str


class DeepFaceService:
    def __init__(self, settings: Settings):
        self.settings = settings

    def detect(self, image_base64: str) -> int:
        image = self._decode_image(image_base64)
        self._validate_quality(image)
        faces = self._extract_faces(image)
        return len(faces)

    def enroll(self, image_base64: str) -> FaceEmbedding:
        image = self._decode_image(image_base64)
        self._validate_quality(image)
        faces = self._extract_faces(image)
        if len(faces) == 0:
            raise FaceServiceError("nenhum rosto detectado")
        if len(faces) > 1:
            raise FaceServiceError("mais de um rosto detectado")

        embedding = self._represent(image)
        return FaceEmbedding(
            embedding=embedding,
            model=self.settings.model,
            detector_backend=self.settings.detector_backend,
        )

    def verify(self, image_base64: str, stored_embedding: list[float], distance_metric: str | None = None) -> tuple[bool, float, float]:
        if not stored_embedding:
            raise FaceServiceError("template facial ausente", status_code=400)
        current = self.enroll(image_base64).embedding
        metric = distance_metric or self.settings.distance_metric
        distance = self._distance(current, stored_embedding, metric)
        threshold = self.settings.verify_threshold
        return distance <= threshold, distance, threshold

    def warmup(self) -> None:
        dummy = np.zeros((224, 224, 3), dtype=np.uint8)
        try:
            DeepFace.build_model(self.settings.model)
            DeepFace.extract_faces(
                img_path=dummy,
                detector_backend=self.settings.detector_backend,
                enforce_detection=False,
                align=True,
            )
            DeepFace.represent(
                img_path=dummy,
                model_name=self.settings.model,
                detector_backend=self.settings.detector_backend,
                enforce_detection=False,
                align=True,
            )
        except Exception as exc:
            raise FaceServiceError("falha ao carregar modelos faciais", status_code=503) from exc

    def _decode_image(self, image_base64: str) -> np.ndarray:
        raw = image_base64.strip()
        if not raw:
            raise FaceServiceError("imagem facial obrigatória", status_code=400)
        if "," in raw and raw.lower().startswith("data:image"):
            raw = raw.split(",", 1)[1]
        try:
            image_bytes = base64.b64decode(raw, validate=True)
        except (binascii.Error, ValueError) as exc:
            raise FaceServiceError("imagem inválida", status_code=400) from exc

        data = np.frombuffer(image_bytes, dtype=np.uint8)
        image = cv2.imdecode(data, cv2.IMREAD_COLOR)
        if image is None:
            raise FaceServiceError("imagem inválida", status_code=400)
        return image

    def _validate_quality(self, image: np.ndarray) -> None:
        gray = cv2.cvtColor(image, cv2.COLOR_BGR2GRAY)
        laplacian_variance = float(cv2.Laplacian(gray, cv2.CV_64F).var())
        if laplacian_variance < self.settings.min_laplacian_variance:
            raise FaceServiceError("qualidade da imagem insuficiente")

    def _extract_faces(self, image: np.ndarray) -> list:
        try:
            faces = DeepFace.extract_faces(
                img_path=image,
                detector_backend=self.settings.detector_backend,
                enforce_detection=True,
                align=True,
            )
        except Exception:
            logger.info("detector principal não encontrou rosto; usando fallback", extra={"detector": self.settings.fallback_detector_backend})
            try:
                faces = DeepFace.extract_faces(
                    img_path=image,
                    detector_backend=self.settings.fallback_detector_backend,
                    enforce_detection=True,
                    align=True,
                )
            except Exception:
                return []

        valid_faces = []
        for face in faces:
            raw_confidence = face.get("confidence")
            confidence_ok = raw_confidence is None or float(raw_confidence or 0) > 0
            area = face.get("facial_area") or {}
            width = int(area.get("w") or 0)
            height = int(area.get("h") or 0)
            if confidence_ok and width >= 40 and height >= 40:
                valid_faces.append(face)
        return valid_faces

    def _represent(self, image: np.ndarray) -> list[float]:
        try:
            result = DeepFace.represent(
                img_path=image,
                model_name=self.settings.model,
                detector_backend=self.settings.detector_backend,
                enforce_detection=True,
                align=True,
            )
        except Exception as exc:
            raise FaceServiceError("nenhum rosto detectado") from exc

        if not result:
            raise FaceServiceError("nenhum rosto detectado")
        embedding = result[0].get("embedding")
        if not embedding:
            raise FaceServiceError("embedding facial inválido")
        return [float(value) for value in embedding]

    def _distance(self, current: list[float], stored: list[float], metric: str) -> float:
        if len(current) != len(stored):
            raise FaceServiceError("template facial incompatível", status_code=400)
        current_array = np.array(current, dtype=np.float64)
        stored_array = np.array(stored, dtype=np.float64)
        if metric == "cosine":
            denominator = np.linalg.norm(current_array) * np.linalg.norm(stored_array)
            if denominator == 0:
                return 1.0
            cosine = float(np.dot(current_array, stored_array) / denominator)
            return float(1 - cosine)
        if metric == "euclidean":
            return float(np.linalg.norm(current_array - stored_array))
        raise FaceServiceError("métrica facial inválida", status_code=400)
