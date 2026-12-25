# AGENTS.md

Read [README.md](README.md).

# Environment
* Go 1.27

# General rules
* Do not preserve backward compatibility.
* Choose the simplest implementation that fully meets the current requirements.
* Prefer established, well-maintained libraries over custom implementations.
* Fix the cause, not the symptom.
* Suggest best practices, even if they may require refactoring.

# Development workflow
* Always write a comprehensive test suite covering the implementation alongside the implementation itself.
* API-first workflow: spec, `make generate`, implementation, tests.
* Run `make fix gofix check` after completing the implementation.
* Pull requests:
  * Request a review from `@OrpheusReview` on every PR.
  * Before merging, wait for CI to pass and `@OrpheusReview` to finish reviewing the latest commit. The only exception to the review requirement is for final fixes after round 7.
* PR reviews:
  * Wait for the review to finish before pushing changes. Pushing changes mid-review cancels it and requires a new review request.
  * Evaluate every comment and fix valid issues. Push the fixes, reply to each comment and resolve each thread. Explain any decisions to decline feedback.
  * If the commit under review has changed, request another review after resolving all threads. If it is unchanged, the completed review still applies.
  * Aim for a review with no findings. Stop after 7 rounds per PR. Address any remaining feedback from round 7 and wait for CI to pass on the final fixes without requesting an eighth review.

# Database and migrations
* Use sqlc for database queries and Goose for migrations.
* Edit SQL in `internal/store/queries/`, then run `make generate`; do not edit `internal/store/db/` by hand.
* Keep data changes and DDL operations in separate migrations.
* Test new migrations in both directions against the test database.

# Docs
* Write documentation in English.
* Follow the principles of Maxim Ilyakhov's "Write, Cut": be concise without losing substance.
* Prefer clear structure, diagrams, and lists over long blocks of text.
