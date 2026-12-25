---
status: completed
summary: Switched vault domain imports from github.com/bborbe/vault-cli/pkg/domain to github.com/bborbe/vault/pkg/domain across all Go files, updated go.mod/go.sum to github.com/bborbe/vault v0.7.0 with go 1.27.5 and dependency upgrades, and updated CLAUDE.md and CHANGELOG.md
execution_id: agent-vault-library-exec-272-switch-vault-cli-to-vault-library
dark-factory-version: v0.201.8
created: "2026-12-25T17:14:22Z"
queued: "2026-12-25T17:14:22Z"
started: "2026-12-25T17:14:31Z"
completed: "2026-12-25T17:26:49Z"
---

# Switch vault-cli imports to github.com/bborbe/vault

<summary>
- The agent takes its shared vault types from the standalone vault library instead of the vault command-line tool
- No source file imports the vault command-line tool's packages any more
- The dependency list names the new library and drops the old one
- Runtime behavior is unchanged and the existing test suite still passes
- Other projects that combine this agent with the old vault tool's types need their own follow-up switch (not part of this change)
- A changelog entry records the switch
</summary>

<objective>
Move the agent's dependency on the vault domain types from the CLI module `github.com/bborbe/vault-cli` to the shared library `github.com/bborbe/vault`, so the agent no longer depends on the CLI as a library.
</objective>

<context>
Read CLAUDE.md for project conventions and docs/dod.md for the Definition of Done.
`github.com/bborbe/vault-cli/pkg/domain` (v0.178.3) and `github.com/bborbe/vault/pkg/domain` (v0.7.0) are NOT type aliases: each defines its own named types, and `TaskPhase` and `TaskStatus` are distinct types in the two modules. The files this repo uses (`task_phase.go`, `task_status.go`, `task.go`, `content.go`) are identical copies in both modules; other files in the package have diverged (`task_frontmatter.go`, `page.go`, `resolve_result.go`, …), which is irrelevant here because the repo uses only `TaskPhase`, `TaskStatus`, `NormalizeTaskPhase`, `NormalizeTaskStatus` and their constants: the exported API (`NewPhase`, `Agent.Run`, and the `Phase.Name` field) now carries `vault/pkg/domain` types — downstream repos that pass `vault-cli/pkg/domain` values (agent-claude, agent-gemini, agent-pi, …) will not compile until they switch too. They are out of scope for this prompt.
`go.mod` currently requires `github.com/bborbe/vault-cli v0.178.3`; the target release is `github.com/bborbe/vault v0.7.0`. Its go.mod declares `go 1.27.5`, so `go get` will also bump this repo's `go` directive from 1.27.4 to 1.27.5 and upgrade several shared bborbe dependencies (collection, errors, http, log, time, validation, ginkgo, gomega); the container toolchain is Go 1.27.5, so this is expected.
</context>

<requirements>
1. In every Go file that imports `github.com/bborbe/vault-cli/pkg/domain`, replace the import path with `github.com/bborbe/vault/pkg/domain` (keep any existing import alias, e.g. `domain "..."`). The files are:
   - agent_agent.go
   - agent_agent_test.go
   - agent_phase.go
   - agent_phase_test.go
   - agent_task-frontmatter.go
   - agent_task-frontmatter_test.go
   - agent_task_test.go
   - delivery/result-deliverer.go
   - delivery/result-deliverer_test.go
   - healthcheck/healthcheck-agent_test.go
2. Run `go get github.com/bborbe/vault@v0.7.0` and then `go mod tidy`, so `go.mod` requires `github.com/bborbe/vault v0.7.0` and no longer names `github.com/bborbe/vault-cli`. `go get` also bumps the `go` directive to 1.27.5 and upgrades several shared bborbe dependencies and ginkgo/gomega; keep those upgrades — do not pin them back.
3. Add a `## Unreleased` section at the top of `CHANGELOG.md` (above the newest `## vX.Y.Z` header) with one bullet:
   `- refactor: switch vault domain types from github.com/bborbe/vault-cli/pkg/domain to github.com/bborbe/vault/pkg/domain`
4. In `CLAUDE.md`, under `## Task Enums (source of truth)`, change the `Defined in ...` line's import path from `github.com/bborbe/vault-cli/pkg/domain` to `github.com/bborbe/vault/pkg/domain`. This is the only non-Go reference to the old module path that describes the code; `README.md` and `docs/task-to-agent-and-back.md` refer to the vault-cli CLI and stay unchanged.
5. Before finishing, re-run the <verification> commands and confirm they pass; walk each summary bullet against the change.
</requirements>

<constraints>
- Do NOT commit — dark-factory handles git
- Do NOT change runtime behavior and do NOT add, remove or rename any types or methods — the only code change is the `pkg/domain` import path (the exported API keeps its names and now carries `vault/pkg/domain` types; that is expected)
- Do NOT bump the version or create a tag
- Do NOT run `go mod vendor`
- Do NOT touch any file other than the Go imports, `go.mod`, `go.sum`, `CLAUDE.md`, and `CHANGELOG.md`
- Existing tests must still pass
- Do NOT edit downstream repos (agent-claude, agent-gemini, agent-pi, …) that consume `github.com/bborbe/agent`; they need their own import switch in a follow-up prompt
</constraints>

<verification>
- `ROOTDIR=/workspace make precommit` — must pass.
- `! grep -rq 'github.com/bborbe/vault-cli' --include='*.go' .` — must succeed (no Go import left).
- `! grep -q 'github.com/bborbe/vault-cli' go.mod` — must succeed (module no longer required).
- `! grep -q 'github.com/bborbe/vault-cli' go.sum` — must succeed (go.sum cleaned).
- `grep -q 'github.com/bborbe/vault v0.7.0' go.mod` — must succeed.
- `grep -q '^go 1.27.5' go.mod` — must succeed (directive bumped).
- `grep -q 'github.com/bborbe/vault/pkg/domain' CLAUDE.md` — must succeed.
- `! grep -q 'github.com/bborbe/vault-cli/pkg/domain' CLAUDE.md` — must succeed (old path gone).
- `grep -q '^## Unreleased' CHANGELOG.md` — must succeed.
- `grep -q 'vault/pkg/domain' CHANGELOG.md` — must succeed (entry present).
</verification>
