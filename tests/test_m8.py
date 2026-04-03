import json
from pathlib import Path


def test_m8_openapi_json_valid():
    path = Path("src/tasks/M4/go_service/openapi.json")
    data = json.loads(path.read_text(encoding="utf-8"))
    assert data.get("openapi")
