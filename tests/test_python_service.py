import json

import httpx
from fastapi.testclient import TestClient

from src.tasks.M4.python_service.main import app


def _mock_transport(request: httpx.Request) -> httpx.Response:
    if request.url.path == "/ping":
        return httpx.Response(200, json={"message": "pong", "time": "2024-01-01T00:00:00Z"})
    if request.url.path == "/sum":
        data = json.loads(request.content.decode("utf-8"))
        return httpx.Response(200, json={"sum": sum(data["numbers"])})
    if request.url.path == "/profile/score":
        data = json.loads(request.content.decode("utf-8"))
        avg = sum(data["scores"]) / len(data["scores"])
        return httpx.Response(200, json={"user_id": data["user"]["id"], "name": data["user"]["name"], "score": avg})
    return httpx.Response(404, json={"error": "not found"})


def test_ping_proxy():
    app.state.go_transport = httpx.MockTransport(_mock_transport)
    with TestClient(app) as client:
        res = client.get("/ping")
        assert res.status_code == 200
        assert res.json()["go"]["message"] == "pong"


def test_sum_proxy():
    app.state.go_transport = httpx.MockTransport(_mock_transport)
    with TestClient(app) as client:
        res = client.post("/sum", json={"numbers": [1, 2, 3, 4]})
        assert res.status_code == 200
        assert res.json()["sum"] == 10


def test_profile_score_proxy():
    app.state.go_transport = httpx.MockTransport(_mock_transport)
    with TestClient(app) as client:
        res = client.post(
            "/profile/score",
            json={"user": {"id": 7, "name": "Ivan"}, "scores": [3.0, 5.0]},
        )
        assert res.status_code == 200
        assert res.json()["user_id"] == 7
    assert res.json()["score"] == 4.0


def test_sum_validation_error():
    app.state.go_transport = httpx.MockTransport(_mock_transport)
    with TestClient(app) as client:
        res = client.post("/sum", json={"numbers": []})
        assert res.status_code == 422


def test_profile_score_validation_error():
    app.state.go_transport = httpx.MockTransport(_mock_transport)
    with TestClient(app) as client:
        res = client.post("/profile/score", json={"user": {"id": 1, "name": "Ivan"}, "scores": []})
        assert res.status_code == 422


def test_proxy_error_passthrough():
    def _error_transport(request: httpx.Request) -> httpx.Response:
        return httpx.Response(400, json={"error": "bad request"})

    app.state.go_transport = httpx.MockTransport(_error_transport)
    with TestClient(app) as client:
        res = client.post("/sum", json={"numbers": [1]})
        assert res.status_code == 400
