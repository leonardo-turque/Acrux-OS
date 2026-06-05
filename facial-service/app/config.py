from functools import lru_cache
from pydantic import BaseModel
import os
from pathlib import Path


def env_value(name: str, default: str) -> str:
    value = os.getenv(name)
    if value is not None and value.strip() != "":
        return value.strip()
    file_path = os.getenv(f"{name}_FILE")
    if file_path and file_path.strip():
        return Path(file_path.strip()).read_text(encoding="utf-8").strip()
    return default


def env_required(name: str) -> str:
    value = env_value(name, "")
    if value == "":
        raise RuntimeError(f"{name} is required")
    return value


class Settings(BaseModel):
    host: str = env_value("FACIAL_API_HOST", "127.0.0.1")
    port: int = int(env_value("FACIAL_API_PORT", "8090"))
    internal_secret: str = env_required("FACIAL_API_SECRET")
    model: str = env_value("FACIAL_MODEL", "ArcFace")
    detector_backend: str = env_value("FACIAL_DETECTOR_BACKEND", "retinaface")
    fallback_detector_backend: str = env_value("FACIAL_FALLBACK_DETECTOR_BACKEND", "opencv")
    distance_metric: str = env_value("FACIAL_DISTANCE_METRIC", "cosine")
    verify_threshold: float = float(env_value("FACIAL_VERIFY_THRESHOLD", "0.68"))
    min_laplacian_variance: float = float(env_value("FACIAL_MIN_LAPLACIAN_VARIANCE", "35"))


@lru_cache
def get_settings() -> Settings:
    return Settings()
