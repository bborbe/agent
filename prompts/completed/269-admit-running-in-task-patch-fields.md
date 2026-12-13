---
status: completed
execution_id: agent-exec-269-admit-running-in-task-patch-fields
dark-factory-version: v0.201.3
created: "2026-12-12T23:35:31Z"
queued: "2026-12-12T23:35:31Z"
started: "2026-12-12T23:35:41Z"
completed: "2026-12-12T23:38:26Z"
---

# Admit `running` in the task PATCH field rule

<summary>
- A board work-on can finish: it writes `running` on the task it starts, and the API refuses that key today.
- One key is added to the shared task-field rule, beside the other keys the API stores without interpreting.
- That refusal is what answers a completed work-on with a 500 after the daily note has already flipped.
- Nothing else about the rule changes: no key is removed, renamed or reclassified.
- A regression test pins the key so a later cleanup cannot quietly drop it again.
- Existing consumers are unaffected — a key in the allowlist is permission, not behaviour.
</summary>

<objective>
Admit `running` in the shared task-PATCH field rule so a board work-on can persist the field it writes, instead of being refused `400 unknown_field` after its daily-note half has already landed.
</objective>

<context>
Read `CLAUDE.md` for project conventions. ⚠️ Its Architecture and build sections still describe the pre-split monorepo — prefer `README.md` for the layout and the build commands.

Read `agent_task-patch-fields.go` — the whole rule: `taskTypedFields`, `taskPipelineFields`, their union, the `metrics_` prefix and `TaskPatchFieldAdmitted`. The new key goes into `taskPipelineFields`: that set is defined as the keys the vault API stores and carries *without interpreting*, which is exactly what `running` is — a boolean session marker the API stores and carries without validating it or gating on it. `taskTypedFields` is the set whose values are checked against a transition graph or a vocabulary; `running` is not one of those.

Read `agent_task-patch-fields_test.go` — the size assertions are `HaveLen(20)` typed, `HaveLen(48)` pipeline, `HaveLen(68)` patch (measured against `origin/master`; the local checkout may be behind). Adding one pipeline key raises each of the latter two by one. The file also asserts the union equals the two sets and that the two sets are disjoint; both still hold unchanged.

This is the producer half. The consumer effect lands only after an agent release and a vault-api pin bump, which this prompt deliberately does not perform.

Read `docs/dod.md` — the project Definition of Done, including the `## Unreleased` CHANGELOG entry.

Why this key, and why here. `bborbe/vault-ui`'s `pkg/mutations/tasks.go` `RunTask` sets `running: true` on every work-on, after `WorkOn.Execute` has already flipped the task's daily-note line. The vault API refuses the field, so the response is a 500 for a caller whose write half already succeeded. `running` is read back by the fleet — `claude-supervisor/scripts/manager-liveness.py`'s `page_running` shells `vault-cli <kind> get <subject> running`, and `subject_running` reads the page's frontmatter — so it is not a board-only field that could simply be dropped from the write. This repository is the rule's single definition and vault-api imports it; a per-repository copy is what let the two drift before.

The one local exception is deliberate and must stay: vault-api unions `claude_session_started` into its own PATCH set (`pkg/handler/task_content.go`, `patchFields`). Do not move that key here, and do not touch that file from this repository.
</context>

<requirements>
1. In `agent_task-patch-fields.go`, add `"running": true,` to `taskPipelineFields`, next to the other session keys (`claude_session_id`, `job_started_at`) so the grouping stays readable. Do not add it to `taskTypedFields`.
2. Update the size assertions in `agent_task-patch-fields_test.go`: the typed count is unchanged, and the pipeline and patch counts each increase by one (`48 → 49`, `68 → 69` against `origin/master`). Leave the union, disjointness and copy-independence assertions as they are.
3. Add one test case to `agent_task-patch-fields_test.go` (external package `lib_test`, Ginkgo v2 / Gomega, matching the file's existing style) asserting that `lib.TaskPatchFieldAdmitted("running")` is true and that `"running"` is a member of `lib.TaskPipelineFields()`. Describe it so a failure names the reason: the board's work-on writes `running` after its daily-note flip, and a refusal there answers a completed write with a 500.
4. Add a `## Unreleased` bullet to `CHANGELOG.md` naming the added key and why it is admitted. If the section does not exist, create it directly above the newest `## vX.Y.Z` header — never rename or edit a released section.
5. Before finishing, re-run `<verification>` and confirm every command passes; walk each requirement above against the change.
</requirements>

<constraints>
- Do NOT commit, push, tag or release. Leave the working tree for the caller.
- The change is purely additive: do not remove, rename or reclassify any existing key, and do not edit `TaskPatchFieldAdmitted`'s logic.
- Do NOT add any `metrics_*` key; that namespace is admitted by prefix.
- Do NOT add `running` to `taskTypedFields` — the API does not validate it.
- Do NOT restate the key list anywhere else; `taskPipelineFields` stays the one place the key is written down.
- Tests use Ginkgo v2 / Gomega in external `*_test` packages, matching the existing test files.
</constraints>

<verification>
- `ROOTDIR=/workspace make precommit` — must pass.
- `grep -c '"running": true' agent_task-patch-fields.go` — must print `1`.
- `test "$(awk '/^var taskTypedFields/,/^}/' agent_task-patch-fields.go | grep -c '"running"')" = 0` — must pass: the key is absent from the typed set.
- `grep -c 'TaskPatchFieldAdmitted("running")' agent_task-patch-fields_test.go` — must print `1` or more.
- `awk '/^## /{print; exit}' CHANGELOG.md` — must print exactly `## Unreleased`.
</verification>
