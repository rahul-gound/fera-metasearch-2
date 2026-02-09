# Local MetaSearch Engine

This repository provides a **local-only** metasearch engine composed of:

- **Go backend** for speed and concurrency
- **Python quality layer** for ranking and deduplication
- **Local HTML/CSS/JS UI** served by Go

Everything runs on `localhost` with JSON-only communication between services.

## Folder Structure

```
.
├── internal/search        # Go engine connectors (placeholder results)
├── python_service/Dockerfile  # Python service container
├── python_service         # FastAPI quality layer
├── ui                     # Local UI assets
├── Dockerfile             # Go backend container
├── docker-compose.yml     # Local orchestration
├── main.go                # Go server entrypoint
├── go.mod                 # Go module definition
└── README.md
```

## JSON Flow (Go ↔ Python)

**Go → Python** (`POST /process`)

```json
{
  "query": "local metasearch",
  "results": [
    {
      "title": "Google result 1 for local metasearch",
      "url": "https://google.example.local/search?q=local+metasearch&page=1&lang=en&item=1",
      "description": "Local-only placeholder result 1 from google for 'local metasearch'.",
      "engine": "google"
    }
  ]
}
```

**Python → Go** (`POST /process` response)

```json
{
  "results": [
    {
      "title": "Google result 1 for local metasearch",
      "url": "https://google.example.local/search?q=local+metasearch&page=1&lang=en&item=1",
      "description": "Local-only placeholder result 1 from google for 'local metasearch'.",
      "engine": "google",
      "score": 2.2
    }
  ],
  "suggestions": ["local metasearch documentation", "local metasearch tutorial"]
}
```

## Running Locally

### 1) Start the Python quality layer

```bash
cd python_service
python -m venv .venv
source .venv/bin/activate
pip install -r requirements.txt
uvicorn python_service.main:app --host 127.0.0.1 --port 5001
```

### 2) Start the Go backend

```bash
go run .
```

### 3) Open the UI

Visit: [http://localhost:8080](http://localhost:8080)

## Running with Docker Compose

```bash
docker-compose up --build
# Or use Docker Compose v2:
# docker compose up --build
```

The Go service will use `PROCESS_SERVICE_URL` to reach the Python container at
`http://python-service:5001/process`.

## Notes

- The Go backend uses goroutines + `WaitGroup` to query engines concurrently.
- `internal/search` currently returns **local placeholder results** (no external network calls). Replace those functions with real engine connectors if needed.
- Data flow is JSON-only: UI → Go `/api/search` → Python `/process` → Go → UI.
- Override the Python service endpoint by setting `PROCESS_SERVICE_URL`.
