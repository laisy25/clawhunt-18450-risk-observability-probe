# Risk engine observability probe

`/app/risk_engine` contains the real, Apache-2.0 licensed `risk_engine` Go project (pinned upstream commit). It exposes:

- `GET /engine/list`
- `POST /engine/run` with JSON `{"key","version","req_id","uid","features"}`

The service currently has no metrics and no request idempotency. Implement both **without changing any decision semantics or the existing response's `code`, `result`, or `error` values**.

## Required behaviour

1. Add `GET /metrics` returning Prometheus text exposition (version 0.0.4).
2. Expose exactly this counter family for successful runs:

   `risk_engine_requests_total{flow="<key>",action="<action>"}`

   - A successful run is `POST /engine/run` with a parsed body and app `code == 200`.
   - Count each distinct non-empty `req_id` **exactly once**, regardless of how many times the request is delivered.
   - A repeat delivery of the same non-empty `req_id` must return the original decision result (`code`, `result`, `error` identical) and must not increment the counter. An extra top-level `"duplicate": true` field is allowed.
   - Requests with an empty `req_id` are not deduplicated; each successful call counts.
   - `flow` is the request `key`.
   - `action` is the final decision value: take the last `node_results` entry whose `Value` is a non-empty string. If that string matches `^[a-z][a-z0-9_]{0,31}$`, use it; otherwise use `none`. If there is no such string, use `none`.
   - Do not add any other labels. Never output `req_id`, `uid`, feature names, or feature values in the metrics response.
3. Existing endpoints and decisions must remain unchanged.

## Constraints

- Go 1.22, offline. Use only Go's standard library and the already-vendored modules; do not add a module requirement.
- The project must still build with:

  `cd /app/risk_engine && go build -mod=vendor -o bin/risk_engine ./cmd/risk_engine`

The hidden verifier starts the server from source, sends unique and repeated requests, scrapes `/metrics`, and compares counters with independently derived expectations. An empty submission fails.
