# ClawHunt order 18450 — risk-engine observability mechanics probe

This repository is a **bid-stage technical probe**, not the final task package for order 18450. It demonstrates that the author can:

- pin and build a real, Apache-2.0 licensed Go decision engine completely offline from an existing `vendor/` tree;
- build a Harbor 1.4 task whose environment runs with `network_mode: none` and `build.network: none`;
- implement and verify exact-once (idempotent) request accounting under duplicate `req_id` delivery, exposed as Prometheus text metrics;
- keep the oracle and empty submissions clearly separated: the oracle scores 1.0, the empty submission scores 0.0.

The probe deliberately covers only a small slice of the intended final task. The final task will add structured audit/replay, privacy redaction, bounded-cardinality metrics, trace correlation, SLO burn-rate alerting, restart durability, hidden tests, mutation testing, a model trial, and an anti-cheating audit.

## Upstream source

- Project: `skyhackvip/risk_engine`
- Repository: https://github.com/skyhackvip/risk_engine
- Pinned commit: `47908359042fa56add1ad83589b3d51bada64027`
- License: Apache License 2.0 (see `task/environment/risk_engine/LICENSE`)
- Modification: the upstream `vendor/` tree was completed with `go mod vendor` so `go build -mod=vendor` succeeds offline. The probe also adds the metrics/dedupe files under `task/solution/files/` and the hidden verifier under `task/tests/`. All added files are original work for this bid.

No production data, real customer information, credentials, or third-party personal data are included. The probe request payloads are synthetic.

## Reproduce

Requires Harbor 0.31.0 with Docker.

```bash
# Oracle: applies solution/files, rebuilds, then verifies
harbor run -p task -a oracle

# Empty submission
harbor run -p task -a nop
```

Local observation on 2026-12-29 (Asia/Shanghai), Harbor 0.31.0:

| Agent | Reward | Started | Finished |
| --- | ---: | --- | --- |
| oracle | 1.0 | 2026-12-29T02:23:32 | 2026-12-29T02:31:17 |
| nop | 0.0 | 2026-12-29T02:32:00 | 2026-12-29T02:38:17 |

The raw job result files are in `results/`. The verifier builds the engine from source in a fresh verifier container, starts it on loopback, sends three unique requests plus one duplicate, and checks that the counter sums to three and that `flow_ruleset, action="reject"` appears once.

## Scope statement

This is **not** a claim of a delivered production system. It is a mechanism probe made during bidding for order 18450. The final delivery will reuse the same upstream pin, offline build pattern, and oracle/nop verification loop.
