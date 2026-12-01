# dbms-2026-hw5-object-storage

ДЗ 5. Объектные хранилища (S3, MinIO) — курс «Системы управления базами данных».

Дедлайн сдачи: 06.12.2026 20:59. Устная защита: 07.12 – 18.12.

Условие — `task.pdf`. Стенд из задания: `compose.yaml`, `helper.py`, `check.py`, `worker/`.

**Вся работа выполнена в [`solution.ipynb`](solution.ipynb)**: этапы по порядку, команды `mc`, boto3 и проверки `helper check`. REST API — в `api/`.

Видео прогона: https://drive.google.com/file/d/1amcitwCgDVTcs91ZWqeD6bfnUE2Got07/view

## Стенд

```bash
docker compose build --no-cache
docker compose up -d
docker compose run --rm helper reset
```

## REST API

Go, `api/`: `main.go` (конфиг, маршруты, проверка `X-API-Key`) и по файлу на ручку.

```bash
go run ./api
```

Слушает `0.0.0.0:8000`, S3 — `localhost:9000`, бакет `docvault`. Переопределяется через `ADDR`, `S3_ENDPOINT`, `S3_ACCESS_KEY`, `S3_SECRET_KEY`, `S3_BUCKET`.

| Метод | Путь | Файл |
|---|---|---|
| POST | `/api/v1/documents` | `api/upload_document.go` |
| GET | `/api/v1/documents` | `api/list_documents.go` |
| GET | `/api/v1/documents/{doc_id}/url` | `api/document_url.go` |
| POST | `/api/v1/analytics/rebuild` | `api/rebuild_analytics.go` |

## Проверка

```bash
docker compose run --rm helper check all
```
