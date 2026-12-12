# PrincipalFoundry V2 — execution foundation and roadmap

Status: V2 roadmap proposed; this increment implements strict legacy control metadata checks and a local immutable attempt reservation. No Dockspur migration.

## Recovery

A READY task/revision is reserved in the checkout's Git metadata before invoking the runner. If execution fails or is interrupted without a matching report, status reports ATTEMPT_CONSUMED and subsequent ticks do not launch that revision. Reconcile any surviving agent processes, source changes and evidence before an architect explicitly authorizes a new revision. Do not remove reservation files to retry. Existing matching evidence still controls normal handoffs.

Reservations are checkout-local, not distributed locks or cross-clone guarantees; deleting Git metadata loses the journal. This does not terminate an orphaned agent or guarantee process-tree cleanup. The Git evidence remains authoritative for acceptance. The parser supports the existing restricted scalar frontmatter format, not arbitrary YAML. Legacy omitted revision remains revision 1. Optional state identity/revision/status and task maximum revision are checked for READY work. A result must refer to the original task/revision; verification of result commit ancestry and full authorization schema remain follow-up work.

## Ordered implementation backlog

1. PF-01 — strict control metadata, legacy compatibility, regression tests.
2. PF-02 — durable local reservations, no implicit retry, status visibility. Remaining: terminal run journal and recovery supervision.
3. PF-03 — runtime wall-clock and retry limits; provider-supported cost limits; explicit unknown usage.
4. PF-04 — opt-in Open Factory Spec v0.1 loader and schema validation; namespaced extensions, explicit unsupported-feature errors.
5. PF-05/06 — single-lane workflow with structured stage outputs, milestone contracts and bounded conditional repair. Preserve V1 CLI.
6. PF-07/08 — deterministic verification and risk-based independent reviews, pinned acceptance criteria and affected-input evidence reuse.
7. PF-09 — normalized OpenCode, Codex and Claude Code adapters, usage reporting and cancellation capabilities.
8. PF-10/11 — local telemetry and pinned-commit benchmark suites; compare costs including failures, quality and elapsed time.
9. PF-12/13 — compact templates and opt-in Dockspur pilot against EFFICIENT_LOOP_V1. No production or HA claims.

One active increment at a time. No mandatory external database, broker, parallel fleet or hosted runtime. Preserve Git as the source of accepted project state. Pilot targets (subject to approval): no duplicate invocations within supported scope, all mandatory acceptance gates retained, lower cost and coordination overhead measured against a matched baseline.

## Verification

Run gofmt on modified Go files, go test ./..., go vet ./..., and go test -race ./internal/executor. Test crash/restart behavior without real model calls. No live agent or timers are needed for this increment.
