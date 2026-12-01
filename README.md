# dbms-2026-hw5-object-storage

ДЗ 5. Объектные хранилища (S3, MinIO) — курс «Системы управления базами данных».

Дедлайн сдачи: 06.12.2026 20:59. Устная защита: 07.12 – 18.12.

Условие — `task.pdf`. Стенд из задания: `compose.yaml`, `helper.py`, `check.py`, `worker/`.

## Стенд

```bash
docker compose build --no-cache
docker compose up -d
docker compose run --rm helper reset
```

## Проверка

```bash
docker compose run --rm helper check all
```
