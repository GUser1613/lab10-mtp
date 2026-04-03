# Бенчмарки (FastAPI vs Gin)

Задание М6 требует сравнить скорость ответа под нагрузкой. Ниже сценарии для `wrk` и `ab`.

## Подготовка
1. Запустите Go:
```bash
cd src/tasks/M4/go_service
GO_PORT=8080 go run .
```
2. Запустите FastAPI:
```bash
cd src/tasks/M4/python_service
python -m uvicorn main:app --port 8000
```

## wrk
```bash
wrk -t4 -c100 -d15s http://localhost:8080/ping
wrk -t4 -c100 -d15s http://localhost:8000/ping
```

## ab
```bash
ab -n 5000 -c 100 http://localhost:8080/ping
ab -n 5000 -c 100 http://localhost:8000/ping
```

## Шаблон результата
Заполните числа после запуска тестов.

| Сервис | Инструмент | RPS | p50 | p95 |
|--------|------------|-----|-----|-----|
| Gin    | wrk        |     |     |     |
| FastAPI| wrk        |     |     |     |
| Gin    | ab         |     |     |     |
| FastAPI| ab         |     |     |     |

## Сравнение памяти (П6)
Скрипт: `benchmarks/compare_memory.py`
```bash
python benchmarks/compare_memory.py
```
