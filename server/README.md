# KorGram API (first milestone)

A small Go HTTP server used as the starting point for the independent KorGram messenger backend.

## Requirements

- Go 1.22 or newer

## Run locally

From the repository root:

```bash
cd server
go test ./...
go run ./cmd/api
```

The API listens on port 8080 by default. Set the `PORT` environment variable to use another port.

## Health check

Open `http://localhost:8080/health`. A successful response is:

```json
{"status":"ok","service":"korgram-api"}
```

This is only the first backend milestone. It does not yet include accounts, messaging, a database, or end-to-end encryption.
