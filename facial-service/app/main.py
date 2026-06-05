import logging
import threading
import time
import uuid
from contextlib import asynccontextmanager

from fastapi import Depends, FastAPI, HTTPException, Request
from fastapi.responses import JSONResponse

from .config import get_settings
from .deepface_service import DeepFaceService, FaceServiceError
from .schemas import DetectResponse, EnrollResponse, ImagePayload, ReadyResponse, VerifyPayload, VerifyResponse
from .security import require_internal_secret

logging.basicConfig(level=logging.INFO, format="%(asctime)s %(levelname)s service=facial %(message)s")
logger = logging.getLogger("facial-service")

_ready_state = {
    "status": "warming_up",
    "model_loaded": False,
    "detector_loaded": False,
    "error": "",
}
_ready_lock = threading.Lock()


def _set_ready_state(**updates) -> None:
    with _ready_lock:
        _ready_state.update(updates)


def _get_ready_state() -> dict:
    with _ready_lock:
        return dict(_ready_state)


def service() -> DeepFaceService:
    return DeepFaceService(get_settings())


def warmup_models() -> None:
    settings = get_settings()
    logger.info("[ACRUX FACIAL] Inicializando serviço facial. model=%s detector=%s", settings.model, settings.detector_backend)
    try:
        service().warmup()
        _set_ready_state(status="ready", model_loaded=True, detector_loaded=True, error="")
        logger.info("[ACRUX FACIAL] Serviço facial iniciado com sucesso.")
        logger.info("[ACRUX FACIAL] Porta: 8090")
        logger.info("[ACRUX FACIAL] Status: pronto para receber requisições.")
    except FaceServiceError as exc:
        _set_ready_state(status="error", model_loaded=False, detector_loaded=False, error=exc.message)
        logger.exception("[ACRUX FACIAL] Falha ao iniciar serviço facial. error=%s", exc.message)


@asynccontextmanager
async def lifespan(_: FastAPI):
    thread = threading.Thread(target=warmup_models, name="deepface-warmup", daemon=True)
    thread.start()
    yield


app = FastAPI(title="Acrux OS Facial API", version="0.1.0", lifespan=lifespan)


@app.middleware("http")
async def safe_logging(request: Request, call_next):
    request_id = request.headers.get("X-Request-ID") or str(uuid.uuid4())
    started_at = time.perf_counter()
    response = await call_next(request)
    response.headers["X-Request-ID"] = request_id
    if request.url.path not in {"/health", "/ready"}:
        logger.info(
            "request concluída request_id=%s method=%s path=%s status=%s duration_ms=%s",
            request_id,
            request.method,
            request.url.path,
            response.status_code,
            round((time.perf_counter() - started_at) * 1000),
        )
    return response


@app.get("/health")
def health() -> dict[str, str]:
    return {"status": "ok"}


@app.get("/ready", response_model=ReadyResponse)
def ready():
    state = _get_ready_state()
    if state["status"] != "ready":
        return JSONResponse(
            status_code=503,
            content={"status": state["status"], "error": state.get("error", "")},
        )
    return ReadyResponse(status="ready", model_loaded=True, detector_loaded=True)


def require_ready() -> None:
    state = _get_ready_state()
    if state["status"] != "ready":
        raise HTTPException(status_code=503, detail="serviço facial ainda está carregando")


@app.post("/v1/face/detect", response_model=DetectResponse, dependencies=[Depends(require_internal_secret), Depends(require_ready)])
def detect(payload: ImagePayload, facial: DeepFaceService = Depends(service)) -> DetectResponse:
    try:
        count = facial.detect(payload.image_base64)
        return DetectResponse(face_detected=count == 1, face_count=count)
    except FaceServiceError as exc:
        raise HTTPException(status_code=exc.status_code, detail=exc.message) from exc


@app.post("/v1/face/enroll", response_model=EnrollResponse, dependencies=[Depends(require_internal_secret), Depends(require_ready)])
def enroll(payload: ImagePayload, facial: DeepFaceService = Depends(service)) -> EnrollResponse:
    settings = get_settings()
    try:
        result = facial.enroll(payload.image_base64)
        logger.info("enroll success model=%s detector=%s face_detected=true", result.model, result.detector_backend)
        return EnrollResponse(
            face_detected=True,
            face_count=1,
            embedding=result.embedding,
            model=result.model,
            detector_backend=result.detector_backend,
        )
    except FaceServiceError as exc:
        logger.info("enroll failed model=%s detector=%s face_detected=false", settings.model, settings.detector_backend)
        raise HTTPException(status_code=exc.status_code, detail=exc.message) from exc


@app.post("/v1/face/represent", response_model=EnrollResponse, dependencies=[Depends(require_internal_secret), Depends(require_ready)])
def represent(payload: ImagePayload, facial: DeepFaceService = Depends(service)) -> EnrollResponse:
    settings = get_settings()
    try:
        result = facial.enroll(payload.image_base64)
        return EnrollResponse(
            face_detected=True,
            face_count=1,
            embedding=result.embedding,
            model=result.model,
            detector_backend=result.detector_backend,
        )
    except FaceServiceError as exc:
        logger.info("represent failed model=%s detector=%s", settings.model, settings.detector_backend)
        raise HTTPException(status_code=exc.status_code, detail=exc.message) from exc


@app.post("/v1/face/verify", response_model=VerifyResponse, dependencies=[Depends(require_internal_secret), Depends(require_ready)])
def verify(payload: VerifyPayload, facial: DeepFaceService = Depends(service)) -> VerifyResponse:
    settings = get_settings()
    metric = payload.distance_metric or settings.distance_metric
    try:
        verified, distance, threshold = facial.verify(payload.image_base64, payload.stored_embedding, metric)
        logger.info("verify success model=%s detector=%s distance=%.6f threshold=%.6f", settings.model, settings.detector_backend, distance, threshold)
        confidence = max(0.0, min(1.0, 1.0 - (distance / threshold))) if threshold > 0 else 0.0
        return VerifyResponse(
            verified=verified,
            distance=distance,
            threshold=threshold,
            face_detected=True,
            confidence=confidence,
        )
    except FaceServiceError as exc:
        logger.info("verify failed model=%s detector=%s threshold=%.6f", settings.model, settings.detector_backend, settings.verify_threshold)
        raise HTTPException(status_code=exc.status_code, detail=exc.message) from exc
