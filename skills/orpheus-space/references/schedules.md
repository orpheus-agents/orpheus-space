# Schedules

Create tasks only when requested by the user. Clarify any missing recurrence,
timezone, and result destination. Cron has five fields; timezone is an IANA name,
such as Europe/Moscow. Check upcoming times with `schedule preview`.

Write a self-contained prompt: a scheduled run does not receive the originating
conversation. Replace references such as "here" with an explicit destination,
using channel, conversation, or thread identifiers supplied by the connector.
For example, Mattermost provides `channel.id` and `channel.name` in message front
matter; include the thread ID when needed. Do not invent a delivery mechanism:
sending results to a messenger or another application requires the corresponding
tools and credentials in the task's environment. Space stores status and the run
reference; `result` retrieves the outcome from core without publishing it elsewhere.

At execution, Space adds host-generated front matter before the saved prompt. It
contains `source: orpheus_space`, the schedule and occurrence IDs, local run times,
the timezone, and `owner_email` for an owned schedule. The main skill defines the
narrow ownership rules for using this identity to manage the originating schedule.

Before creating a task, read `orpheus-space schedule settings --json`. Resolve
`default_profile` and `default_template`, or the user's explicit names, using
`orpheus-space profiles --name '<name>' --json` and
`orpheus-space templates --name '<name>' --json` without activity filters.
Honor the explicit choice. Require profile `available: true` (both it and its
account are active) and template `active: true`. The template's `harnesses` must
include the profile's `harness`. A missing or unavailable default
requires an explicit choice; never substitute the first search result.

Browse profiles with `profiles --available=true --name-contains '<text>' --limit 50`
and templates with `templates --active=true --harness <profile-harness> --name-contains '<text>' --limit 50`.
Each call reads one page. Pass `next_cursor` or `prev_cursor` through `--cursor`
with the same filters; restart pagination after changing filters. Descriptions
explain each entry. `is_default` identifies the configured name without guaranteeing
availability. Never invent a name or silently replace a removed/inactive choice.

Before any edit or resume, confirm both effective names, availability and compatibility, even
when the patch does not change them. The server checks again. Do not change
existing tasks' selections unless requested. Catalog failures block edits and
resume; they do not block pause or delete. Use `schedule pause` or a patch with
only `{"status":"paused"}` for the exception. Creation requires available selections
even when initially paused. Omitting names saves the validated configured defaults.

Read `orpheus-space services --json` before selecting services. Each response is one page. Pass `--cursor <next_cursor>` with the same filters until the cursor is null or all needed services are found. Search using `--search` or request up to 50 exact codes with repeated `--code`. Each entry in
`items` has `id` (UUID), `code`, `name`, `description` and `env_names` (environment variable names delivered to the client).
Choose the codes needed for the task's sources and delivery tools and pass them in
`services`. There are no base or default services: `services: []` gives no service
access. All catalog entries are selectable, including Orpheus Space.

Never invent a code or ask for secret values. Orpheus resolves the selected
codes at execution time and supplies ENV values to the client.
Unknown codes return 422; catalog unavailability returns 503 when validation is
needed. An unchanged service selection is not revalidated on ordinary edits; the profile and template still are.
Resuming a task validates its complete service selection. Removed services can
be cleared or replaced with available choices.

- `session_mode=new` starts each run in a new session; this is the default.
- `session_mode=reuse` preserves conversation history. Changes to profile, template, model,
  services, session mode, or effective base configuration start a new session after the previous run ends.
Changes to a service definition do not expand an existing reusable session. Use
`reset-session` when the next execution must pick up the updated definition.
A profile reassigned to another account also requires session reset to switch an
existing reusable session; its account stays pinned otherwise.

- `model` is optional; null leaves the choice to the core profile.
- `status=active` / `paused` means running / paused. Pausing does not cancel a run
  already accepted by core.
- After downtime, only the latest eligible period executes. Periods overlapping
  an active run are skipped. Unknown outcomes block new executions until reconciled;
  do not recreate a task to bypass this protection.
- `reset-session` clears the reusable session reference and returns 409 while an
  occurrence is active.
- DELETE hides a task while preserving history. Delete only when requested.

After a successful write, report the name, ID, cron, timezone, status, and next
scheduled time. Distinguish acceptance by core (`state=accepted`) from the agent's
execution status (`run_status`). Check `observed_at` and `sync_error_code` when
reads fail: the stored status may be stale.
