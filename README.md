# hooksink

Append-only webhook sink. POST JSON, get one line in a rotating file.

## quick start

go run . --dir inbox --max-bytes 1048576 --addr :8080

curl -sS -X POST http://127.0.0.1:8080/hook -H 'content-type: application/json' -d '{"event":"eval.finished","run":"r-42"}'

Response:

{"file":"inbox/webhook-000001.jsonl","bytes":97}

The file line is an envelope around your payload:

{"received_at":"2025-01-04T12:00:00Z","remote_addr":"127.0.0.1","payload":{"event":"eval.finished","run":"r-42"}}

## flags

| flag | default | meaning |
| --- | --- | --- |
| --dir | inbox | output directory for `webhook-NNNNNN.jsonl` files |
| --max-bytes | 1048576 | rotate before appending a line would cross this size |
| --addr | :8080 | HTTP listen address |
| --path | /hook | POST path that accepts webhook bodies |
| -h | | print flags and exit |

`--max-bytes` must be at least `128`; startup fails below that.

## behavior

- Only `POST` is accepted on `--path`; other methods return `405`.
- Bodies must be valid JSON and no larger than 4 MiB; invalid input returns `400`.
- Each accepted payload gets `202` and one compact JSON line.
- Files are opened append-only. A new sequence starts when the next line would exceed `--max-bytes`.
- Restarting the process reopens the latest `webhook-*.jsonl` file in `--dir`.
- A payload larger than `--max-bytes` still gets its own file rather than being split.

## file layout

inbox/
  webhook-000001.jsonl
  webhook-000002.jsonl

Each line is independent. No index or lock file is written.

## exit codes

- `0`: help printed.
- `1`: bad flag, startup error, or listen/append failure.

## tests

go test ./...
