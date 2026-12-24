# From Vault Task to Agent and Back

How one pull request becomes a task in the vault, reaches a Kubernetes Job and comes back as a result. Every step names the repository that performs it.

The example is a real review: [`bborbe/agent#209`](https://github.com/bborbe/agent/pull/209) — *"feat: add a wrapper-backed ClaudeRunner"* — opened on 2026-12-11, reviewed by the review bot, and merged the same day. For the mechanics behind each step see:

- [agent-job-lifecycle.md](agent-job-lifecycle.md) — what runs inside a Job, phase by phase
- [task-flow-and-failure-semantics.md](task-flow-and-failure-semantics.md) — retries, escalation and failure routing
- [kafka-schema-design.md](kafka-schema-design.md) — topic and message shapes
- [agent-job-interface.md](agent-job-interface.md) — what every agent implements

## The path at a glance

```
PR opened or updated on GitHub
  │  bborbe/github-pr-watcher      publishes a CreateTaskCommand
  ▼
Kafka  <prefix>-agent-task-v1-request
  │  bborbe/agent-task-controller  creates the task file through vault-api
  ▼
Vault task file  (task_type: pr-review · assignee: pr-reviewer-agent · phase: planning)
  │  bborbe/agent-task-controller  publishes a task event
  ▼
Kafka  <prefix>-agent-task-v1-event
  │  bborbe/agent-task-executor    matches the assignee, spawns a Kubernetes Job
  ▼
Kubernetes Job  (image of bborbe/github-pr-review-agent)
  │  reviews the diff, posts the GitHub review, publishes the result
  ▼
Kafka  <prefix>-agent-task-v1-request
  │  bborbe/agent-task-controller  writes the result back through vault-api
  ▼
Vault task file  (phase: done · status: completed · ## Plan, ## Review, ## Verdict)
```

## Step by step

### 1. The PR opens — `bborbe/github-pr-watcher`

The watcher polls GitHub for open pull requests in its scope. When a pull request appears — or its head commit changes — it publishes a `CreateTaskCommand` to `<prefix>-agent-task-v1-request`. The task it asks for carries:

| Frontmatter | Value for PR #209 |
|---|---|
| `task_type` | `pr-review` |
| `assignee` | `pr-reviewer-agent` |
| `phase` | `planning` |
| `status` | `in_progress` |
| `clone_url` | `https://github.com/bborbe/agent.git` |
| `ref` | the pull request's head commit (`6f563e2a…`) |
| `base_ref` | `master` |
| `title` | `feat: add a wrapper-backed ClaudeRunner` |
| `task_identifier` | a UUID derived from the pull request and head commit |

The title becomes the vault filename: `PR Review github - bborbe-agent - 209 - 6f563e2a - feat-add-a-wrapper-backed-claude-runner`. Drafts, bot authors and untrusted authors are filtered out or parked at `human_review` instead of being reviewed — the watcher's README owns those rules.

### 2. The task is created in the vault — `bborbe/agent-task-controller`

The controller consumes the create command from `<prefix>-agent-task-v1-request` and writes the task file into the vault's task folder. It has no git clone and no Kubernetes access: it reads and writes tasks through [`bborbe/vault-api`](https://github.com/bborbe/vault-api), the typed REST API over the vault, which saves them through [`bborbe/git-rest`](https://github.com/bborbe/git-rest). The vault is never edited by the controller directly.

### 3. The change is published — `bborbe/agent-task-controller`

The controller scans the vault through `vault-api`, sees the new task file, and publishes a task event on `<prefix>-agent-task-v1-event` carrying the task's frontmatter and body. The same event is published for every later change to the file.

### 4. The Job is spawned — `bborbe/agent-task-executor`

The executor consumes the task event. It keeps the tasks whose `status` is `in_progress`, whose `phase` is one the agent is configured to run (`planning`, `execution`, `ai_review`), whose `task_type` (`pr-review`) is in the agent's effective set, and whose `assignee` names a registered agent. `pr-reviewer-agent` resolves to its `Config` custom resource (`agent.benjamin-borbe.de/v1`), which carries the image, environment, resources and secrets. The executor creates one Kubernetes `batch/v1` Job for that task and phase, from the `bborbe/github-pr-review-agent` image.

### 5. The agent reviews the PR — `bborbe/github-pr-review-agent`

The Job runs the review agent. It works in phases, and after each phase publishes its result as an `update` command on `<prefix>-agent-task-v1-request` (the result deliverer lives in `bborbe/agent`):

- **`planning`** — reads the diff and writes the `## Plan` section (scope, files changed, concerns).
- **`execution`** — runs the review and writes the `## Review` section into the task **before** any GitHub call, then posts the review to the pull request: `APPROVE` or `REQUEST_CHANGES`, anchored to the `ref` commit.
- **`ai_review`** — a read-only verifier checks the review against the diff and writes the `## Verdict` section.

### 6. The result comes back — `bborbe/agent-task-controller`

The controller consumes each result command from `<prefix>-agent-task-v1-request` and writes it to the task file through `vault-api`, which saves it through `git-rest`. After the final result the task reads:

```yaml
status: completed
phase: done
assignee: pr-reviewer-agent
```

with `## Plan`, `## Review`, `## Diagnostics` and `## Verdict` in its body. On PR #209 the bot's review was `APPROVED` at 17:03 UTC on 2026-12-11 and the pull request merged at 17:04 UTC. The task is visible to people in `bborbe/vault-ui` (the board) and `bborbe/vault-cli` (the command line).

If a phase cannot finish — the agent reports `needs_input` or `failed`, a Job crashes, or the trigger cap is reached — the task does not silently stop: the controller clears `assignee` or moves the phase so the task surfaces for a person. [task-flow-and-failure-semantics.md](task-flow-and-failure-semantics.md) is the reference for every branch.

## Repositories on the path

| Repository | Role in the path |
|---|---|
| [bborbe/github-pr-watcher](https://github.com/bborbe/github-pr-watcher) | Producer — polls GitHub, publishes the `pr-review` task |
| [bborbe/agent-task-controller](https://github.com/bborbe/agent-task-controller) | Reads and writes the vault task through `vault-api`; publishes task events and result confirmations |
| [bborbe/vault-api](https://github.com/bborbe/vault-api) | Typed REST API over the vault that the controller reads and writes through |
| [bborbe/git-rest](https://github.com/bborbe/git-rest) | The vault writer — commits and pushes the file `vault-api` saves |
| [bborbe/agent-task-executor](https://github.com/bborbe/agent-task-executor) | Consumes task events and spawns one Kubernetes Job per task and phase |
| [bborbe/github-pr-review-agent](https://github.com/bborbe/github-pr-review-agent) | The agent image the Job runs — reviews the PR and posts the review |
| [bborbe/agent](https://github.com/bborbe/agent) | Shared Go types and schemas, the agent SDK and this documentation |
| [bborbe/vault-ui](https://github.com/bborbe/vault-ui) | Operator board over the vault |
| [bborbe/vault-cli](https://github.com/bborbe/vault-cli) | Operator command line over the vault |
