import pytest
from fastapi.testclient import TestClient

from app import main


@pytest.fixture
def ready_client():
    main._set_ready_state(status="ready", model_loaded=True, detector_loaded=True, error="")
    yield TestClient(main.app)
    main._set_ready_state(status="warming_up", model_loaded=False, detector_loaded=False, error="")


def test_health_ok():
    client = TestClient(main.app)
    response = client.get("/health")
    assert response.status_code == 200
    assert response.json() == {"status": "ok"}


def test_detect_rejects_request_during_warmup():
    main._set_ready_state(status="warming_up", model_loaded=False, detector_loaded=False, error="")
    client = TestClient(main.app)
    response = client.post("/v1/face/detect", json={}, headers={"X-Internal-Secret": "dev_facial_internal_secret"})
    assert response.status_code == 503


def test_detect_rejects_missing_image(ready_client):
    response = ready_client.post("/v1/face/detect", json={}, headers={"X-Internal-Secret": "dev_facial_internal_secret"})
    assert response.status_code == 422


def test_verify_rejects_missing_stored_embedding(ready_client):
    response = ready_client.post(
        "/v1/face/verify",
        json={"image_base64": "invalid"},
        headers={"X-Internal-Secret": "dev_facial_internal_secret"},
    )
    assert response.status_code == 422
