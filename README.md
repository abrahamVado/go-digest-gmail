# Gmail Raw Ingestion API

Small Go backend API for the **Inbox-to-Local AI Pipeline**.

This service is designed to run as an additional Docker container in the existing `paladin.mx` VPS stack, reusing the existing Paladin PostgreSQL database.

The VPS only does raw ingestion and storage:

```txt
Gmail / PubSub
  ↓
gmail-raw-api on VPS
  ↓
Store raw email metadata + attachment metadata
  ↓
Local worker pulls pending jobs
  ↓
Local worker processes offline
  ↓
Local worker sends structured JSON result back
```

## Recommended subdomain

```txt
ingest.paladin.mx
```

In Nginx Proxy Manager:

```txt
Domain: ingest.paladin.mx
Forward Hostname/IP: gmail-raw-api
Forward Port: 8080
SSL: Let's Encrypt
Force SSL: enabled
Websockets: enabled
```

## Endpoints

```txt
GET  /health
POST /api/v1/raw-emails
GET  /api/v1/jobs/next
POST /api/v1/jobs/{job_id}/claim
GET  /api/v1/jobs/{job_id}/raw
POST /api/v1/jobs/{job_id}/result
POST /api/v1/jobs/{job_id}/fail
```

`/api/v1/raw-emails` uses `INGEST_API_KEY`.
All job endpoints use `WORKER_API_KEY`.

## Database strategy

This project uses its own tables with the prefix:

```txt
gmail_raw_
```

This avoids conflicts with existing Paladin tables.

Tables:

```txt
gmail_raw_schema_migrations
gmail_raw_emails
gmail_raw_attachments
gmail_raw_jobs
gmail_raw_results
```

## Add to the existing Paladin stack

Copy this folder into:

```txt
/srv/paladin/services/gmail-raw-ingestion-api
```

Then merge the service from `docker-compose.service.yml` into your main `/srv/paladin/docker-compose.yml`.

Example database URL:

```env
DATABASE_URL=postgres://paladin_user:paladin_password@postgres:5432/paladin?sslmode=disable
```

If your Postgres container is only reachable by container name, use that name instead:

```env
DATABASE_URL=postgres://paladin_user:paladin_password@paladin-postgres:5432/paladin?sslmode=disable
```

## Environment variables

See `.env.example`.

```env
APP_ENV=production
APP_PORT=8080
DATABASE_URL=postgres://postgres:postgres@postgres:5432/paladin?sslmode=disable
INGEST_API_KEY=change-me-ingest-secret
WORKER_API_KEY=change-me-worker-secret
WORKER_CLAIM_TTL_MINUTES=30
READ_HEADER_TIMEOUT_SECONDS=5
READ_TIMEOUT_SECONDS=15
WRITE_TIMEOUT_SECONDS=30
IDLE_TIMEOUT_SECONDS=60
```

## Local build

```bash
cp .env.example .env
docker compose -f docker-compose.local.yml up --build
```

## Production commands

From `/srv/paladin` after merging the service:

```bash
docker compose build gmail-raw-api
docker compose up -d gmail-raw-api
docker compose logs -f gmail-raw-api
```

## Test locally

```bash
curl http://localhost:8080/health
```

Ingest raw email:

```bash
curl -X POST http://localhost:8080/api/v1/raw-emails \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer change-me-ingest-secret" \
  -d '{
    "gmail_message_id": "msg-001",
    "gmail_thread_id": "thread-001",
    "gmail_history_id": "12345",
    "sender": "Camera <camera@example.com>",
    "recipient": "inbox@example.com",
    "subject": "Camera report",
    "snippet": "Attached image",
    "raw_plain_body": "Attached image",
    "raw_html_body": "<p>Attached image</p>",
    "received_at": "2026-05-18T20:30:00Z",
    "attachments": [
      {
        "filename": "camera.jpg",
        "mime_type": "image/jpeg",
        "size_bytes": 123456,
        "storage_path": "/data/gmail-raw/msg-001/camera.jpg",
        "sha256": "demo-sha"
      }
    ]
  }'
```

Pull next job:

```bash
curl http://localhost:8080/api/v1/jobs/next \
  -H "Authorization: Bearer change-me-worker-secret"
```

## Design note

This API intentionally does not call OCR, vision models, Ollama, or any external AI service.

The local worker should do that offline:

```txt
1. Pull pending job.
2. Download raw payload/attachment metadata.
3. Process images locally.
4. Validate JSON.
5. Upload result.
```
