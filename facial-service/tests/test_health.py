from fastapi.testclient import TestClient

from app.main import app


def test_health_ok():
    client = TestClient(app)
    response = client.get("/health")
    assert response.status_code == 200
    assert response.json() == {"status": "ok"}


def test_detect_rejects_missing_image():
    client = TestClient(app)
    response = client.post("/v1/face/detect", json={}, headers={"X-Internal-Secret": "dev_facial_internal_secret"})
    assert response.status_code == 422


def test_verify_rejects_missing_stored_embedding():
    client = TestClient(app)
    response = client.post(
        "/v1/face/verify",
        json={"image_base64": "invalid"},
        headers={"X-Internal-Secret": "dev_facial_internal_secret"},
    )
    assert response.status_code == 422
