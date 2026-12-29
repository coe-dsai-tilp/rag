# Handover

For the next person. Read [README.md](README.md) first, then
[docs/conduct.md](docs/conduct.md), then the README and `docs/api.md` of
[search](https://github.com/coe-dsai-tilp/search).

## Where it stands

As of 2026-12-29 there are only documents here, and no code. The design is not decided.

## Pending

- Answer the questions in [issue 1](https://github.com/coe-dsai-tilp/rag/issues/1).
- Write down what the service takes and returns, in `docs/api.md`, before any code.
- Ask for the design to be added to `commons`, once it is agreed.

## Needed from search

- Real lessons. The indexer reads sample lessons in JSON files, not real PDFs or videos.
- The exact page or minute of a match. See
  [search issue 9](https://github.com/coe-dsai-tilp/search/issues/9).
- More text. Search gives at most 200 characters of each place, which is little to write
  an answer from.

## First steps

1. `git pull` on `develop`, with checkouts of `pgdb` and `search` next to this one.
2. Run search with its sample lessons, as its README says.
