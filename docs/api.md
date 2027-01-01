# RAG API

What the `rag` service takes and returns. It follows the rules of
[api.md](https://github.com/coe-dsai-tilp/commons/blob/develop/docs/api.md) in
`commons` and builds on [search](https://github.com/coe-dsai-tilp/search).
Items marked _(assumed)_ need confirmation.

This service has no database and never reads Core directly. It forwards the
caller's bearer token to `POST /api/v1/search`.

## Endpoints

| Method & Path | Auth | Notes |
|---|---|---|
| `GET /healthz` | Public | Liveness check |
| `GET /readyz` | Public | Readiness check and whether step 2 (`explain_enabled`) is configured |
| `GET /metrics` | Internal | Privacy-safe counters for step 1, step 2, step 3, errors and rate limits |
| `POST /api/v1/rag/ask` | Bearer | Doubt-box endpoint _(path assumed)_ |

## Request

`POST /api/v1/rag/ask`

```json
{
  "question": "why do signals overlap when we sample slowly",
  "run": "a3f-0b2",
  "item_id": "a3f-0b2-07",
  "mode": "locate",
  "limit": 5,
  "in_assessment": false
}
```

| Field | Notes |
|---|---|
| `question` | Required, 1 to 500 characters |
| `run` | Optional. Limit search to one course run, by id or short form |
| `item_id` | Optional. Put matches from the currently open lesson first |
| `mode` | Optional. `locate` (default, step 1, no LLM) or `explain` (step 2, calls LLM only when matches exist) |
| `limit` | Optional. Number of lessons to request from `search`, 1 to 20, default 5 _(assumed)_ |
| `in_assessment` | Optional. When `true` (or `context.in_assessment: true`), returns `403 rag-disabled-in-assessment` |

Unknown fields get `400 malformed-request`. Invalid values get `422 validation`.

Visitors without a bearer token get `401 unauthenticated` in v1.

## Response

`200`, with `Cache-Control: no-store`.

```json
{
  "mode": "explain",
  "status": "answered",
  "answer": "Spectral copies overlap when the sampling rate is too low [1].",
  "citations": [
    {
      "index": 1,
      "run": {"id": "...", "short": "a3f-0b2", "name": "January 2027"},
      "item_id": "a3f-0b2-07",
      "title": "Sampling theorem",
      "kind": "video",
      "href": "/api/v1/runs/a3f-0b2/items/a3f-0b2-07",
      "anchor": {"t_start": 870, "t_end": 915}
    }
  ],
  "passages": [
    {
      "index": 1,
      "course": {"id": "...", "short": "intro-signals", "code": "a3f", "title": "Introduction to Signals"},
      "run": {"id": "...", "short": "a3f-0b2", "name": "January 2027"},
      "item_id": "a3f-0b2-07",
      "title": "Sampling theorem",
      "kind": "video",
      "read": {"allowed": true, "via": "gated", "href": "/api/v1/runs/a3f-0b2/items/a3f-0b2-07", "expires_at": null},
      "anchor": {"t_start": 870, "t_end": 915},
      "text": "When the rate is too low, the copies of the spectrum overlap...",
      "same_item": true
    }
  ],
  "next_step": "forum",
  "explain_allowed": true,
  "forum": {
    "available": true,
    "run": "a3f-0b2",
    "subject_item_id": "a3f-0b2-07",
    "new_discussion_href": "/forum/new?run=a3f-0b2&subject=a3f-0b2-07",
    "similar_threads_href": "/forum/threads?run=a3f-0b2",
    "visibility_notice": "A discussion posted in the forum is visible to everyone in the run with your display name. Check similar discussions first."
  },
  "notice": "Explanations currently use the short matched excerpts returned by search until longer-text access is enabled."
}
```

Possible `status` values:
- `located`: step 1 returned verified passages without calling the LLM.
- `answered`: step 2 generated a short answer grounded in cited passages.
- `not_found`: `search` returned no readable matches. The LLM is not called.
- `insufficient_context`: the LLM returned `INSUFFICIENT_CONTEXT` or no valid inline citation.

Rules enforced in code:
- The LLM receives only passages that passed `search` and Core with `read.allowed: true`.
- Excerpts are fenced as untrusted data (`<excerpt index="n">...</excerpt>`).
- Citations are resolved server-side from `[n]` numbers. Out-of-range numbers are stripped. Lesson titles, links and anchors never come from the model.
- Forum links include only `run` and `subject` identifiers, never the learner's doubt text.
- Questions, lesson texts, answers and bearer tokens are never written to logs.

## Errors

Problem details (`application/problem+json`).

| `type` | Status | When |
|---|---|---|
| `malformed-request` | 400 | Invalid JSON, unknown field, or body over 16 KB |
| `unauthenticated` | 401 | Missing, invalid, or expired bearer token |
| `rag-disabled-in-assessment` | 403 | Request came from a graded quiz or assessment |
| `user-suspended` | 403 | Passed through from `search` / Core |
| `user-erased` | 410 | Passed through from `search` / Core |
| `unsupported-media-type` | 415 | `Content-Type` is not `application/json` |
| `validation` | 422 | Missing or overlong question, bad mode, or bad limit |
| `rate-limited` | 429 | Per-IP rate limit exceeded (`Retry-After` set) |
| `core-unavailable` | 503 | `search` or Core did not answer (fail closed) |
| `llm-unavailable` | 503 | Step 2 requested while LLM is unconfigured or unavailable |
