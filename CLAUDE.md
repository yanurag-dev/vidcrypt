# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Commands

```bash
# Build
go build ./...

# Run server
go run ./cmd/server

# Tidy dependencies
go mod tidy

# Docker
docker compose up --build
```

## Architecture

Single Go monolith that accepts video uploads, transcodes them to multiple HLS qualities via FFmpeg, and serves the resulting chunks over HTTP.

**Request flow:**
1. `POST /upload` → saves raw file to `uploads/`, enqueues a job
2. Job worker calls FFmpeg per quality → writes `.ts` segments + `index.m3u8` into `outputs/{videoID}/{quality}/`
3. After all qualities complete, master `manifest.m3u8` is written to `outputs/{videoID}/`
4. Client polls `GET /videos/{id}/status` (SSE) for real-time progress events
5. HLS player fetches `GET /videos/{id}/manifest.m3u8` → quality manifests → `.ts` chunks

**Key packages (all under `internal/`):**
- `internal/config/` — YAML config loader; qualities (resolution + bitrate) are defined in `config/config.yaml`
- `internal/model/` — in-memory video store + SSE pub/sub via Go channels
- `internal/job/` — goroutine worker pool (3 workers); jobs are `chan Job` buffered at 100
- `internal/transcoder/` — shells out to `ffmpeg` via `os/exec`; generates master HLS manifest from a Go template
- `internal/handler/` — three HTTP handlers: upload, SSE, stream (manifest + chunks)
- `internal/storage/` — path helpers for local filesystem layout

**SSE event shape:**
```json
{"stage": "transcoding", "quality": "720p", "overall": 66}
{"stage": "completed", "overall": 100}
{"stage": "failed", "error": "..."}
```

**Adding a new quality:** edit `config/config.yaml` — no code changes needed.
