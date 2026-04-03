# Лабораторная работа №10 — Веб-разработка: FastAPI vs Gin

Студент: Новохатский Иван, группа 220032-11

Вариант: 4 (задания 4, 6, 8, П4, П6)

## Описание
Проект содержит два сервиса (в папке задания М4):
- Go + Gin — простой REST API.
- Python + FastAPI — сервис, который вызывает Go-сервис по HTTP.

Задания варианта:
- М4: FastAPI вызывает Go-сервис через HTTP.
- М6: сравнение скорости ответа FastAPI и Gin под нагрузкой.
- М8: документация Swagger/OpenAPI для обоих сервисов.
- П4: WebSocket чат на Go + подключение из Python.
- П6: тесты производительности и сравнение потребления памяти.

## Структура
- `src/tasks/M4/go_service` — Go Gin сервис.
- `src/tasks/M4/python_service` — FastAPI сервис.
- `tests` — тесты FastAPI.
- `benchmarks` — инструкции и скрипты для нагрузки.
- `src/tasks/M4` — описание задания М4.
- `src/tasks/M6` — описание задания М6.
- `src/tasks/M8` — описание задания М8.
- `src/tasks/P4` — описание задания П4.
- `src/tasks/P6` — описание задания П6.

## Запуск Go-сервиса
```bash
cd src/tasks/M4/go_service
GO_PORT=8080 go run .
```

Документация:
- OpenAPI JSON: `http://localhost:8080/openapi.json`
- Swagger UI: `http://localhost:8080/docs`

## Запуск FastAPI
```bash
cd src/tasks/M4/python_service
python -m venv .venv
.venv\Scripts\activate
pip install -r ..\..\..\requirements.txt
python -m uvicorn main:app --port 8000
```

Документация FastAPI:
- Swagger UI: `http://localhost:8000/docs`
- OpenAPI JSON: `http://localhost:8000/openapi.json`

## Примеры запросов
```bash
curl -X POST http://localhost:8080/sum -H "Content-Type: application/json" -d "{\"numbers\":[1,2,3]}"
curl -X POST http://localhost:8000/sum -H "Content-Type: application/json" -d "{\"numbers\":[1,2,3]}"
```

## Тесты
```bash
pytest -q
```
Тесты по заданиям находятся в `tests/`:
- `tests/test_m4.py`
- `tests/test_m6.py`
- `tests/test_m8.py`
- `tests/test_p4.py`
- `tests/test_p6.py`

## Бенчмарки
Инструкции: `benchmarks/README.md`.
