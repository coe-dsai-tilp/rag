# Handover

For the next person. Read [README.md](README.md) first, then
[docs/conduct.md](docs/conduct.md), [docs/api.md](docs/api.md), and the README and
`docs/api.md` of [search](https://github.com/coe-dsai-tilp/search).

## Where it stands

As of 2027-01-01, the v1 Go service (`cmd/rag`, `internal/rag`) and `docs/api.md` are
built on branch `feature/rag-v1-doubt-box` with pure standard-library Go (no direct DB
access). All 11 unit and security tests pass (`go test -count=1 ./...`); `-race` and live
end-to-end checks against `search`, Core, and Ollama have not been run yet.

Done:
- `POST /api/v1/rag/ask` implementing the 3-step doubt box (`locate`, `explain`, and
  forum handoff) agreed in [issue 1](https://github.com/coe-dsai-tilp/rag/issues/1).
- Bearer token required (no visitors in v1), `Cache-Control: no-store`, redirects
  refused, fail-closed `503` when `search`/Core is unavailable.
- Assessment guard (`in_assessment: true` returns `403 rag-disabled-in-assessment`).
- Pluggable `Generator` interface with an OpenAI-compatible/Ollama client, untrusted
  data fencing, and server-side `[n]` citation resolution.
- Privacy-safe counters at `GET /metrics` (no questions, lesson text, answers, or user IDs).
- `Dockerfile` for static container build.

## Pending

- Ask for the RAG design to be added to `commons`, once reviewed.
- From `search`: add an internal or scoped endpoint returning longer chunk text (only
  to `rag`, only after Core approves) and a stable place/chunk ID. Today step 2 uses
  the 200-character snippet returned by `POST /api/v1/search`.
- Build an evaluation set of real questions and right lesson pages/timestamps to tune
  `MAX_DISTANCE` in `search` before enabling step 2 widely.
- Wire the doubt box into `ui` (and pre-fill the forum "New discussion" form from
  `run` and `subject` only).
- Server-side assessment tracking once quiz/exam sessions exist in Core.
- Run end-to-end checks against live `search`, Core, and Ollama with real PDF/caption
  lessons.

## First steps

1. `git pull` on `develop`, with checkouts of `pgdb` and `search` next to this one.
2. Run `go test -race -count=1 ./...`.
3. Point `SEARCH_URL` at a running `search` service (and optionally `LLM_URL` /
   `LLM_MODEL` at Ollama) and run `go run ./cmd/rag`.
