# Vidcrypt — Development Roadmap

## Phase 1 — Upload, Transcode, Chunk ✅
- Multipart video upload
- FFmpeg-based HLS transcoding (configurable qualities)
- Goroutine worker pool
- SSE real-time progress (per-quality + overall %)
- HLS manifest + chunk serving
- YAML config
- Docker + docker-compose

---

## Phase 2 — AES-128 Encryption + Key Server

### Goal
Protect `.ts` chunks so they cannot be played without a valid key from our server.

### What Changes
- **FFmpeg** will encrypt each `.ts` chunk using AES-128 during transcoding
- A **key file** (16 random bytes) is generated per video
- The per-quality `index.m3u8` will include `#EXT-X-KEY` pointing to our key server endpoint
- A **key server endpoint** `GET /videos/{id}/key` serves the AES key
- Key access can be gated (e.g., check a token/header before returning the key)

### New Endpoints
| Method | Endpoint | Description |
|---|---|---|
| `GET` | `/videos/{id}/key` | Returns the AES-128 key for decryption |

### New Components
- `crypto/` package — key generation, key storage (local file per video)
- Key URI injected into `.m3u8` during manifest generation
- Optional: token validation middleware on the key endpoint

### Config Addition
```yaml
encryption:
  enabled: true
```

---

## Phase 3 — Job Queue, Worker Pool & Storage Abstraction

### Goal
Make the pipeline production-ready with proper job management and pluggable storage.

### Job Queue Improvements
- Persist job state (so server restart doesn't lose in-progress jobs)
- Job status API: `GET /jobs/{id}` — see queue position, retries, errors
- Retry logic — auto-retry failed transcoding jobs (configurable max retries)
- Priority queue support — urgent jobs can jump the queue

### Storage Abstraction
- Define a `Storage` interface so the backend can be swapped
- Implement two backends:
  - `LocalStorage` (already done)
  - `S3Storage` — upload chunks and manifests to AWS S3 or MinIO
- Config-driven backend selection

```yaml
storage:
  backend: local   # or "s3"
  local:
    upload_dir: ./uploads
    output_dir: ./outputs
  s3:
    bucket: vidcrypt
    region: us-east-1
    endpoint: ""   # leave empty for AWS, set for MinIO
```

### New Endpoints
| Method | Endpoint | Description |
|---|---|---|
| `GET` | `/jobs` | List all jobs and their statuses |
| `GET` | `/jobs/{id}` | Get a specific job status |
| `DELETE` | `/videos/{id}` | Delete video and all associated files |

### New Components
- `queue/` — persistent job queue (file-based or Redis-backed)
- `storage/s3.go` — S3/MinIO backend
- `storage/interface.go` — `Storage` interface

---

## Phase 4 — CDN, Web UI & Production Hardening

### Goal
Production-ready deployment with CDN support and a testable web UI.

### CDN Support
- After transcoding, chunks and manifests are pushed to CDN origin (S3 + CloudFront or MinIO)
- Manifest `#EXT-X-KEY` URI and chunk URLs rewritten to CDN base URL
- Config-driven CDN base URL

```yaml
cdn:
  enabled: false
  base_url: https://cdn.example.com
```

### Web UI
- Simple single-page app (vanilla JS or lightweight framework)
- Upload form with progress bar
- SSE-driven transcoding status display
- HLS.js-based video player that loads the manifest on completion
- Served by the Go server at `GET /`

### Production Hardening
- Structured JSON logging (replace `log.Printf`)
- Request ID middleware for tracing
- Graceful shutdown (drain in-flight jobs before exit)
- Config via environment variables (override YAML values)
- Health check endpoint `GET /health`
- Metrics endpoint `GET /metrics` (Prometheus-compatible)
- Rate limiting on upload endpoint

### New Endpoints
| Method | Endpoint | Description |
|---|---|---|
| `GET` | `/` | Web UI |
| `GET` | `/health` | Health check |
| `GET` | `/metrics` | Prometheus metrics |
