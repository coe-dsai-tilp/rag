# rag

Answers questions about lessons, for the MOOC platform of
[coe-dsai-tilp](https://github.com/coe-dsai-tilp). It takes what
[search](https://github.com/coe-dsai-tilp/search) finds, lets a language model write a
short answer from it, and names the lessons the answer comes from. This is called RAG,
retrieval-augmented generation. Each person gets answers only from lessons they may open.

Nothing is built yet, and the design is not decided. The open questions are in
[issue 1](https://github.com/coe-dsai-tilp/rag/issues/1).

What changed is in [CHANGELOG.md](CHANGELOG.md), what is left to do in
[HANDOVER.md](HANDOVER.md), and how we work in [docs/conduct.md](docs/conduct.md).

## How it fits with search

| Part | Where | What it does |
|------|-------|--------------|
| Finding | [search](https://github.com/coe-dsai-tilp/search) | Reads and indexes the lessons, and finds the places that fit a question |
| Answering | here | Writes an answer from those places, and names them |
| Database | [pgdb](https://github.com/coe-dsai-tilp/pgdb) | All migrations, also any that this service needs |
| Who may see what | Core, through [api](https://github.com/coe-dsai-tilp/api) | Has the last word about every lesson |

This service adds to search and does not replace it. Better finding belongs in `search`,
so that both gain from it.

## Working here

Same as in `pgdb` and `search`: branch from `develop` as `feature/<name>`, open a pull
request to `develop`, and someone else reviews it. If a change needs `pgdb` too, the
`pgdb` pull request goes in first.

The design is in [commons](https://github.com/coe-dsai-tilp/commons), which is the
authority. It says nothing about RAG yet. Where the two disagree, follow `commons`.

## Licence

See [LICENSE.md](LICENSE.md).
