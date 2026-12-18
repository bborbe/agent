---
status: completed
summary: Admitted trigger_count_job in taskPipelineFields with updated size assertions, a regression test, and an Unreleased CHANGELOG entry
execution_id: agent-trigger-count-job-field-exec-271-admit-trigger-count-job-patch-field
dark-factory-version: v0.201.4
created: "2026-12-18T09:45:00Z"
queued: "2026-12-18T09:31:03Z"
started: "2026-12-18T09:31:16Z"
completed: "2026-12-18T09:36:56Z"
---

# Admit `trigger_count_job` in the task PATCH field rule

<summary>
- A task PATCH may now name the key that records the Job of the last counted trigger bump.
- The vault API must accept that key in a task PATCH or it refuses the whole write.
- One key is added to the shared task-field rule, beside the other trigger keys.
- Nothing else about the rule changes: no key is removed, renamed or reclassified.
- A regression test pins the key so a later cleanup cannot quietly drop it again.

</summary>

<objective>
Admit `trigger_count_job` in the shared task-PATCH field rule so the controller's increment-frontmatter PATCH that records the Job name is not refused `400 unknown_field` and dropped whole.
</objective>

<context>
Read `CLAUDE.md` for project conventions. ⚠️ Its Architecture and build sections still describe the pre-split monorepo — prefer `README.md` for the repository layout and the root `Makefile` for the build targets (the repo is now one Go module at the root, so `make precommit` runs at the repo root, not in a service subdirectory).

Read `agent_task-patch-fields.go` — the whole rule: `taskTypedFields`, `taskPipelineFields`, their union, the `metrics_` prefix and `TaskPatchFieldAdmitted`. The new key goes into `taskPipelineFields`: that set is defined as the keys the vault API stores and carries *without interpreting*, which is exactly what `trigger_count_job` is — a plain string recording the Job of the last counted `trigger_count` bump. `taskTypedFields` is the set whose values are checked against a transition graph or a vocabulary; `trigger_count_job` is not one of those.

Read `agent_task-patch-fields_test.go` — the size assertions are `HaveLen(20)` typed, `HaveLen(49)` pipeline, `HaveLen(69)` patch (measured against `origin/master`). Adding one pipeline key raises each of the latter two by one. The file also asserts the union equals the two sets and that the two sets are disjoint; both still hold unchanged.

This is the producer half of the allowlist. The consumer effect lands only after an agent release and a vault-api pin bump, which this prompt deliberately does not perform.

Read `docs/dod.md` — the project Definition of Done, including the `## Unreleased` CHANGELOG entry.

Why this key, and why here. `bborbe/agent-task-controller`'s increment-frontmatter executor (pending idempotency change) writes `trigger_count_job: <jobName>` in the same PATCH as an incremented `trigger_count` so a repeated increment for the same `(job, task)` can be skipped. `vault-api`'s task PATCH refuses the whole request when any key is not admitted by `TaskPatchFieldAdmitted`, so without this entry the increment is lost with `400 unknown_field field=trigger_count_job`. This repository is the rule's single definition and vault-api imports it; a per-repository copy is what let the two drift before.
</context>

<requirements>
1. In `agent_task-patch-fields.go`, add `"trigger_count_job": true,` to `taskPipelineFields`, beside the other trigger keys (`trigger_scope`, `trigger_count`, `max_triggers`) so the grouping stays readable. Do not add it to `taskTypedFields`.
2. Update the size assertions in `agent_task-patch-fields_test.go`: the typed count is unchanged, and the pipeline and patch counts each increase by one (`49 → 50`, `69 → 70` against `origin/master`). Leave the union, disjointness and copy-independence assertions as they are.
3. Add one test case inside the existing `Describe("TaskPatchFieldAdmitted")` block in `agent_task-patch-fields_test.go` (external package `lib_test`, Ginkgo v2 / Gomega, matching the `created` and `running` cases) asserting that `lib.TaskPatchFieldAdmitted("trigger_count_job")` is true and that `"trigger_count_job"` is a member of `lib.TaskPipelineFields()`. Describe it so a failure names the reason: the controller's increment-frontmatter PATCH records the Job of the last counted trigger bump and the vault API refuses the whole PATCH when the key is not admitted.
4. Add a `## Unreleased` bullet to `CHANGELOG.md` naming the added key and why it is admitted. If the section does not exist, create it directly above the newest `## vX.Y.Z` header — never rename or edit a released section.
5. Before finishing, re-run `<verification>` and confirm every command passes; walk each requirement above against the change.
</requirements>

<constraints>
- Do NOT commit, push, tag or release. Leave the working tree for the caller.
- The change is purely additive: do not remove, rename or reclassify any existing key, and do not edit `TaskPatchFieldAdmitted`'s logic.
- Do NOT add any `metrics_*` key; that namespace is admitted by prefix.
- Do NOT add `trigger_count_job` to `taskTypedFields` — the API does not validate it.
- Do NOT restate the key list anywhere else; `taskPipelineFields` stays the one place the key is written down.
- Tests use Ginkgo v2 / Gomega in external `*_test` packages, matching the existing test files.
</constraints>

<verification>
- `ROOTDIR=/workspace make precommit` — must pass.
</verification>
