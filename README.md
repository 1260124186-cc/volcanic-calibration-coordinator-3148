# Volcanic Calibration Coordinator

Volcanic Calibration Coordinator is a self-contained Go HTTP service for field scientists who prepare calibration runs from volcano monitoring instruments. A scientist opens a run, submits sensor captures, seals the run after quality checks, and reads a compact summary. The service uses only in-memory data so it can be exercised locally without external services.

## Running

```bash
go run ./cmd/calibrationd
```

The service listens on `127.0.0.1:18081` by default. Set `CALIBRATION_ADDR` to select another address.

## Useful requests

```bash
curl -s http://127.0.0.1:18081/healthz
curl -s -X POST http://127.0.0.1:18081/api/calibration-runs -H 'Content-Type: application/json' -d '{"station":"Kita","profile":"thermal"}'
```

## Testing

```bash
go test ./...
```

## Layout

- `cmd/calibrationd`: service entry point.
- `internal/api`: HTTP routing and request translation.
- `internal/workflow`: calibration lifecycle coordination and stage execution.
- `internal/store`: guarded in-memory persistence.
- `internal/model`: shared domain types.
- `internal/catalog`: calibration profile lookup.
- `internal/support`: operational metadata used by the workflow.
