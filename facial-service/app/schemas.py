from pydantic import AliasChoices, BaseModel, ConfigDict, Field


class ImagePayload(BaseModel):
    model_config = ConfigDict(populate_by_name=True)

    image_base64: str = Field(
        min_length=1,
        validation_alias=AliasChoices("image_base64", "imageBase64"),
    )


class VerifyPayload(ImagePayload):
    stored_embedding: list[float] = Field(min_length=1)
    model: str | None = None
    detector_backend: str | None = None
    distance_metric: str | None = None


class DetectResponse(BaseModel):
    face_detected: bool
    face_count: int


class EnrollResponse(BaseModel):
    face_detected: bool
    face_count: int = 1
    embedding: list[float]
    model: str
    detector_backend: str


class VerifyResponse(BaseModel):
    verified: bool
    distance: float
    threshold: float
    face_detected: bool
    confidence: float


class ReadyResponse(BaseModel):
    status: str
    model_loaded: bool = False
    detector_loaded: bool = False
