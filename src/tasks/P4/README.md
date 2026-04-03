# П4 — WebSocket чат (Go) + Python клиент

## Go сервер
```bash
cd src/tasks/P4/go_ws
go run .
```
Сервер поднимается на `ws://localhost:8090/ws`.

## Python клиент
```bash
cd src/tasks/P4/python_client
python client.py "привет"
```

Можно указать имя:
```bash
set WS_NAME=ivan
python client.py "hello"
```

Тесты:
- `tests/test_p4.py`
