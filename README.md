# rag

Answers questions about lessons, for the MOOC platform of
[coe-dsai-tilp](https://github.com/coe-dsai-tilp). It takes what
[search](https://github.com/coe-dsai-tilp/search) finds, optionally lets a language
model write a short cited answer from those excerpts, and offers a safe forum handoff.
Each person gets answers only from lessons they may open.

This implements the v1 three-step doubt box agreed in
[issue 1](https://github.com/coe-dsai-tilp/rag/issues/1):
1. **Locate (`mode: "locate"`, default):** return verified passages and anchors (`page_start`/`page_end`, `slide`, `t_start`/`t_end`) with no LLM call.
2. **Explain (`mode: "explain"`):** call a pluggable OpenAI-compatible/Ollama chat endpoint only when asked and only when passages were found. Citations (`[1]`, `[2]`) are mapped to lesson titles, anchors, and links server-side.
3. **Ask in the forum:** every response includes forum handoff links carrying only `run` and `subject` identifiers (never the doubt text), plus a visibility notice.

See [docs/api.md](docs/api.md) for the HTTP contract, [CHANGELOG.md](CHANGELOG.md) for
changes, [HANDOVER.md](HANDOVER.md) for open work, and [docs/conduct.md](docs/conduct.md)
for repository rules.

## How it fits with search

| Part | Where | What it does |
|------|-------|--------------|
| Finding | [search](https://github.com/coe-dsai-tilp/search) | Reads and indexes the lessons, and finds the places that fit a question |
| Answering | here | Returns step 1 passages, optional step 2 cited answers, and step 3 forum handoff |
| Database | [pgdb](https://github.com/coe-dsai-tilp/pgdb) | All migrations (this service has no direct database access) |
| Who may see what | Core, through [api](https://github.com/coe-dsai-tilp/api) | Has the last word about every lesson |

## Settings

| Name | Needed | Notes |
|------|--------|-------|
| `SEARCH_URL` | yes | Base URL of the search service (e.g. `http://search:8090`) |
| `ADDR` | no | Listen address, default `:8095` _(assumed)_ |
| `SEARCH_TIMEOUT` | no | Default `5s` _(assumed)_ |
| `LLM_URL` | no | OpenAI-compatible chat completions URL (e.g. `http://ollama:11434/v1/chat/completions`). Omit for step-1-only mode |
| `LLM_MODEL` | if `LLM_URL` set | Model name (e.g. `llama3.1`) |
| `LLM_KEY` | no | Optional bearer token for `LLM_URL` |
| `LLM_TIMEOUT` | no | Default `30s` _(assumed)_ |
| `MAX_PASSAGES` | no | Max verified passages per response, 1 to 10, default `5` _(assumed)_ |
| `RAG_RATE_LIMIT` | no | Requests per minute per address, default `30`, `0` disables _(assumed)_ |
| `CLIENT_IP_HEADER` | no | Proxy header for caller IP (e.g. `CF-Connecting-IP`) |
| `FORUM_BASE_PATH` | no | Base path for forum handoff links, default `/forum` _(assumed)_ |
| `PROBLEM_BASE` | no | RFC 9457 `type` URL prefix, default `https://commons.example/problems/` |
| `SHUTDOWN_TIMEOUT` | no | Default `10s` _(assumed)_ |

## Run and test

```sh
# Unit tests (no database or LLM required)
go test -race -count=1 ./...

# Build binary
go build ./cmd/rag

# Build container image
docker build -t rag-service .
```

## Working here

Same as in `pgdb` and `search`: branch from `develop` as `feature/<name>`, open a pull
request to `develop`, and someone else reviews it. If a change needs `pgdb` too, the
`pgdb` pull request goes in first.

The design is in [commons](https://github.com/coe-dsai-tilp/commons), which is the
authority. It says nothing about RAG yet. Where the two disagree, follow `commons`.

## Licence

See [LICENSE.md](LICENSE.md).
