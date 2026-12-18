---
status: completed
summary: Added optional jobName field to IncrementFrontmatterCommand with JSON round-trip, sender propagation, and Validate tests, plus docs and changelog updates.
execution_id: agent-increment-job-name-exec-270-increment-frontmatter-command-job-name
dark-factory-version: v0.201.4
created: "2026-12-18T09:05:00Z"
queued: "2026-12-18T09:02:28Z"
started: "2026-12-18T09:02:41Z"
completed: "2026-12-18T09:16:08Z"
---

# Carry a Job name on the increment-frontmatter command

<summary>
- A trigger-count bump can now name the Job it is for.
- The controller can use that name to ignore a repeat bump for the same task and Job.
- The name is optional: an empty value keeps today's unconditional bump.
- No existing producer or consumer changes behaviour without setting the name.
- The command's JSON stays backwards compatible for every producer that never sets it.
- A round-trip test pins both the present and the omitted forms.

</summary>

<objective>
Add an optional job identity to the increment-frontmatter command so the task controller can make a `trigger_count` bump idempotent per `(job, task)` instead of charging one increment for every executor that publishes the same failed Job's failure.
</objective>

<context>
Read `CLAUDE.md` for project conventions. ⚠️ Its Architecture and build sections still describe the pre-split monorepo — prefer `README.md` for the repository layout and the root `Makefile` for the build targets (the repo is now one Go module at the root, so `make precommit` runs at the repo root, not in a service subdirectory).

Read `command/task/increment-frontmatter-command.go` — the whole type: `IncrementFrontmatterCommandOperation`, the `IncrementFrontmatterCommand` struct with `TaskIdentifier`, `Field`, `Delta` and `TargetVault`, and its `Validate` method. `TargetVault` is the pattern to copy for an optional, backwards-compatible field: `json:"targetVault,omitempty"` so a legacy producer's JSON is byte-identical, plus a validation rule only if the field must satisfy one.

Read `command/task/increment-frontmatter-command_test.go` — the existing JSON round-trip tests, including the two `TargetVault` cases that pin the omit-when-empty and include-when-set shapes, and the `Validate` describe block.

Read `docs/task-flow-and-failure-semantics.md` — the sentence that says `trigger_count` is "incremented via an atomic `IncrementFrontmatterCommand` (never idempotent at the controller level)" is the claim this field starts to qualify.

Read `docs/dod.md` — the project Definition of Done, including the `## Unreleased` CHANGELOG entry.

Why: when a Job fails with its task already gone from an executor's in-memory store, every executor watching that namespace publishes a synthetic failure for the same Job, and each one sends its own `trigger_count` increment — two executors take a vehicle from 1 to 3 against a cap of 3. The controller (`bborbe/agent-task-controller`) reads the task and PATCHes the frontmatter, so it is the one place a `(job, task)` idempotency check can be atomic. It cannot key the check on the Job unless the command carries the Job name; this repository owns the command type, so the field is added here.
</context>

<requirements>
1. In `command/task/increment-frontmatter-command.go`, add an optional field to `IncrementFrontmatterCommand`:
   - `JobName string` with JSON tag `json:"jobName,omitempty"`, placed after `TargetVault`.
   - Its GoDoc comment states: the Job this increment is for; empty means an unconditional increment (the pre-change behaviour, kept for legacy producers); the consumer may record it to make a repeat increment for the same task and Job a no-op.
   - Do NOT add a validation rule for it: empty is legal and any non-empty string is accepted.
2. In `command/task/increment-frontmatter-command_test.go`, add tests in the file's existing Ginkgo v2 / Gomega style:
   - a round-trip with `JobName` set, asserting the marshaled JSON contains `"jobName":"<value>"` and the unmarshaled field equals it;
   - a round-trip with `JobName` empty, asserting the marshaled JSON does not contain `jobName` (mirroring the existing `TargetVault` omit-when-empty test);
   - a sender-level case in `command/task/increment-frontmatter-command-sender_test.go` (reusing the existing `publishedCmd()` helper) asserting a command carrying `JobName` still carries it on the published CommandObject after `SendCommand`, proving the field survives the real `base.ParseEvent` → `Command.Data.MarshalInto` publish path the controller decodes;
   - a `Validate` case confirming a command carrying a `JobName` still validates (the existing `Validate` describe block already covers the required-field rules — keep those cases passing).
3. Update `docs/task-flow-and-failure-semantics.md` where it says `trigger_count` is "never idempotent at the controller level": state that the command carries an optional `jobName`, and that when it is set the controller may skip a repeat increment for the same task and Job; an empty `jobName` keeps the unconditional increment. Do not rewrite other parts of that document.
4. Add one `## Unreleased` bullet to `CHANGELOG.md` naming the new optional `jobName` field on `IncrementFrontmatterCommand` and why it is carried. If the section does not exist, create it directly above the newest `## vX.Y.Z` header — never rename or edit a released section.
5. Before finishing, re-run `<verification>` and confirm every command passes; walk each requirement above against the change.
</requirements>

<constraints>
- Do NOT commit, push, tag or release. Leave the working tree for the caller.
- The change is purely additive: no existing field, JSON key, operation name or validation rule changes.
- Do NOT make `JobName` required and do NOT reject an empty value — the spawn increment and every legacy producer leave it empty.
- Do NOT touch any other package or add a consumer of `JobName` in this repository; the consumer change lands in `bborbe/agent-task-controller`.
- Tests use Ginkgo v2 / Gomega in external `task_test` packages, matching the existing test files.
</constraints>

<verification>
- `ROOTDIR=/workspace make precommit` — must pass.
</verification>
