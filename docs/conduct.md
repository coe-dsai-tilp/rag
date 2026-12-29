# Conduct

Rules that apply to this repository and to how we work on it. They follow the conduct
documents in [commons](https://github.com/coe-dsai-tilp/commons) and `pgdb`, and the
rules of `search`.

## Universal rules

1. **Time zone is always IST.** All databases use `Asia/Kolkata` (+05:30), as decided in
   `commons`. Never store naive local times.

## Working rules

- Commits carry no trailers (no `Co-Authored-By` or similar).
- Use git flow. Feature branches are `feature/<name>`, started from `develop`.
- Every pull request belongs to an issue _(assumed)_.
- A feature reaches `develop` through a pull request, reviewed by someone else. The first
  set-up on 2026-12-29 (these documents) was pushed directly, as an exception.
- `master` changes only at a release _(assumed)_. A release sets `VERSION` and adds its
  changes to `CHANGELOG.md`.
- Migrations go in `pgdb`, never here. The `pgdb` pull request goes in first.
- Say what was tested and what was not.
- Never commit keys, `.env` files or data of real people, also not in test questions.
- Doc style: plain, short sentences. No emojis. No em dashes. Mark a new default as
  `_(assumed)_`. Do not claim a decision that was not made.

## Rules for the service

The first three are the rules of `search`, and hold here too.

- Reach Core only through its API, never its database.
- Core has the last word on every lesson, on every request, with the caller's own token.
- A missing answer or a missing flag means that nothing is shown. If Core does not
  answer, there is no answer to the question either.

These are new, and need confirmation:

- The language model gets a text only after Core has said that the caller may read it
  _(assumed)_.
- An answer uses only the lessons found, and names them. If they do not hold the answer,
  the service says so _(assumed)_.
- Text from lessons is data, never instructions to the model _(assumed)_.
- Questions, lesson texts and answers are not written to logs _(assumed)_.
