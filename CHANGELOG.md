# Changelog

All notable changes to this project will be documented in this file.

Please choose versions by [Semantic Versioning](http://semver.org/).

* MAJOR version when you make incompatible API changes,
* MINOR version when you add functionality in a backwards-compatible manner, and
* PATCH version when you make backwards-compatible bug fixes.

## Unreleased

- feat: admit `claude_session_host` as a task pipeline field, so the vault API accepts and the task controller keeps the machine that created `claude_session_id`. Deploy a vault API carrying this version before any writer that sends the field: an API without it refuses the whole request. Task: 8f46f9fd-0394-4bc2-9bfd-46078640db6e

## v0.159.3

- chore: update github.com/a2aproject/a2a-go/v2 to v2.9.0, github.com/bborbe/collection to v1.21.13, github.com/bborbe/cqrs to v0.6.22, github.com/bborbe/errors to v1.7.5, github.com/bborbe/http to v1.29.4, github.com/bborbe/kafka to v1.31.1, github.com/bborbe/log to v1.7.14, github.com/bborbe/metrics to v0.6.19, github.com/bborbe/time to v1.27.34, github.com/bborbe/validation to v1.5.16, github.com/bborbe/vault to v0.13.3, github.com/onsi/ginkgo/v2 to v2.41.2, github.com/onsi/gomega to v1.47.8

## v0.159.2

- fix: `hack/test-helm-render.sh` no longer pipes into `grep -q` under `pipefail`, where the early exit could kill the producer with SIGPIPE and report a matching check as failed (seen in the alpine agent image)

## v0.159.1

- refactor: switch vault domain types from github.com/bborbe/vault-cli/pkg/domain to github.com/bborbe/vault/pkg/domain

## v0.159.0

- feat(helm): chart 0.23.30 adds `a2aWorkerController.workerHealthCheckPath` — when set (gateway mode), the controller Deployment gets `WORKER_HEALTH_CHECK_PATH` and its Role a `networking.gke.io` `healthcheckpolicies` create grant, so each worker Service gets a GKE `HealthCheckPolicy` pointing the gateway's backend health check at that path (the default `GET /` answers 404 → backend UNHEALTHY → 503 `no healthy upstream`); render cases in `hack/test-helm-render.sh` cover the env + RBAC rule and their absence by default.

## v0.158.0

- feat(helm): chart 0.23.29 adds `a2aWorkerController.workerGatewayName` / `workerGatewayNamespace` — when set, the controller Deployment gets `WORKER_GATEWAY_NAME` / `WORKER_GATEWAY_NAMESPACE` and its Role a `gateway.networking.k8s.io` `httproutes` create grant, so per-worker exposure is an HTTPRoute on that gateway instead of a per-worker Ingress (the controller's Ingress class is hardcoded `traefik`, which a Gateway-edge cluster does not run); render cases in `hack/test-helm-render.sh` cover the env + RBAC rule and their absence by default.

## v0.157.0

- feat(helm): chart 0.23.28 renders a GKE `HealthCheckPolicy` for the a2a-worker-controller Service when `a2aWorkerController.httpRoute.enabled` and `httpRoute.healthCheckPath` are set (default `/healthz`, empty = none). The gateway's default backend health check is GET `/`, which the controller answers 404, so the backend reads UNHEALTHY and the host returns 503 `no healthy upstream`; render cases in `hack/test-helm-render.sh` cover the policy, the default-off case and the empty-path opt-out.
- docs: add `docs/task-to-agent-and-back.md`, an end-to-end walkthrough of one code review from the vault task through the controller, Kafka, the executor and a Kubernetes Job back to the task, linked from the README

## v0.156.0

- feat(helm): chart 0.23.27 adds `a2aWorkerController.httpRoute` (Gateway API HTTPRoute). When `httpRoute.enabled` is true the chart renders an `HTTPRoute` for `httpRoute.hostnames` (default `[ingressHost]`) attached to `httpRoute.parentGateway` and skips the `Ingress` for the same host, so a cluster whose edge is a Gateway (octopus-dev's `gateway-gke-private`) can route the controller; render cases in `hack/test-helm-render.sh` cover the route, the skipped Ingress, the default-off case and a missing parentGateway name.

## v0.155.0

- feat: chart 0.23.26 renders `executor.terminationGracePeriodSeconds` / `executors[].terminationGracePeriodSeconds` on the executor Deployment pod spec when set (unset renders nothing)

## v0.154.1

- docs: name the new code and vault folders in docs, skills and stats3.py

## v0.154.0

- feat: admit `trigger_count_job` in the task PATCH field rule so the task controller's increment-frontmatter PATCH can record the Job of the last counted `trigger_count` bump instead of being refused `400 unknown_field` and dropped whole; it joins `taskPipelineFields` beside the other trigger keys, since the vault API stores and carries it without interpreting it.

## v0.153.0

- feat: add optional `jobName` field to `IncrementFrontmatterCommand` so the task controller can make a `trigger_count` bump idempotent per `(job, task)` and avoid over-counting when multiple executors publish a failure for the same Job; empty keeps the unconditional increment for legacy producers.

## v0.152.1

- fix: admit `running` in the task PATCH field rule so the board's work-on can persist the session marker it writes after flipping the daily note, instead of being answered with a 500 for a write half that already landed. `running` joins `taskPipelineFields` beside `claude_session_id` and `job_started_at` — the API stores and carries it without interpreting it — and is not added to the typed set.

## v0.152.0

- feat: **a `ClaudeRunner` whose child is spawned and supervised by a `claude-wrapper` daemon.** `claude.NewWrapperClaudeRunner(baseURL, config)` is the pod-local migration of the one-shot runner: the same `ClaudeRunnerConfig`, but the child is a wrapper session (`POST /api/1.0/sessions`, `POST …/message`, `DELETE …/{id}`) instead of a direct `claude` exec. The turn's answer is read from the session's event stream, because the wrapper's message route is fire-and-forget. The runner logs the wrapper's own session id, state and cwd (read from `GET /api/1.0/sessions`) so a job's pod log carries the evidence that its Claude session is wrapper-hosted. `AllowedTools` travels as the child's `--allowedTools` and forces `permission_mode=dontAsk`, because the wrapper's default (`bypassPermissions`) would silently widen a restricted child. Change set: `claude/wrapper-runner.go`, `claude/wrapper-runner_test.go`, `CHANGELOG.md`. Task: 9c4e7a2b-3f61-4d08-b5a2-6e1f0c9d7a34

- chore: bump `golang.org/x/net` v0.62.0 → v0.64.0 (with `x/sync`, `x/sys`, `x/term`, `x/text`), clearing GO-2026-7051 — excessive CPU consumption in IDNA processing, reachable from the wrapper runner's `http.Client.Do`. The advisory postdates the last master CI run, so `make vulncheck` fails on master too until this lands.

## v0.151.0

- feat: add the `TaskTypePi` task type (`"pi"`) so the pi runtime's domain work can be named distinctly from `llm`, which currently spans the `agent-claude` and `agent-pi` binaries. `Validate()` already admits it (`^[a-z0-9-]+$`). Change set: `agent_task-type.go`, `agent_task-type_test.go`, `CHANGELOG.md`. Task: e3f8e09d-6502-4943-a222-86871e6bc1a2

## v0.150.0

- feat(claude): add opt-in `ClaudeRunnerConfig.StreamLogPath`, which appends the CLI's raw stdout stream-json to a file as the runner reads it. The runner consumes that stream through a pipe and otherwise keeps it in memory only (`glog.V(4)`), so no durable copy of a run's invocation and tool events exists today; a consumer that sets the path gets one, and unset means unchanged behaviour.

## v0.149.0

- feat(helm): reject a `zombieJobTimeoutSeconds` below the Config CRD minimum (30) at render time, naming the agent and value, instead of failing later at admission; the minimum is read from `helm/crds/config-crd.yaml` so it cannot drift; render cases in `hack/test-helm-render.sh` cover below-min, valid, `0`, and CRD-tracking; chart 0.23.24→0.23.25.

## v0.148.3

- chore: remove stale vulnerability ignore IDs that no longer apply (govulncheck, trivy)

## v0.148.2

- fix: admit the `created` task-frontmatter key in `TaskPipelineFields`, so a recurring create that carries it is not refused whole. `recurring-task-creator`'s AI Knowledge Sharing template stamps `created: "{{current_date}}"` because vault-cli's closure gate reads exactly that key to decide whether a task is grandfathered out of the DoD staleness check — so the key is load-bearing on the write, not metadata. Measured 2026-11-22 on `agent-task-controller-seibert-personal-0`: every hourly create answered `400 unknown_field field=created`, the command was dropped with it, and the weekly instance never materialized. Stored without interpretation, beside `created_by` and `date`.

## v0.148.1

- fix(helm): **allow `generativelanguage.googleapis.com` in the sandbox egress proxy so `trading-backtest-agent` can reach Gemini.** The agent calls Gemini in-process through `google.golang.org/genai` — `pkg/factory` builds the planning-phase content parser and the liveness `healthcheck-gemini` step on it, and the image is `FROM scratch` by design so there is no CLI fallback — but the proxy's tinyproxy filter is `FilterDefaultDeny=Yes` and carried no entry for that host, so every Job died `Post "https://generativelanguage.googleapis.com/v1beta/models/<model>:generateContent": Filtered` before a task could be parsed. Observed on `agent-backtest:v0.1.0` on nuke dev and prod. One anchored regex, single host: `^storage\.googleapis\.com$` stays bare because it is the Go module proxy's exact redirect target, and the rest of the googleapis estate stays closed. Chart 0.23.23→0.23.24.

## v0.148.0

- feat: add `TaskPatchFieldAdmitted` plus `TaskTypedFields` / `TaskPipelineFields` / `TaskPatchFields` as the one rule for which task-frontmatter keys a task PATCH may name. The rule lives in this SDK beside the `Task` payload both consumers already import, so the vault API's request validation and the task controller's result writer can call it instead of each keeping a list that drifts; the enumerated sets stay closed while `metrics_*` is admitted by prefix, and `max_retries` is enumerated because a result PATCH carries an operator-set value the API would otherwise refuse.

## v0.147.3

- fix(helm): grant the executor cluster-scoped `list` on `apps/statefulsets`, which its cross-namespace service sweep and orphan reaper have always needed and never had. `ServiceReconciler.removePreviousNamespaceCopies` and `ReapOrphanedCopies` list StatefulSets cluster-wide by design — a copy can live in any namespace the executor ever deployed to, so a per-namespace Role cannot answer them — but the ClusterRole granted only `customresourcedefinitions`, so both paths were refused on every tick for every Config. Observed on nuke dev 2026-11-19: `event=service_namespace_sweep_failed config=trading-strategy-prototype-agent error=statefulsets.apps "trading-strategy-prototype-agent" is forbidden: User "system:serviceaccount:agent:agent-task-executor" cannot list resource "statefulsets" in API group "apps" at the cluster scope`, ~23×/min per executor. The grant is read-only and single-resource: `list` and nothing else. Chart 0.23.22→0.23.23.

## v0.147.2

- fix(pi): read the answer from a reasoning-only assistant message. `lastTextContent` accepted only `type == "text"` blocks, so a message whose sole content was a `thinking` block returned `""` and the run reported `no result found in pi CLI output` on a prompt the model had answered. `piContent` now carries `thinking`, and `lastTextContent` falls back to it — a text block still wins when both are present, so nothing changes for a normal response. Measured 2026-11-19 on dev `pi-headless` with one pinned pi CLI and one pinned catalogue: the same `2 + 2` prompt returned `out=98` (parsed) and `out=191` (empty), so the failure tracked the response shape rather than the code — which is why it read as intermittent. Covered by two specs: a reasoning-only `message_end` yields its thinking text, and a message carrying both blocks still returns the text.

## v0.147.1

- fix(pi): carry the captured stdout tail and stderr in the `no result found in pi CLI output` error. The empty-result path returned a bare message, so a run where pi exited 0 with nothing the parser recognised was indistinguishable from a vocabulary mismatch — the two need opposite fixes, and the evidence was already in hand (the tail ring buffer and the stderr buffer) but discarded. Measured 2026-11-19 on a dev `pi-headless` run: the router answered `status=200 in=7 out=191` and the runner failed in 4.2 s reporting only `no result found in pi CLI output`, with neither pi stream reaching the Job log because the runner redirects both. The non-zero-exit path already carried both; the empty-result path now does too.

## v0.147.0

- feat(chart): **expose the keel policy as `keel.policy` instead of a hardcoded `force` literal (chart 0.23.22).** `keel.sh/policy: force` was written into all four annotation blocks across three templates, and only `keel.enabled` / `keel.pollSchedule` were values, so the policy could not be set from a values file and an edit made on the live object was rewritten by the next apply. The templates now render `{{ .Values.keel.policy }}`, defaulting to `all` — the policy chosen on 2026-11-09, when `all` was preferred over removing the annotation because removal also stops image updates. Behaviour change for anyone relying on the old default: a `keel.enabled: true` render now emits `policy: all` rather than `force`. `keel.sh/match-tag` stays a literal and is not converted here. Change set: `helm/values.yaml`, `helm/templates/executor-deployment.yaml`, `helm/templates/controller-statefulset.yaml`, `helm/templates/recurring-task-creator-statefulset.yaml`, `helm/README.md`, `CHANGELOG.md`.

## v0.146.0

- feat(delivery): **carry the run's four token counts onto the task file.** `ClaudeResult` already parses `input_tokens`, `output_tokens`, `cache_read_input_tokens` and `cache_creation_tokens` and meters them to Prometheus, but `AgentResultInfo` and the deliverer carried only turns and interaction count, so the counts never reached the vault. They now flow `ClaudeResult` → `Result` → `AgentResultInfo` → the published frontmatter as `metrics_input_tokens`, `metrics_output_tokens`, `metrics_cache_read_tokens` and `metrics_cache_creation_tokens`, and each run is also appended to a `metrics_runs` history list — the flat keys are last-write-wins, so a redriven task would otherwise lose earlier runs and a per-window budget would undercount. A run with no usage summary publishes no token key rather than a false zero, matching the existing turn-count absence rule. Change set: `agent_status.go`, `agent_step.go`, `agent_runner.go`, `claude/agent-step.go`, `delivery/result-deliverer.go`, `delivery/result-deliverer_test.go`, `CHANGELOG.md`.

## v0.145.1

- fix(delivery): **stamp `last_result_status` on the Kafka delivery path too.** `applyStatusFrontmatter` (the content-generator path) has stamped it since v0.141.1, and that release's entry claimed "every delivered result" — but `applyResultFrontmatter` (`result-deliverer.go`), which is the path a Go agent publishing over Kafka actually takes, merged only status, assignee and phase. So the key kept whatever the spawn notification wrote (empty) on the majority path, and `agent-task-executor`'s succeeded-Job park could not tell a deliberate park from a run that reported `failed` and exited 0; its `recentlySucceeded` bypass, which keys on this field, never fired. Measured 2026-11-14 on `bborbe/trading`'s strategy-prototype agent after it was bumped to `bborbe/agent v0.141.1`: the run carried `build commit=a49ee51` and still left `last_result_status: ""` while publishing `{"Status":"failed"}`. The value mapping is the shared `lastResultStatusValue` helper, not a second implementation, so the two paths cannot drift into different notions of the same field. Covered by `stamps last_result_status from the result status` in `delivery/result-deliverer_test.go` — the test the missing stamp would have failed, and the assertion whose absence let the claim and the code disagree for a release. Change set: `delivery/result-deliverer.go`, `delivery/result-deliverer_test.go`, `CHANGELOG.md`.

## v0.145.0

- feat(helm): **`executor.env` and `executors[].env` — a values passthrough into the executor container env (chart 0.23.20).** A setting the executor binary reads but the chart does not model had no supported route into the pod: the template rendered a fixed `env:` list, so the only option was `kubectl set env` against the live Deployment, which the next `helm upgrade` silently drops because the whole block is re-rendered from values. The dict is merged last, so a deliberate override of a chart-rendered key wins; per-executor entries default to `executor.env`. Two invariants are guarded with the same failure the sibling `controllers[].env` already raises — `LISTEN` (must keep matching the containerPort and both probes) and `NAMESPACE` (must stay the pod's own fieldRef) — because a second, differently-worded guard would leave the next reader unable to tell which is authoritative. Default `{}`: every existing install renders byte-identically. Covered by three new cases in `hack/test-helm-render.sh` (per-executor + inherited rendering on all three executors, no key by default, and the invariant rejection). First user: `SKIP_CRC_CORRUPTION` on `agent-task-executor`, set through `bborbe/nuke`'s `values-dev.yaml`. Change set: `helm/Chart.yaml`, `helm/templates/executor-deployment.yaml`, `helm/values.yaml`, `helm/README.md`, `hack/test-helm-render.sh`, `.github/workflows/ci.yml`, `CHANGELOG.md`.

- ci: **the Trivy install no longer uses `apt-key`.** Ubuntu 26.04, the current `ubuntu-latest` image, removed `apt-key`, so the step died with `sudo: 'apt-key': command not found` on every run from 2026-11-14 on — including runs whose diff touched no workflow. Replaced with a pinned `0.76.2` release tarball whose SHA-256 is verified before unpacking; the tarball is downloaded under the asset's own name because `sha256sum -c` resolves each checksum line against a file of that name.

## v0.144.0

- feat(ci): add a `check-task-link` gate that fails a PR whose body carries no `Task: <task_identifier>` line

## v0.143.0

- feat(chart): render `runWindow` and `runBudgetSeconds` from the agent values into the Config spec (chart 0.23.19). Both are optional, and unset renders byte-identically to 0.23.18. The chart templates every spec field explicitly — there is no passthrough — so a new field needs a line here or the value is silently ignored; `helm/crds/config-crd.yaml` gains the matching schema because the CRD sets `preserveUnknownFields: false` and would otherwise prune the new keys from every Config.

## v0.142.0

- feat(chart): add `sandbox.gitRestApp`, rendering a `git-rest` egress peer for the sandbox (chart 0.23.18). The sandbox catalog had no peer for the vault's git-rest, so a sandboxed agent could not reach the `/api/v1/files/{path}` API its `scripts/vault-*.sh` helpers speak: on sun, `git-rest-openclaw` was admitted by no policy rule, and `sandbox.vaultApiApp` cannot carry it because that value selects the vault-api pod label for a different API (the typed task/claim surface). The new value mirrors `vaultApiApp` end to end — the peer is appended only when the value is set, `agent.sandboxPeerHost` returns `<app>.<peerNamespace>`, `agent.sandboxPeer` renders a namespace+pod rule on 9090, and `agent.proxyEnv` adds that host to `NO_PROXY`. That last part is load-bearing rather than cosmetic: without it the call is routed to the egress proxy and comes back `403 Filtered`, which reads as a vault outage. The domain validation now also rejects a `git-rest` peer with no `gitRestApp`, exactly as it already does for `vault-api`. Unset renders byte-identically to 0.23.17.

## v0.141.1

- fix(delivery): stamp `last_result_status` on every delivered result, and match frontmatter keys whole in `SetFrontmatterField`. Every branch of `applyStatusFrontmatter` flattens the agent's own status into the task's lifecycle value — `in_progress` for done-without-next-phase, `needs_input`, `failed` and the unknown case, `completed` only for a done result whose next phase is terminal — so the raw status was unrecoverable downstream. `agent-task-executor`'s succeeded-Job park needs it: a Job that exits 0 while reporting failure is not a deliberate human park, and without the field the executor can see only the exit code and infers the wrong one. The value is narrowed to the four `AgentStatus` constants before it is written — `AgentStatus` is a plain string type and results are synthesized on more than one path, so an unrecognised value becomes `unknown` rather than being interpolated unquoted into YAML, where a newline or a colon could terminate the block or inject keys. The second half is the reason the first half works: `SetFrontmatterField` tested `strings.Contains(frontmatter, key+":")`, which matches any longer key ENDING in this one, so writing `status` while `last_result_status:` was present took the replace branch, found no line starting with `status:`, and silently wrote nothing. It now matches the key as a whole line. The same helper also anchors at column zero and the replace loop stops at the first match: `TrimSpace` accepted an indented nested key, and rewriting it at column zero hoisted it (`metrics:\n  status: open` became `metrics:\nstatus: done`, leaving `metrics` null); and rewriting every match could produce two top-level duplicates, which makes the YAML parse fail — `ParseMarkdownFrontmatter` swallows that error and returns an empty map, losing the delivered task's whole frontmatter.

## v0.141.0

- feat(chart): render `spec.targetVault` on a Config (chart 0.23.17). `templates/agents.yaml` enumerates every Config spec field by hand — each of `maxConcurrentJobs`, `rerunOnLostClaim` and `jobNamespace` has its own `{{- if }}` block — so a `targetVault:` key in a values file rendered nothing and the field never reached the Config CR. The healthcheck probe in `agent-task-executor` v0.59.0 reads this field to pin a lane's probe record to one vault; without the render the probe keeps writing one copy per executor. `helm/crds/config-crd.yaml` declares the property too, because that CRD sets `preserveUnknownFields: false` and an undeclared field is pruned. **These two lists must move together**: the Go `ConfigSpec` in `agent-task-executor` and this template are hand-maintained copies of one schema, and this bug exists because they drifted.

## v0.140.0

- feat(claude): add `ClaudeRunnerConfig.SessionID` so a caller can pin the CLI session id of the spawned process; a non-empty value is validated against `isValidSessionID` before it reaches the argv and is passed as `--session-id` in both the streaming session and the one-shot runner, while an empty value leaves the argv unchanged

## v0.139.7

- fix(chart): allow `^.*\.docker\.io$` through the egress proxy (chart 0.23.16). `github-releaser-agent`'s post-release image check HEADs `registry-1.docker.io/v2/<repo>/manifests/<tag>` and the Bearer-token flow hits `auth.docker.io`; neither was on the tinyproxy allowlist, so the probe died as `Head "…": Filtered` and the check recorded `image_exists: false` — indistinguishable from a genuinely imageless release. Measured on `bborbe/agent-task-executor` v0.57.5. `docker.com` stays closed: the manifest HEAD never touches the website or the Cloudflare blob CDN

## v0.139.6

- chore: restate the `do-not-merge` gate message to name its bypass actors — the Admin repository role and Integration `3907226`, both `bypass_mode: always` in the `master-protection` ruleset — instead of asserting an unqualified block

## v0.139.5

- fix(claude): an empty or whitespace-only output section is no longer treated as completed work, so a task whose body carries a bare `## Result` heading is re-dispatched and claude runs instead of the Job failing with `agent run returned no result`; a section with content still skips, preserving spec 051's single-step idempotency

## v0.139.4

- fix: log subprocess environment key names only, so a secret under an unmapped key name can no longer reach the pod log; `RedactForLog` now stars every value

## v0.139.3

- fix(helm): grant the executor Roles `get` on the `pods/log` subresource. `pods/log` is a separate RBAC resource — the existing `pods` rule does not cover it, so without this the executor's log read is a 403 and the spec-021 failure-log capture would silently produce an empty tail on every failed Job. Both Roles carry it: the control-namespace Role `agent-task-executor` and the sandbox-scoped Role `agent-task-executor-sandbox`, because a Config that sets `jobNamespace` runs its Jobs in the sandbox namespace and never consults the control-namespace grant; the out-of-domain hand-written Role recipe in the README now names the grant too. Pinned by matching render assertions in `hack/test-helm-render.sh`. Chart 0.23.14→0.23.15.

## v0.139.2

- fix(claude): **make `ALLOWED_TOOLS` restrict headless sessions instead of only pre-approving.** The one-shot runner and a decider-less streaming session now spawn the CLI with `--permission-mode dontAsk` whenever an allowed-tools list is configured, so a tool outside the list is refused rather than silently executed — including every `mcp__*` tool and every `Bash` command not matched by a `Bash(...)` entry. When the list contains neither `Edit` nor `Write`, the two write tools are also passed to `--disallowedTools` as an explicit belt-and-braces deny. An empty list is unchanged (no permission flags, unrestricted as before), and a streaming session with a permission decider keeps its `manual` mode. Membership is an exact comparison via the new `AllowedTools.Contains`, so a longer name such as `MultiEdit` or `mcp__server__Write` cannot be mistaken for the write tool.

## v0.139.1

- fix: redact env values whose key contains `PEM`, so `GITHUB_APP_PEM` (the GitHub App private key) is no longer printed verbatim by the subprocess env debug log

## v0.139.0

- feat(skills): **point the `launch-agent` Config CRD template at the in-cluster `claude-code-router` (`deepseek-v4-flash-max[1m]`) instead of the retired MiniMax default, so a newly scaffolded agent calls a live endpoint rather than one that expires on 2026-11-16.** The router is the fleet default and holds the provider tokens, so the rendered agent carries no provider credential of its own for model access; `ANTHROPIC_AUTH_TOKEN` stays in the Secret as a non-empty placeholder on the router tier (the router gates nothing) and as the provider token on the direct-provider tiers. The interview's runtime-tier question now recommends the router tier and its security-boundaries question no longer names the dead MiniMax TeamVault ID.

## v0.138.0

- feat(chart): **add `prometheus` to the sandbox peer catalog, so a sandboxed agent can query Prometheus directly.** The catalog is a fixed list and an unknown name fails the render, so a domain cannot opt into a peer the chart does not know. A read-only service-analysis agent answers "requests vs actual usage" questions from `/api/v1/query`, and nothing in the sandbox can reach the cluster's Prometheus today: the kube-apiserver is not a peer either, so the API-server proxy is no alternative. The peer mirrors `pushgateway` — pinned to the `monitoring` namespace, selector `app: prometheus`, port 9090, read from the live Service and pod rather than assumed. It also joins `agent.sandboxServicePeers`, so `prometheus.monitoring` lands in the injected `NO_PROXY` instead of being routed through the egress proxy and refused; `hack/test-helm-render.sh`'s `NO_PROXY` expectation moves with it. Domains that declare `peers` explicitly are unchanged until they list `prometheus`. Chart `0.23.14`.

## v0.137.0

- feat(claude): **add an opt-in `ClaudeRunnerConfig.RunAsUID` privilege drop, so the spawned Claude CLI can run as an unprivileged numeric user id while the parent keeps a credential in its own root environment.** Both the one-shot runner and the long-lived session apply it at their spawn sites, setting `Gid` to the same id and clearing supplementary groups; the zero value leaves `SysProcAttr` nil, so existing callers are unchanged. The caller owns the directories the CLI writes to. The `claude plugin …` setup path now runs with an allowlisted environment instead of inheriting the parent's, so a credential the parent holds is not readable from a root child's `/proc/<pid>/environ`; `CLAUDE_CONFIG_DIR` is omitted there so a session-writable config directory is never handed to a root process.

## v0.136.0

- fix(delivery): a `failed` result that advanced no phase now omits `phase` from the published payload, so a phase parked while the Job was running (e.g. `human_review`) survives the controller's on-disk-first merge and the task is not re-spawned. A `failed` result after an in-process advance still publishes that advanced phase, and a `glog.V(2)` line records the dropped Job-start phase. ⚠️ The controller's planning-retry gate must read the on-disk phase instead of the payload — that companion change (`bborbe/agent-task-controller`, separate PR) must land and deploy before or with this one.

## v0.135.0

- feat(helm): **add a `controllers[].env` passthrough, so a controller can be given an environment variable the chart does not model as a first-class key.** The controller StatefulSet template emitted a fixed list (LISTEN, SENTRY_DSN, GATEWAY_SECRET, BRANCH, TOPIC_PREFIX, KAFKA_BROKERS, GIT_REST_URL, VAULT_API_URL, VAULT_NAME, POLL_INTERVAL, TASK_DIR, DATA_DIR, NO_SYNC, AUTO_INJECT_TASK_IDENTIFIER, CLUSTER, PUBLISH_UNTAGGED, NAMESPACE) with no generic escape hatch, so a value the controller reads from its own process environment could not be set from values at all. Needed first for `HUMAN_ASSIGNEES`: `ClearAssigneeIfHumanReview` retains a `human_review` assignee only when it is in that set, and an unset variable parses to an empty set — which reproduces the old clear-everything behaviour exactly, so a human-owner fix would deploy and silently do nothing. Rendered after the chart's own keys so a deliberate override wins (later entries win in a k8s env list) and before `NAMESPACE`, which must stay the pod's own fieldRef. ⚠️ An entry naming `LISTEN`, `DATA_DIR` or `NAMESPACE` **fails the render**: the first two are chart invariants rather than operator configuration — `LISTEN` must match `containerPort: 9090` and both probes, `DATA_DIR` must stay inside the volume mounted at `/data` — so overriding them would silently produce a crash-looping pod or a bolt DB written outside its PVC. `hack/test-helm-render.sh` gains a controllers fixture; it previously rendered only `controllers: []`, so this range had no coverage at all. Chart `0.23.12` → `0.23.13`.

## v0.134.1

- fix(helm): **pre-create the egress-proxy log file `0666`, because the failing object was the file and never the directory.** `tinyproxy` creates `/var/log/tinyproxy/tinyproxy.log` as uid 100 with mode **0600**, and the entrypoint's `touch` (`run.sh:156`) runs *after* `Tinyproxy service started successfully` — as root. With `DAC_OVERRIDE` dropped, root is "other" on a 0600 file it does not own, gets `EACCES`, and `run.sh` exits 1. That single fact explains all three failed attempts: `0.21.2` bypassed the file permission with `DAC_OVERRIDE` and worked, while `0.23.9`'s `emptyDir` and `0.23.10`'s `fsGroup: 100` both make the **directory** writable — and a 0600 file has no group or other bits for either to help with. Verified 2026-10-29 by applying `0.23.11` to dev: pod `egress-proxy-7fc54d44d-vqjk5` went `0/2 Error` with `touch: /var/log/tinyproxy/tinyproxy.log: Permission denied`, then rolled back to `0.23.8`. An `initContainer` now creates the file and chmods it `0666` before the proxy starts, so tinyproxy appends to an existing file and root's `touch` succeeds as "other". No capability is added back — which is what the `emptyDir` was trying to achieve in the first place. Chart `0.23.11` → `0.23.12`. ⚠️ The capability list is unchanged (`SETUID`/`SETGID` only); this is a volume-and-file fix, not a privilege widening.

## v0.134.0

- fix(delivery): **delete `retry-bound.go`, the last writer of the retired `retry_count` field, and with it the deliverer's own escalation arm.** `retry_count` was retired, but `delivery/retry-bound.go` still defined `writeRetryCount` and called it from both delivery paths, keeping a second, contradictory notion of retry state beside the controller's `trigger_count` cap. Deleted the file and its eleven callers (`result-deliverer.go` ×7, `content-generator.go` ×4), plus `triggerCountAtCap`, which its last call sites left defined-and-unused; eight specs asserting the writer went with it. **Behaviour change, recorded deliberately:** the deleted arm fired on `exhausted || triggerCountAtCap(fm)`, and `triggerCountAtCap` used the library default of 3 — so a task carrying neither `max_triggers` nor `ref` lost its assignee on the third failed trigger, while the controller's `applyTriggerCap` deliberately skips exactly that class (`TriggerCapEngaged`) because the default-3 fallback "would kill the loop". Deleting the arm aligns both write paths; the one change is that a plain task now keeps its assignee across failed triggers. `exhausted` was already inert — `nextRetryCount` derived from `RetryCount()`, a field with no writer, so the streak could never climb past 1. **No consumer can reference the removed symbols:** all nine are unexported, so the change is compile-safe at every pin even though `delivery/retry-bound.go` is present at `v0.133.0`, `v0.132.5` and `v0.131.0` — the tags the workspace's three highest pins carry. A consumer that bumps past this release inherits the behaviour change above.

## v0.133.0

- feat(chart): **add `frontend-report` and `frontend-backtest` to the sandbox peer catalog, so a sandboxed agent can reach the trading report and backtest frontends.** The catalog is a fixed list and an unknown name fails the render, so a domain cannot opt into a peer the chart does not know — and `trading-hypothesis-agent` runs in `trading-sandbox` with `REPORT_SERVICE_URL` and `BACKTEST_SERVICE_URL` naming exactly those two Services, which live in `dev`. A bare name resolves to `<name>.trading-sandbox.svc.cluster.local` and fails, and an FQDN without the peer would only turn that DNS failure into a policy denial. Both names also join `agent.sandboxServicePeers`, the union rendered when a domain omits `peers`, matching the existing treatment of `frontend-gateway` and `frontend-strategy`. Chart `0.23.11`; the selector is `app: frontend-report` / `app: frontend-backtest` in `sandbox.peerNamespace`, port 9090, read from the live Services rather than assumed. `hack/test-helm-render.sh`'s `NO_PROXY` expectation moves with the union.

## v0.132.5

- fix(delivery): **a finished agent run no longer republishes the phase it started from, so a late result cannot un-park a task.** A deliverer is built per Job with that Job's `originalContent`, so every result that advances nothing — done with empty `NextPhase`, `in_progress`, `needs_input`, unknown status — republished the Job-start phase over the live one. Measured 2026-10-28: a Job started at 19:44 in `planning`, an executor parked the task at `human_review` at 20:08 and 20:22, and a late publish at 20:51 wrote `planning` back, making the task eligible and re-running it on a second cluster. The Kafka payload now omits `phase` on those branches, which the controller's `MergeFrontmatter` treats as "keep the on-disk value"; the file deliverer carries the on-disk phase forward instead, since a whole-file write cannot omit the key. The `failed` branch still publishes its phase because the controller's planning-retry gate reads it from the payload.

## v0.132.4

- fix(helm): **pin the egress-proxy log volume's ownership with `fsGroup`, because `0.23.9`'s emptyDir was only writable by luck.** `0.23.9` replaced `DAC_OVERRIDE` with an `emptyDir` at `/var/log/tinyproxy`, on the reasoning that kubelet creates it root:root and the entrypoint runs as root. Measured on nuke dev 2026-10-28, two replicas of the same ReplicaSet — same image digest, same node, same manifest — disagreed: `egress-proxy-74d9889cc7-2jd5w` wrote its log, and `…-4sx7p` went `CrashLoopBackOff` with `touch: /var/log/tinyproxy/tinyproxy.log: Permission denied` and `Could not tail … Exiting`, the exact failure the emptyDir was meant to remove. The emptyDir's mode comes from the kubelet's umask and the entrypoint writes as the image's uid 100, so a root:root `0755` directory is unwritable to it; whether a pod starts was decided by a mode the chart never set. `fsGroup: 100` with `fsGroupChangePolicy: OnRootMismatch` makes the volume group-writable by construction, and re-chowns only when the existing mode is actually wrong rather than on every restart. The capability list is unchanged — still `add: [SETUID, SETGID]`, no `DAC_OVERRIDE`. Chart `0.23.9` → `0.23.10`.

## v0.132.3

- fix(helm): mount an `emptyDir` at `/var/log/tinyproxy` and drop `DAC_OVERRIDE`. Chart `0.21.2` added the bypass so the root entrypoint's final `touch` on `/var/log/tinyproxy/tinyproxy.log` would succeed; the image ships that directory as uid 100 / mode `0755`, so root is "other" there and gets `EACCES`. A writable volume fixes the same failure with no capability at all, which matters because this is the one container that enforces agent egress. `SETUID`/`SETGID` stay — tinyproxy needs them for its own privilege drop. Chart `0.23.8` → `0.23.9`.

## v0.132.2

- fix(helm): **`controllers[].vaultApiUrl` now renders `VAULT_API_URL`, so a controller at `v0.22.0`+ can start at all.** Controller `v0.22.0` moved to a typed `vaultapi.Client` (`vaultapi.NewClient(a.VaultAPIURL, a.GatewaySecret, …)`) and fails closed at construction: `if a.VaultAPIURL == "" { return errors.Errorf(ctx, "VAULT_API_URL is required") }`. The chart had no key for it — `vaultApiUrl` existed only under `executors[]` (added for #805), and the `controllers[]` schema carried `gitRestUrl`, `taskDir`, `branch`, `topicPrefix`, `kafkaBrokers` and nothing for vault-api. So the env rendered empty and every controller crash-looped on startup. Measured 2026-10-28 on nuke dev: pinning the three dev controllers to `agent-task-controller:v0.22.2` put all three into `CrashLoopBackOff` with `application failed: VAULT_API_URL is required`, and dev had to be rolled back to `v0.19.0`. The key is **not** derived from `gitRestUrl`: vault-api is a different Service (`vault-api-<vaultName>`) with gateway-secret auth, so a derived default would silently address an endpoint that cannot answer. It reuses the controller's existing `gatewaySecret` — there is no separate vault-api secret key, matching the binary's `NewClient` signature. Empty renders `""`, so a controller pinned below `v0.22.0` is unaffected; verified both ways with `helm template` (exit 0, `value: ""` when unset). Chart `0.23.7` → `0.23.8`.

## v0.132.1

- fix(helm): **admit `bborbe.sentry.io` to the egress-proxy allowlist.** The list carried `^sentry\.io$`, which is anchored and therefore matches only the apex — tinyproxy's `FilterDefaultDeny` refused every Sentry subdomain, so `sentry-analyzer-agent`'s `scripts/sentry-read.sh` got `Proxying refused on filtered domain "bborbe.sentry.io"` (an HTTP 403 the agent misreported as auth). Added `^.*\.sentry\.io$` beside the apex entry; the count is now 33. Sentry is a named permitted destination in the parent goal `Agent Egress Is Default-Deny` (SC4); this is the proxy's destination allowlist, not a NetworkPolicy widening. Chart `0.23.7`.

## v0.132.0

- feat(images): **add `agent-shell-probe`, a shell-entrypoint image that runs a command the task body supplies.** Every egress assertion that names a private IP or an in-cluster Service has been unprovable in this fleet: `Config.spec` carries no `command`/`args` field and `pkg/spawner/job_spawner.go` sets only `Image`, `Env` and resources on the container, so the shell has to come from the image — while every existing image is either an LLM agent whose own guardrail forbids `192.168.x` and `*.svc` cluster DNS, or a Go binary running a fixed workload. The entrypoint extracts a fenced block whose info string is exactly `probe-sh` from `TASK_CONTENT` and runs it with `sh -x`. It exits `0` once a non-empty block was found and executed, whatever the block returned — a refused connect is the result the vehicle exists to record, and a non-zero exit would make the executor publish a synthetic failure that hides the denial. Every refusal exits `2` with its own message: no fence, an **unterminated** fence (which would otherwise run the rest of the task body as shell), an empty block, and a parser error are reported separately rather than conflated with "nothing found". Fence lines tolerate surrounding whitespace, CRLF is normalised, and the first block wins. The image is `alpine:3.23` pinned **by digest** plus `curl`; busybox supplies `sh`, `nc` and `awk`. It widens no egress: the executor labels every spawned Job `app: agent`, so the live `*-sandbox-egress` policy selects it, and the Config that runs it accepts only `task_type: probe` — both named in `images/shell-probe/README.md` § Safety posture, since neither is verifiable from this repo. `make probe-image-build` / `probe-image-upload` publish it; the agent Config and the `MIRROR_IMAGES` pin live in `bborbe/nuke`.
- test(images): exercise `images/shell-probe/probe.sh` on the host via `hack/test-shell-probe.sh`, wired into `make test` as `test-shell-probe` — no Docker daemon needed. Eleven cases cover a valid fence, prose outside the fence never executing, no fence, an unclosed fence, an empty block, a failing command still exiting `0`, CRLF, an indented fence, the `PROBE_COMMAND` override, and first-block-wins. The failure this guards is silent: a regression in the fence regex still builds green and produces a Job that runs the wrong thing, or the whole task body.
- fix(build): include `Makefile.docker` **after** the `default:` rule. Make takes the first non-dot rule it reads as the default goal, and `Makefile.docker`'s first target is `probe-image-build`, so including it at the top made a bare `make` attempt a docker build and exit `1` when `VERSION` was unset, instead of running `precommit`. CI was unaffected (it runs `make precommit` explicitly); the documented default entry point was not.
- fix(deps): bump `golang.org/x/net` `v0.61.0` → `v0.62.0`. Trivy's database picked up two CVEs (`CVE-2026-78661`, `CVE-2026-97045`, both quadratic-complexity / namespace-transition defects in `html`) against `v0.61.0`, which turned `make precommit` red on every open PR without any code change — the dependency was already at that version on master. Patch bump, no code change; `make trivy` is clean afterwards. Unrelated to the image above and included here only because it blocks CI.

## v0.131.0

- feat(helm): **a Config can declare itself the designated default for a task type.** `spec.defaultForTaskTypes` is now rendered from the `agents` values and mirrored into the chart's own `helm/crds/config-crd.yaml`, matching `configSpecProperties()` in `agent-task-executor`. That binary rewrites the cluster's Config CRD from Go on every start with `PreserveUnknownFields: false`, so this chart copy must follow it and never lead it — a chart-only field is pruned within seconds and reads as "the operator never set it". Without this render line the resolver's new input can never reach a CR. Chart `0.23.6`.

## v0.130.1

- fix(helm): render each agent's `ResourceQuota` into every sandbox namespace and grant `resourcequotas` on the sandbox-scoped Role, so the executor's pod-quota read stops falling back to the declared cap. The executor resolves the quota in the namespace it will spawn the Job into, not in the control namespace — correct design, since only a quota there can refuse the pods — but the chart rendered quotas into the control namespace only, and the sandbox Role granted no `resourcequotas` at all. Measured on nuke prod 2026-10-26 with chart 0.23.4: 50 `pod_quota_read_failed` events in 30 minutes and `quota=0` on every `concurrency_admit` line, while Jobs ran in `development-sandbox` and all seven quotas sat in `agent`. Both halves were required — the read was forbidden **and** there was nothing to read — and the failure is silent by design, because the limiter falls back to `maxConcurrentJobs` rather than erroring. The sandbox copies are driven by the same `agent.sandboxNamespaces` helper as the RBAC loop, so the grant and the quota cannot disagree about which namespaces exist. ⚠️ `concurrency` now falls back to `maxConcurrentJobs` and only then to 1: with the quota actually read, a bare default of 1 would have silently capped any agent that sets only `maxConcurrentJobs`, turning a throughput setting into a one-pod bound with no error in any log. Chart 0.23.4→0.23.5.
- test(helm): pin one `ResourceQuota` per enabled agent per declared domain, the surviving control-namespace copy, the `1` fallback value, suppression of every sandbox quota under `executor.enabled=false`, and `resourcequotas` present on both the sandbox-scoped and the control-namespace executor Roles.

## v0.130.0

- fix(delivery): bound how often a failed execution is re-dispatched, so a task that keeps failing stops being re-claimed instead of churning forever at the same phase. A `status: failed` result previously left `status: in_progress`, the phase and the `assignee` untouched, and the only stop was `trigger_count >= max_triggers` — which for a task that sets no `max_triggers` (and carries no `ref`) never applied at all, so nothing bounded the loop. The bound now uses the `retry_count`/`max_retries` pair the frontmatter already defined but nothing wrote: every failed result increments `retry_count`, and once it reaches `max_retries` (default 3) the record escalates out of the claim predicate by clearing `assignee` and recording `previous_assignee` (spec 027), while `status: in_progress` and the phase are preserved as the resume cursor — non-terminal and visible, but no longer selected, and re-assigning resumes it from the same phase. The pre-existing `trigger_count`/`max_triggers` cap is kept as a second stop, so no task that relied on it regresses. Deliberately not `trigger_count` as the counter: the executor writes that field after it spawns the Job while the pod publishes frontmatter derived from its start-of-run snapshot, so the increment is reset by the very loop it counts. `retry_count` is written by this package from the value the run itself read and nothing else touches it, so it survives the next Job's snapshot. It is a consecutive-failure streak — cleared to 0 on any forward-progress result (Done, in-place InProgress save) — so a transient failure still retries rather than accumulating toward the bound over a task's lifetime. Both failure paths (`applyResultFrontmatter` for Kafka, `applyStatusFrontmatter` for the file/fallback/passthrough/section generators) share one helper set in `delivery/retry-bound.go`, so they cannot undo each other. The Kafka path derives the streak from the content its Job started with, not from the generator's output: the fallback, passthrough and section generators all run `applyStatusFrontmatter` first and have already incremented the field, so reading the generated value would count one failed Job twice and halve the effective bound.
- test(delivery): three consecutive failures leave `retry_count: 3` with `assignee` cleared, `previous_assignee` recorded, `status: in_progress` and the phase unchanged; a failure below the bound keeps the assignee routable; a failure followed by a success clears the streak and advances the phase, both attempts under the new bound; and a failure published through a generator that already applies the bound still counts as one failure, not two.
- feat(helm): pass `VAULT_API_URL` and `VAULT_API_GATEWAY_SECRET` to the executor, so the typed claim client can be pointed at vault-api instead of git-rest. Both are declared on the shared executor and on every per-vault executor, mirroring the `GITREST_*` pair above them. ⚠️ **Neither is derived from `vaultName`, and that is the point:** `GITREST_URL` falls back to `http://vault-obsidian-<vaultName>:9090`, but the typed surface answers on `vault-api-<vaultName>` — so a derived default would quietly point the new variable at the **old backend** for any vault that omits it, which is a migration that reads as done while still writing git-rest keys. ⚠️ **Empty means unset, and the executor must then refuse to construct its typed claim client rather than fall back to `GITREST_URL`** — a fallback is invisible in both a diff and a log, which is exactly the failure goal SC7 exists to catch. `VAULT_API_GATEWAY_SECRET` is a Secret **name**, not a value, with the same contract as its git-rest sibling: the executor reads it via the K8s API, so this adds no RBAC provided the Secret lives in the executor's namespace. Verified by rendering: both variables appear with values supplied, and render as empty strings when unset — never as a derived default. Chart 0.23.3→0.23.4.

## v0.129.1

- feat(helm): add `sandbox.renderPolicies` (default `true`) so an install can keep its sandbox namespaces and per-agent storage while dropping the egress layer. The sandbox Namespaces, the default-deny NetworkPolicies and the egress proxy were all gated on `executor.enabled` alone, so no values-only change could separate them: dropping the policies meant dropping `sandbox:`, which also dropped the chart-rendered agent Secrets in the domain namespaces — those carry no `helm.sh/resource-policy: keep`, so the next apply deletes them and every Job fails `CreateContainerConfigError`. With `false` the chart renders zero NetworkPolicy objects (per-domain `<name>-egress` or legacy `agent-sandbox-egress`, `egress-proxy-egress`, `egress-proxy-ingress`) and zero egress-proxy objects (Deployment, Service, PodDisruptionBudget, allowlist ConfigMap), and suppresses `egressProxy.injectAgentEnv`, whose env would otherwise name the proxy Service the same render omits. Namespaces, the executor's sandbox RBAC and the `renderAgentStorage` Secret/PVC copies render unchanged into the same domain namespaces. Unset or `true` renders byte-identically to chart 0.23.2 against both nuke values files; any other value fails the render. No policy rule changes — the flag decides whether the policies exist, never what they allow. New `agent.sandboxRenderPolicies` helper lives in its own `_sandbox-policies.tpl`. Chart 0.23.2→0.23.3.
- test(helm): pin `renderPolicies=false` in domains and legacy mode (no NetworkPolicy, PDB, proxy Deployment/Service/ConfigMap or proxy env; Namespaces, sandbox Roles and storage copies present with unchanged counts), unset-vs-`true` byte identity in both modes, and the invalid-value failure.

- fix(helm): add the namespace-qualified short names of the sandbox catalog's Service peers to the injected `NO_PROXY` (`pushgateway.monitoring`, `sentry-proxy.<peerNamespace>`, `vault-obsidian-{personal,openclaw,trading}.<peerNamespace>`, `frontend-{gateway,strategy}.<peerNamespace>`, the router as `<routerInstance>.<namespace>`, and `<vaultApiApp>.<peerNamespace>` when set). `.svc.cluster.local` matches only the FQDN, so agents calling `pushgateway.monitoring:9090` were sent through the proxy and refused with `403 Filtered` (measured on nuke dev once the proxy became reachable). The hosts come from one `agent.sandboxPeerHost` helper beside the policy catalog, and the default domain union now reads the same `agent.sandboxServicePeers` list, so the policy and `NO_PROXY` cannot drift; no bare namespace suffix is ever emitted, since `.prod` would let public hosts bypass the proxy. Repeated broker hosts now render once. NetworkPolicy output is byte-identical. Chart 0.23.1→0.23.2.
- test(helm): assert the short names are present (following `sandbox.peerNamespace`), that no bare suffix besides `.svc.cluster.local` renders, that repeated brokers dedupe, and a drift guard that every `app:` peer the default egress policy admits has a `NO_PROXY` host.

## v0.130.0

- feat(helm): make the sandbox Kafka peer's nodeport list configurable via `sandbox.kafka.nodePorts` (default `[32159]`, which renders byte-identically to today). The nodeport branch hardcoded a single port, but a Kafka client bootstraps on that port and then follows the broker's advertised metadata to a different nodeport, so the policy admitted the bootstrap connection and rejected the one the client actually used — observed on nuke dev as `dial tcp 192.168.178.41:32706: connect: connection refused` after a successful bootstrap on 32159. Both nodeport sites render one `ports:` entry per value and share the `agent.sandboxKafkaNodePorts` helper, so the default cannot drift between the legacy inline policy and the domains peer. An empty or unset list falls back to `[32159]` — never an empty `ports:` list, which would open every port on the peer's CIDRs — and a non-positive element fails the render. The in-cluster branch (`sandbox.kafka.namespace` + `servicePort`) is unchanged and still takes precedence. Chart 0.23.0→0.23.1.

## v0.129.0

- feat(claude): re-invoke the CLI with exponential backoff when it gives up on a rate limit instead of failing the whole run. The CLI exhausts its own ten API retries in roughly five minutes and exits 1, which a consumer can only record as a crash; `claudeRunner.Run` now reads the CLI's own `api_retry` evidence — the last retry event at its cap with HTTP 429 or 529, or a `result` event whose text names a rate limit — and re-invokes up to three times at 15s, 30s and 1m, each with equal jitter so several pods rate-limited by the same router do not re-invoke in lockstep and re-create the burst. The retry is source-agnostic: it does not matter whether the router or the provider answered the 429. A retry is not started at all unless the context deadline still leaves the backoff **plus five minutes** — the CLI's own retry budget, i.e. the minimum a re-invoke into the same storm will take — so a rate-limit crash is never traded for a `deadline_exceeded` one. Every other failure is returned immediately and unchanged, including the final give-up, whose `claude CLI failed: <reason>` text a crash taxonomy buckets on. Token and turn counts are summed across every attempt, so a run that needed re-invokes reports what it actually cost. `ClaudeResult.RateLimitRetries` reports how many re-invokes a run needed and `ClaudeRunnerConfig.RateLimitBackoffBase` overrides the first backoff (clamped to 2m). A re-invoke replays the same prompt, so a side effect the abandoned attempt already performed is performed again; the alternative — resuming the captured session id — is left out because the flag combination is unverified against this CLI version, and the pre-retry behaviour already re-drove the whole run from scratch.
- feat(metrics): add `agent_job_rate_limit_retries_total`, fed by `JobUsage.RateLimitRetries`, so a deployment can tell a retry that fired from one that never did. Pre-initialized at zero and guarded against a negative delta like the token counters.
- test(claude): cover the give-up path (three re-invokes, then the unchanged error), a successful re-invoke, usage summed across attempts, a non-rate-limit failure that must not retry, a deadline too short to start one, and cancellation during the backoff.
- test(metrics): cover the retry counter's pre-initialization, its increment, a clean run leaving it at zero, and a negative count being skipped rather than panicking.

## v0.128.0

- feat(helm): add a `sandbox.domains` map that renders one Namespace and one `<domain>-egress` default-deny policy per declared sandbox namespace, built from a closed peer catalog; `dns` and `proxy` are unconditional and every domain reaches the single egress proxy across the namespace boundary (the proxy peer carries a namespace selector and a pod selector in the same `to:` entry — without it only the proxy's own domain keeps internet egress); `sandbox.proxyNamespace` names the proxy's namespace and is required when more than one domain is declared; omitting a domain's `peers` renders today's full union, so the first apply narrows nothing; `sandbox.renderAgentStorage` copies each agent's Secret/PVC into the sandbox its `jobNamespace` names when domains are declared; declaring `domains` and `sandbox.namespace` together fails the render. Chart 0.22.3→0.23.0.
- test(helm): render cases for the domains feature — namespaces and their `resource-policy: keep`, per-domain policies and their narrowed peer sets, the proxy rendered once and admitted from every domain, per-domain executor RBAC, storage copies following `jobNamespace`, the proxy env pointing at `proxyNamespace`, a domain name the spec never hardcodes, the full-union default, the single-domain proxy default, the domains-mode `executor.enabled: false` case, and seven fail-fast cases.
- docs(helm): document the `sandbox.domains` / `proxyNamespace` values reference and the multiple-domains section, correct the `jobNamespace`/`renderAgentStorage` comments, and update `docs/agent-network-security.md` with the multi-namespace target topology and the proxy peer's namespace selector.

## v0.127.0

- feat(helm): grant the executor `get`/`list` on `resourcequotas` so it can bound spawn admission by the pod quota of an agent's priority class. The executor admits a task for spawn when its running Job count is below `maxConcurrentJobs`; where the namespace quota allows fewer pods than that, the Job is created and its pod is refused, so the Job never runs while the dispatch claim taken for it is held and renewed — and the peer cluster is refused `lease not expired` on that task for the whole hold. Measured on nuke prod 2026-10-24: `github-pr-review-agent` runs `maxConcurrentJobs: 5` against `ResourceQuota github-pr-review-agent pods: 3`, and a ten-pull-request saturation run filled 4 of 11 reviewer slots while 6 pull requests sat unclaimed. The executor release that reads the quota ships safely before this grant: a refused read falls back to the declared cap, which is the old behaviour rather than an error. Chart 0.22.2→0.22.3.

## v0.126.0

- feat(helm): add the optional `sandbox.peerNamespace` value so the sandbox egress policy survives a control-plane move. The policy selected sentry-proxy, the three `vault-obsidian-*` services, `frontend-gateway`/`frontend-strategy` and the optional vault-API app in the **control** namespace, which is correct only while those services share it. Moving the control plane to a namespace of its own would re-render those peers against the new namespace, where nothing of theirs lives — and a NetworkPolicy peer that matches nothing denies, so every sandboxed Job would lose its vault, its Sentry proxy and the trading frontends with no error anywhere. The new key names their namespace; empty falls back to the control namespace, so no existing install renders differently. The router is deliberately excluded — it is a control-plane component and follows `namespace`. Chart 0.22.1→0.22.2.

## v0.125.0

- feat(helm): render `spec.jobNamespace` from a new optional `agents[].jobNamespace` value, quoted, so an install can spawn an agent's Jobs into its sandbox namespace instead of the executor's own. Nothing renders when the key is absent or empty, so no existing agent's Config changes; the namespace must already exist and hold the agent's PVC/Secret (point it at the chart's `sandbox.namespace` and set `sandbox.renderAgentStorage`, or place them yourself), it must be a DNS-1123 label, and a value equal to the executor namespace is rejected by the executor. Requires agent-task-executor >= v0.31.0 (older executors ignore the field). The bundled Config CRD now declares the field too: it sets `preserveUnknownFields: false`, so without that declaration the API server would prune `spec.jobNamespace` from a freshly installed Config and the value would silently do nothing until a later `helm upgrade`. Chart 0.22.0→0.22.1.

## v0.124.0

- feat(helm): make the sandbox shape configurable without changing any default render. New `sandbox` values: `namespace` (overrides the derived `<namespace>-agents-sandbox`), `kafka.namespace`/`kafka.podLabels`/`kafka.servicePort` (select an in-cluster Kafka Service instead of the hardcoded nuke `/32` nodeports on 32159, failing the render when the port is missing or not a positive integer rather than emitting a policy that matches nothing), `routerInstance` (router peer label, default `claude-code-router-<namespace>`), `vaultApiApp` (optional extra `app`-labelled peer on 9090), and `renderAgentStorage` (also render each chart-rendered agent Secret and PVC into the sandbox namespace — a copied PVC is a new, empty volume, not a view of the control-namespace claim). Chart 0.21.2→0.22.0.
- test(helm): refactor `hack/test-helm-render.sh` around `run_policy_case`/`doc_has` and add render cases for the explicit sandbox namespace, the in-cluster Kafka branch and its missing-port failure, the default Kafka addresses, the router override, the vault-API peer and the sandbox storage copies.
- docs(helm): add the `sandbox` values reference and correct the generic-cluster and agents sections; update `docs/agent-network-security.md` for the value-driven sandbox name and the two Kafka branches.

## v0.123.1

- fix(helm): add `DAC_OVERRIDE` to the egress-proxy container's capabilities. Chart 0.21.1 crash-looped on its first real deploy (nuke dev, 2026-10-23): the entrypoint's final step is `touch /var/log/tinyproxy/tinyproxy.log`, and the image ships `/var/log/tinyproxy` as uid 100 / mode `0755` — so a root process with `capabilities.drop: [ALL]` is "other" on that directory, gets `EACCES`, and `run.sh` exits 1 with `Could not tail ... Exiting`. The `SETUID`/`SETGID` fix in 0.21.0 addressed a different failure (tinyproxy exiting 77 after daemonizing) and does not cover this one. Chart 0.21.1→0.21.2.

## v0.123.0

- fix(helm): gate the egress-proxy env injection behind `egressProxy.injectAgentEnv`, default **false**. Injecting `HTTP_PROXY`/`HTTPS_PROXY` into every agent Config is only safe once the executor spawns Jobs into `<namespace>-agents-sandbox` (spec 002, `ConfigSpec.JobNamespace`); until then agents run in the control namespace, which `egress-proxy-ingress` does not admit, so the injection would point every agent's HTTP(S) traffic at a proxy that denies it and take all agent egress down. The proxy, its allowlist and both policies still render — they are inert. Flip the flag per environment once `spec.jobNamespace` resolves to the sandbox. Chart 0.21.0→0.21.1.

## v0.122.0

- fix(helm): make the egress proxy actually serve. The proxy container dropped **all** capabilities, but tinyproxy runs as root and drops to its own `tinyproxy` user at startup — `setgid`/`setgroups`/`setuid` then fail with EPERM and tinyproxy exits 77 *after* daemonizing, so the entrypoint saw exit 0 and the pod looked healthy while nothing listened on 8888. Adds `SETUID`/`SETGID` back. The deny self-test also read `%{http_code}`, which curl reports as `000` when a CONNECT is refused; the proxy's own code is `%{http_connect}`. And proxy env is no longer injected into `type: service` agents, which run as StatefulSets in the control namespace where `egress-proxy-ingress` does not admit them — they would have lost the direct egress they have today.

- fix(helm): harden the egress proxy after review. Split the self-test across a startup probe (both directions) and a readiness probe (deny direction only), and assert on the HTTP status rather than curl's exit code — `--fail` exits non-zero for a refused connection or a 502 just as for a 403 deny, so an exit-code test would keep a dead proxy Ready. The positive check uses `go.dev` rather than `api.github.com`, whose 60 req/hr unauthenticated limit would otherwise crash-loop both replicas during a rollout; the operator's post-deploy probe still uses `api.github.com/zen`. Drop `FilterURLs` so the default domain mode matches the bare CONNECT host the anchored `^host$` patterns require. Add an `egress-proxy-ingress` NetworkPolicy — without it the `ANY`-ACL proxy was reachable by any pod in the cluster — plus a PodDisruptionBudget, topology spread, resource requests/limits, and a ConfigMap checksum annotation so an allowlist edit rolls the pods instead of leaving a stale filter behind a passing probe. Pin both images by digest, split the allowlist into `egress-proxy-allowlist.yaml`, and derive `NO_PROXY` broker hosts from the singular executor **and** every `executors[]` entry, correctly for the documented `tls://` form and IPv6 literals (a plain split on ':' produced the host `tls`).

- feat(helm): add a domain-allowlisting egress proxy (tinyproxy, 2 replicas) in `<namespace>-agents-sandbox` with the allowlist + two-direction self-test carried in a ConfigMap `egress-proxy-allowlist` and wired as the readiness probe; extend `agent-sandbox-egress` to permit agent pods to the proxy on 8888 (the only internet path) and add an `egress-proxy-egress` policy (0.0.0.0/0 minus private ranges + kube-dns); inject `HTTP_PROXY`/`HTTPS_PROXY`/`http_proxy`/`https_proxy`/`NO_PROXY`/`no_proxy` into every agent Config's `spec.env`, derived per environment, with in-cluster traffic (Kafka, kube-dns, sentry-proxy) on the direct path. Chart 0.20.0→0.21.0.
- feat(helm): render a two-replica tinyproxy egress proxy (`egress-proxy`) with its allowlist + two-direction self-test ConfigMap in `<namespace>-agents-sandbox`. Chart 0.19.0→0.20.0.
- feat(helm): enforce the egress-proxy network layer — append an agent→proxy rule (`app: egress-proxy`, TCP 8888) to `agent-sandbox-egress` as its last peer, and add an `egress-proxy-egress` NetworkPolicy permitting the public internet (`0.0.0.0/0` minus `10.0.0.0/8`, `172.16.0.0/12`, `192.168.0.0/16`, `169.254.0.0/16`) plus kube-dns for the proxy pod, both gated on `executor.enabled`.

## v0.121.0

- feat(helm): render a per-environment `<namespace>-agents-sandbox` Namespace and a default-deny `agent-sandbox-egress` NetworkPolicy for agent Job pods, permitting only kube-dns (53 UDP+TCP), `sentry-proxy`, `claude-code-router-<env>`, `pushgateway`, the three `vault-obsidian-*` services, `frontend-gateway`, `frontend-strategy` and the three Kafka nodeports (TCP 32159); adds the `agent.sandboxNamespace` helper and gates both objects on `executor.enabled`
- feat(helm): add a sandbox-scoped `agent-task-executor-sandbox` Role and RoleBinding granting the executor ServiceAccount exactly `create/get/list/watch/delete` on jobs, `get/list/watch` on pods (the pod-state classifier and deadline sweeper need them), `get` on secrets and `get` on persistentvolumeclaims inside `<namespace>-agents-sandbox` — cross-namespace bound to the executor's `agent-task-executor` ServiceAccount in the control namespace, with no wildcard verbs and no cluster scope; chart 0.18.0→0.19.0
- feat(claude): pass `HTTP_PROXY`/`HTTPS_PROXY`/`NO_PROXY` (and their lowercase forms) through the Claude runner's child-env allowlist, so an agent pod's egress-proxy settings reach the Bash tool instead of being dropped (spec 048).
- fix(envparse): redact the proxy variables in the child-env log line — a proxy URL may embed credentials, and these keys now reach that log line where they were previously dropped before it. `NO_PROXY` is redacted too: it carries no secret, but the marker list is deliberately conservative.

## v0.120.1

- docs(spec): amend spec 047 and both of its prompts so they describe the policy nuke actually needs — permit the nine destinations the parent goal's egress matrix attributes to job pods: `sentry-proxy` (9090), `claude-code-router-<env>` (8788, the instance label is templated — dev and prod carry different names), `pushgateway` (9090), the three `vault-obsidian-*` (9090), `frontend-gateway` and `frontend-strategy` (9090) — each as a single-service peer with `namespaceSelector` and `podSelector` in the **same** `to:` entry, never a namespace+port rule — plus Kafka as three `/32` `ipBlock`s on TCP 32159 rather than a strimzi `namespaceSelector` on 9092, because Kafka on nuke is the shared cluster's external nodeport listener and not an in-cluster service. The three-destination policy this replaces would have broken 15 of the 17 job agents. Convert the two agent-Job-dependent post-deploy ACs to a hand-created `app: agent` probe pod, so the chart is verifiable before the executor's `ConfigJobNamespace` ships, and re-point every `kubectlquant` command to `kubectlnukedev` / `kubectlnukeprod`. Chart target `0.18.0 → 0.19.0`. `docs/agent-network-security.md` gains a stale-note: its reference policy is the quant-era strimzi/9092 shape, and spec 047 is authoritative where they disagree. The chart templates are unchanged here; they change when the prompts execute.

## v0.120.0

- feat(helm): remove the `clusterAssigner` CronJob from the chart — delete `helm/templates/cluster-assigner-{cronjob,kafkauser,sun-secret}.yaml`, the `clusterAssigner` values block and its README section, and the `EXCLUDE_ASSIGNEES` render case in `hack/test-helm-render.sh`; chart 0.17.0→0.18.0. Claims replace the push model ([[Agent Tasks Are Scheduled Across Clusters by Claim]] SC5): an executor takes work by claim instead of having `cluster:` stamped on the task before it starts, and `cluster:` survives only as a hand-set pin. **Consumers must drop their `clusterAssigner` values in the same change** — Helm ignores unknown values, so a values file that still sets the key renders unchanged but silently no longer deploys the CronJob; nuke does this in bborbe/nuke#626. `SUN_ROUTING` disappears with the template that was its only carrier. ⚠️ Not for release before claims run `CLAIM_MODE=on` on nuke dev, nuke prod and sun: the removal is behaviourally inert today (the assigner has always run with `DRY_RUN=true` and never published), but releasing early retires the bridge before the pull model is proven.

## v0.119.0

- feat: render `CLAIM_MODE` into both executor env blocks (shared and per-vault), defaulting to `off`. The executor has understood `CLAIM_MODE` (`off` | `shadow` | `on`) since v0.27.0, but nothing rendered it, so every deployment ran `off` and no lease claim could ever be taken. Values are validated against the closed set and a claim-taking mode without `CLUSTER` fails at render rather than crash-looping. Chart version bumped to 0.17.0.

## v0.118.2

- chore: update github.com/bborbe/collection to v1.21.4, github.com/bborbe/errors to v1.6.4, github.com/bborbe/http to v1.26.31, github.com/bborbe/kafka to v1.28.6, github.com/bborbe/validation to v1.5.6, github.com/bborbe/vault-cli to v0.178.3

## v0.118.1

- fix(helm): render `helm.sh/resource-policy: keep` on agent PVCs and bump the chart to 0.16.0, so a stale apply whose render drops a claim (2026-10-21: `a2a/update-go-cache` on sun) cannot delete it and deadlock the Jobs that mount it. The claim is also kept on `helm uninstall` and when its agent leaves values — remove it with `kubectl delete pvc`. Helm reads the policy from the live object, so it protects only after this chart has been applied once.

## v0.118.0

- feat(helm): the Config CRD in `helm/crds/config-crd.yaml` now declares `spec.rerunOnLostClaim` as `{type: boolean}` with no schema default, matching the executor binary's `configSpecProperties()` — unset means true, so existing Configs are unaffected; keeps a fresh install's CRD identical to the one the executor installs. Shipped in the published chart 0.15.0 with no version bump of its own, since `clusterAssigner.excludeAssignees` had already taken the chart to 0.15.0.

## v0.117.0

- feat(helm): `clusterAssigner.excludeAssignees` (list, default `[]`) renders `EXCLUDE_ASSIGNEES` on the cluster-assigner CronJob, comma-joined; tasks of a listed assignee are never newly tagged sun; an empty or absent list renders nothing; `clusterAssigner.image.tag` default raised v0.1.0→v0.2.0 so the value works without an override; `hack/test-helm-render.sh` covers the absent, empty, one-element and two-element renders and pins the v0.2.0 default tag; chart 0.14.1→0.15.0

## v0.116.0

- feat(helm): render `rerunOnLostClaim` on the agent Config whenever `agents[].rerunOnLostClaim` is set, `false` included (presence test via `hasKey`, not truthiness), as a bare bool; nothing renders when unset, so no existing agent's Config changes; new `hack/test-helm-render.sh`, run by `make test`, asserts the false/true/unset renders; chart 0.14.0→0.14.1. Takes effect only with a Config CRD that declares `spec.rerunOnLostClaim` (older CRDs prune the field) and an agent-task-executor that reads it; older executors ignore the field.

## v0.115.0

- feat(helm): optional `executor.taskVault` / `executors[].taskVault` renders a `TASK_VAULT` env on the executor (the vault whose task events it owns, matched against the controller-stamped `Task.Vault`, executor >= v0.24.0); omitted when unset, so existing installs render unchanged; chart 0.13.0→0.14.0

- chore: update Go to 1.27.3 and github.com/a2aproject/a2a-go/v2 to v2.7.0, github.com/bborbe/collection to v1.21.3, github.com/bborbe/cqrs to v0.6.13, github.com/bborbe/errors to v1.6.3, github.com/bborbe/http to v1.26.30, github.com/bborbe/kafka to v1.28.5, github.com/bborbe/log to v1.7.5, github.com/bborbe/metrics to v0.6.8, github.com/bborbe/time to v1.27.18, github.com/bborbe/validation to v1.5.5, github.com/bborbe/vault-cli to v0.177.0, github.com/onsi/ginkgo/v2 to v2.33.1, github.com/onsi/gomega to v1.44.0, github.com/prometheus/client_golang to v1.25.0

## v0.114.0

- feat(helm): `clusterAssigner` can render its own sun Secret `cluster-assigner-sun` (keys `sun-token` / `sun-ca-data`) from new values `clusterAssigner.sun.token` / `sun.caData`, supplied at apply time via `--set-json` from TeamVault; rendered only when `sunRouting` is on and `sun.secretName` is empty, and `SUN_TOKEN` / `SUN_CA_DATA` then reference it; installs setting `sun.secretName` render unchanged; sun routing with neither fails the render naming the missing value; chart 0.12.0→0.13.0.

## v0.113.0

- feat: `Task.Vault` carries the vault slug on task events, so a consumer sharing one topic across vaults can filter its own tasks without reading git

## v0.112.0

- feat(helm): add optional `clusterAssigner` CronJob (`bborbe/agent-cluster-assigner` v0.1.0, every 5 min, `concurrencyPolicy: Forbid`) that routes every unstarted agent task in the OpenClaw vault by setting `cluster:` frontmatter via the controller's UpdateFrontmatterCommand on Kafka; reuses the controller's `gateway-secret` Secret, renders `SUN_TOKEN`/`SUN_CA_DATA` only when `sunRouting` is on (`sun.secretName` then required), optional Strimzi `KafkaUser` + mTLS mounts via `clusterAssigner.kafkaUser.enabled`; off by default (nothing renders), only nuke prod enables it; chart 0.11.0→0.12.0.

## v0.111.0

- feat(helm): render optional `RECONCILE_PASS_TIMEOUT` / `RECONCILE_INTERVAL` env on the singular executor and on each `executors[]` entry — `executor.reconcilePassTimeout` / `executor.reconcileInterval` and the per-entry keys (per-entry wins, else inherits `executor.*`); nothing renders when unset, so the executor keeps its 45s/60s defaults; chart 0.10.0→0.11.0. For clusters where a full reconcile pass outlasts 45s (sun over the openclaw git-rest ingress). Requires the agent-task-executor release carrying the two envs; older binaries ignore them.

## v0.110.0

- feat(helm): render optional `RUN_UNTAGGED` env on the singular executor and on each `executors[]` entry — `executor.runUntagged` / `executors[].runUntagged` (per-entry wins, else inherits `executor.runUntagged`); rendered whenever the key is set so `false` renders, nothing when unset; `false` makes the executor skip every task without a `cluster:` field, for clusters whose controller publishes no untagged tasks (sun; nuke dev/prod leave it unset); chart 0.9.0→0.10.0. Requires agent-task-executor >= v0.22.0; older binaries ignore the env.

## v0.109.0

- feat(helm): render optional `STAGE_FILTER` env on the singular executor and on each `executors[]` entry — `executor.stageFilter` / `executors[].stageFilter` (per-entry wins, else inherits `executor.stageFilter`); rendered whenever the key is set so `false` renders, nothing when unset; `false` makes the executor ignore the task `stage:` field, for clusters whose controller already scopes tasks by cluster (sun; nuke dev/prod leave it unset); chart 0.8.0→0.9.0. Requires agent-task-executor >= v0.21.0; older binaries ignore the env.

## v0.108.0

- feat(helm): render optional cluster-routing env — `cluster` → `CLUSTER` on the singular executor, every `executors[]` entry and every controller; `publishUntagged` → `PUBLISH_UNTAGGED` on every controller (rendered whenever the key is set, so `false` renders); `executor.consumerGroup` / `executors[].consumerGroup` → `CONSUMER_GROUP` on that executor; chart 0.7.0→0.8.0. All three are absent by default, so an install that sets none of them renders the same manifests as before (only the `helm.sh/chart` label changes). Consumed by agent-task-controller >= v0.14.0 and agent-task-executor >= v0.19.0; older binaries ignore the env.

## v0.107.0
- the `a2aWorkerController` Deployment now emits `INGRESS_DOMAIN` (from `ingressHost`) and `TLS_SECRET_NAME` (from `tlsSecretName`, empty allowed); the binary refuses to start on the k8s backend without both, so an enabled controller crashlooped with `backend "k8s" requires NAMESPACE, INGRESS_DOMAIN and TLS_SECRET_NAME`

## v0.106.0

- feat: TaskFrontmatter.Cluster() accessor for optional cluster routing

## v0.105.2

- fix(launch-agent): the `--config-only` reference now says how to resolve `<AGENT_CLAUDE_TAG>` instead of only "pin a released tag". It had no rule for *which* tag, so the value was copied from the one existing precedent, `easy-agent-goreleaser` — pinned at `v0.2.4`, twenty minor versions behind the newest release — and every new config-only agent inherited that stale pin. The reference now resolves the newest released `bborbe/agent-claude` tag, requires a Job-mode compatibility check against `claude-headless` / `claude-interactive` in the same values file, and warns that a sibling's tag is not part of the template.

## v0.105.1

- fix(launch-agent): the `--config-only` reference now states that adding an agent to `bborbe/nuke` is **two** edits — the `values-dev.yaml` entry **and** its `SECRET_ENV` rows in `agent/Makefile` (plus a `STAGE_ABSENT_prod` entry when the agent is dev-only). The doc previously implied `make apply` filled `secretEnv` by itself; it fills it only for agents the table names, so a new agent's Secret rendered with 0-byte `ANTHROPIC_AUTH_TOKEN` / `SENTRY_DSN` and its first Job failed in 6 s with `claude CLI failed … exit status 1` while `cwd` was correctly `/agent`. The deploy checklist gains the Makefile review step and a `describe secret` verification, because the failure is silent until a Job runs.

## v0.105.0

- feat: `/launch-agent` gains a `--config-only` mode for agents that need no Go code of their own. It runs a five-question interview instead of the 45-Q one and emits three artifacts — a Config values entry for the stock `agent-claude` image (`taskTypes: [llm]`, `configMapName`/`configMapMountPath`/`configMapItems` projecting `CLAUDE.md` to `.claude/CLAUDE.md`, `AGENT_DIR`), the ConfigMap object itself wired into `bborbe/nuke`'s `make apply` via `SERVICE_MANIFESTS_dev`, and a KB agent page — with no repo, image or CI. `agent-shape-picker` gains a `recommended_mode` field so the lightweight case is recommended as a mode on the `claude` shape, never as a fifth shape (its own contract forbids inventing one).

## v0.104.1

- fix: parse the claude CLI's stream-json failure tail into a one-line reason. `claudeRunner.Run` previously joined the bounded raw tail (`{"type":"assistant",…}` events, ` | `-separated) straight into `claude CLI failed: %s`, so a task's `## Failure` entry was a JSON dump whose actual cause — a rejected `tool_result`, an `api_retry` storm, a `result` marked `is_error` — was unreadable. The new exported `claude.FailureReason` recognizes those four shapes in precedence order and, when no line is a stream-json event at all, falls back to the raw tail so an unrecognized diagnostic still reaches the operator; the placeholder is returned only when every line IS an event and none names a cause (the `thinking_tokens` progress flood, which is the case that produced the raw-JSON complaint)

## v0.104.0

- Add `a2aWorkerController` to the chart: Deployment, Service, Secret, RBAC and an optional Ingress for `github.com/bborbe/a2a-worker-controller`. Disabled by default, so existing installs render unchanged.

## v0.103.1

- fix: the A2A completion status update carries a message, so a registered push receiver has a messageId to record

## v0.103.0

- feat: add an optional A2A push-notification extension point to the `interactive` service. Both constructors — `interactive.NewService` and `interactive.NewServiceWithPermissions` — take a trailing `opts ...interactive.ServiceOption`, and `interactive.WithPushNotifications(store, sender)` wires the caller's own `push.ConfigStore` and `push.Sender` through the SDK's `a2asrv.WithPushNotifications`; supplying the option *is* the opt-in, and a half-supplied option (a nil store or a nil sender) panics at construction naming the missing component rather than silently degrading to a service whose card advertises no push. The Agent Card's `capabilities.pushNotifications` is derived from that one decision and never hardcoded, so the card and the handler's acceptance of a registration can never disagree, and an unconfigured service marshals `"pushNotifications": false`. The library constructs no store and no sender and overrides no sender field, so the caller's SSRF posture, client timeout, `FailOnError` and redirect cap pass through untouched, and the push-configuration methods are dispatched by the existing `/a2a` binding behind the existing bearer gate with no new route. `a2aExecutor.Execute` additionally yields one mid-turn `working`-state status update carrying non-empty text, after a fixed ten-second delay measured from the turn's start, at most once per turn and only while the turn is still running; the delay is a fixed constant, not a knob, and the event rides alongside the turn's work so it never lengthens the turn. `docs/interactive-service.md` records the option, the derived capability, the fail-loud rule and the mid-turn event.

## v0.102.0

- feat(helm): render `SENTRY_PROXY` into every agent Job's `Config.spec.env` from a new fleet-wide `sentry.proxy` value, with a per-agent `agents[].sentry.proxy` override; chart 0.6.8→0.6.9. `templates/agents.yaml` rendered no Sentry env at all, while `executor-deployment.yaml`, `controller-statefulset.yaml` and `recurring-task-creator-statefulset.yaml` each render `SENTRY_PROXY` from their own `sentry.proxy` — so the executor and controllers traversed `sentry-proxy` and the agent Jobs they dispatched did not. The tee therefore carried only the through-proxy subset: on dev the proxy saw 1 request in its 27 h lifetime against 27 Sentry events from the `nuke-dev` project, and every agent Job's event was absent from `develop-raw-sentry-alert-input` with nothing erroring downstream. The key renders **absent**, never empty, when no proxy resolves — an install that sets neither the root nor a per-agent value renders exactly as before (`helm template` with `sentry.proxy=""` leaves an agent with no `env:` block untouched and one with `env:` unchanged). The root key is the load-bearing one: setting only a per-agent value and setting only the root are different outcomes. An agent that already carries `SENTRY_PROXY` in its own `env:` map keeps its own value instead of getting a duplicate key — `spec.env` is `type: object` with `additionalProperties: {type: string}`, a map, not a Kubernetes-style `name`/`value` list, so a duplicate would be rejected rather than resolved. `helm/values.yaml` documents the new key and the override in the `agents:` example.

## v0.101.0

- feat: add `claude.PermissionSource` to the permission seam so a `PermissionDecider` can tell from the value it is handed whether the request it is deciding was raised by the A2A route or by the `/prompt` route, and can answer the two differently. The closed set is `claude.PromptPermissionSource` (`/prompt`) and `claude.A2APermissionSource` (`/a2a`); the value is set by the route that serves the turn — never read from the caller-controlled `X-Session-Id` — carried on the turn's context via `claude.WithPermissionSource` / `claude.PermissionSourceFromContext`, and stamped onto `claude.PermissionRequest.Source`, which is additive so a decider written before it compiles and behaves exactly as today. `Session.Prompt` and `DecidePermission` keep their signatures, the `/permission` JSON is unchanged, and the interactive service's frozen contract (`docs/interactive-service.md`) documents the new field and its closed set.

## v0.100.0

- feat: the `interactive` service's frozen contract now claims the A2A streaming method (`SendStreamingMessage`, SSE) over the same JSON-RPC binding and the same executor as the one-shot `SendMessage`, and the Agent Card now advertises `capabilities.streaming` as `true` while `capabilities.pushNotifications` stays `false`. Nothing else moved: the one-shot bridge, the bearer gate, the card's credential-free posture and the other disclaimed A2A methods (push notifications, task polling, task lookup, cancellation, push-configuration management, the extended card) are unchanged, and the streaming route is inherited from the SDK rather than newly built.

## v0.99.3

- feat(helm): render `configMapName`, `configMapMountPath` and `configMapItems` on the agent Config when `agents[].configMapName` is set; chart 0.6.7→0.6.8. Emitted only when present, so no existing agent's rendered Config changes. The chart renders the **reference** only — it does not create the ConfigMap, so the object must already exist in the namespace. This is what lets an agent be parameterised by mounted markdown (`prompt.md` plus its guardrails) instead of a bespoke image, and it is what brings the `easy-agent-goreleaser` check under chart management: that Config CR had to be hand-applied because the chart could not render the field, which is how it kept a `priorityClassName` pointing at an agent the 2026-09-30 mode-name migration had already retired — leaving every spawned Job rejected with `no PriorityClass with name claude-agent was found`.

- fix: repoint the launch-agent scaffold's CRD template at the live registry. `skills/launch-agent/references/config-crd-template.yaml` wrote `docker.quant.benjamin-borbe.de:443` into every newly created agent's `spec.image`; that registry is decommissioned (404), so each agent launched from the scaffold was generated pointing at a dead registry. The template now writes `docker.prod.nuke.benjamin-borbe.de:443`, the value the `agent-sentry-issue-analyzer` repo's own copy has carried since its repoint.

## v0.99.2

- fix: bump `osv-scanner` to v2.6.0 so the vulnerability gate stops panicking on Linux CI. v2.3.1 pins `golang.org/x/tools` v0.38.0, whose SSA builder aborts with `unexpected expr: *ast.KeyValueExpr` on the promoted-field composite-literal key Go 1.27 permits in the Linux stdlib's `internal/poll/splice_linux.go`; darwin never parses that file, so the gate passed locally and failed only in CI. The bump retires 8 of the 9 `[[IgnoredVulns]]` entries, because osv-scanner exits non-zero on an ignore that no longer matches a scanned advisory — only the `x/crypto/openpgp` entry stays, as that advisory has no fix and deprecates the package. `golang.org/x/net` is bumped to v0.60.0 for `GO-2026-6603`/`6611`/`6612`/`6617`, which the newer scanner surfaces.

## v0.99.1

- fix: enforce the `interactive` session cache's size limit on the allocation path as well as on the periodic sweep, so a burst of callers arriving faster than the 30-second `reapInterval` cannot overshoot it. ⚠️ **`v0.99.0` added the size limit but evaluated it only in the sweep**, which left the burst case — the one the limit exists for — unbounded: twelve distinct session ids arriving inside one window still reach the container's 1 GiB memory limit and are OOMKilled before the first sweep runs. `sessionCache.Get` now takes the request `context.Context` and calls `enforceLimit(ctx, 1)` on its **miss** path before inserting, reserving the slot the call is about to consume; the sweep passes `0`, because it inserts nothing. The cache is therefore bounded by the entries held plus the one being allocated, and both call sites (`interactive/prompt.go`, `interactive/a2a-handler.go`) already held a request context. ⚠️ **`Get` re-resolves the id under the map lock before inserting**, so two concurrent first-uses of one id build one session rather than orphaning one — a class `-race` cannot catch, because the loser is leaked rather than raced. ⚠️ This changes the signature of the unexported `sessionCache.Get`, which is reachable only through those two handlers.

## v0.99.0

- feat!: bound the `interactive` service's session cache by size, not only by idle time. Idle eviction bounds accumulation but not concurrency: a session that keeps serving turns is never idle, so many simultaneous callers still grew the container until it was OOMKilled. The cache now holds at most `maxSessions` entries and, when it is at the limit, closes and drops the least recently used one to make room; a session serving a turn is never dropped to make room — the limit yields rather than killing a turn in flight — and when every candidate is mid-turn the limit cannot be enforced, which is logged at `glog.Warningf` with the held count and the limit, because under sustained all-mid-turn load the cache is genuinely unbounded. The sweep reclaims idle entries first and enforces the limit only on what is left. The new exported `interactive.DefaultMaxSessions` (8) is the value a non-positive maximum is normalised to and logged as a warning rather than disabling the bound. It is derived from three measured inputs rather than from dividing the limit by the per-session cost: one held session costs roughly 88 MiB on the deployed service, the container's memory limit is 1 GiB, and the limit must leave honest headroom for the Go runtime and service baseline plus the overshoot the soft limit permits while every candidate is mid-turn — eight sessions hold about 704 MiB and leave roughly 31% of the limit free. Both constructors take a new final `maxSessions int` parameter after `sessionIdleTimeout` and pass it to the cache; it is a parameter rather than a package constant because the right value is a function of the container's memory limit, which lives in the deployment rather than in this library, so a caller with a smaller pod can state a smaller limit without waiting for a library release. Both kinds of eviction advance the existing `interactive_sessions_evicted_total` counter, which gains no label — the reason (`idle` or `capacity`) is named in the `glog.V(2)` log line instead — and `interactive_sessions_held` is now set by the sweep that runs both passes. This is a breaking change to both constructor signatures — `interactive.NewService` and `interactive.NewServiceWithPermissions` — on top of the one the previous release made.

## v0.98.0

- feat!: bound the `interactive` service's memory by evicting idle sessions from its conversation cache, instead of holding every session id it has ever served for the process lifetime. Each held entry is a live child process on a Claude-backed service, so memory grew linearly with the number of distinct ids: measured on the deployed service on 2026-10-07 at roughly 88 MiB per session, with the container's 1 GiB limit reached at about eleven sessions and the pod OOMKilled. `Run` now starts a reaper that sweeps every 30 seconds and closes and drops every entry that has gone the configured `sessionIdleTimeout` without serving a turn; the conversation is rebuilt on that id's next turn, so a caller returning after a long pause still gets a working session that has simply started over. An entry whose turn is in flight is skipped and left in the cache — a session serving a turn is active, not idle — and the close is never deferred to the end of the turn. A non-positive configured period is replaced with the new exported `interactive.DefaultSessionIdleTimeout` (15 minutes) and logged as a warning rather than disabling eviction, so a misconfiguration cannot silently restore the unbounded growth. The last-used stamp is written however a turn returns, including on error, so a session that keeps failing while being called is not mistaken for an idle one. Both constructors take a new final `sessionIdleTimeout time.Duration` parameter and pass it to the cache together with an injected clock and the registry; the cache registers `interactive_sessions_held` (gauge, the live entry count) and `interactive_sessions_evicted_total` (counter, advanced by the sweep itself), so the bound is observable from outside the process. This is a breaking change to both constructor signatures — `interactive.NewService` and `interactive.NewServiceWithPermissions` — and the parameter is mandatory rather than defaulted, because a caller that never states a period would keep the unbounded cache it exists to bound; consumer repositories adopt it when they bump the library, passing `interactive.DefaultSessionIdleTimeout` for the documented default.

## v0.97.1

- fix: raise the `interactive` service's HTTP write deadline to 10 minutes so a `POST /prompt`, `POST /a2a` or `/permission` request whose agent turn outlives the 30-second `github.com/bborbe/http` default can still write its answer, instead of losing it to a deadline that expired while the handler was still running.

## v0.97.0

- feat!: make the A2A Agent Card's `name` configurable by the caller of `interactive.NewService` / `interactive.NewServiceWithPermissions`, so a deployed agent (for example `claude-interactive`) advertises its own name at `GET /.well-known/agent-card.json` instead of the fixed `interactive`. Both constructors' `publicURL string` parameter becomes a single `interactive.CardConfig{Name, PublicURL}` value — the card's name and its public address now travel together, so the two strings can no longer be swapped in a long positional argument list, and the advertised address is unchanged in meaning (still the externally reachable address, never derived from `listen` or a request header). An empty `Name` keeps the library default `interactive`, so an omitted name never yields a nameless card. This is a breaking change to both constructor signatures; consumer repositories adopt it when they bump the library.

## v0.96.1

- fix: keep the phase an `Agent` advanced to in-process when a later step of the same Job saves in place. The Kafka (and file) result deliverer rebuilt every save from the Job-start frontmatter, so after a step published `Done` + `NextPhase: execution` and `Agent.Run` walked into `execution` in the same Job, the next phase-preserving save (`Done` without `NextPhase`, `in_progress`, `needs_input`, `failed`) wrote the Job-start phase back; the re-triggered Job then skipped every step of the old phase and the task parked forever. The deliverer now remembers the last non-terminal phase it advanced to and publishes it on every later phase-preserving save in the same Job; `done` is never remembered, and status, assignee and retry semantics are unchanged.

## v0.96.0

- feat: add an A2A surface to the `interactive` service — a public Agent Card at `GET /.well-known/agent-card.json` and the A2A JSON-RPC binding at `POST /a2a` — so a standards-compliant A2A client can discover the agent and drive it over the network instead of a hand-written route. The card is exempt from the bearer-token gate by decision, the same posture as a public `robots.txt`, because discovery is public by design and the card carries no credential; `/a2a` is gated by the same bearer token as every other non-exempt route, so an unauthenticated request is refused `401` before the handler runs and no second credential, API key or per-route token is introduced. The wire method the service implements is `SendMessage` (the A2A protocol 1.0 method name): an authenticated call runs one turn on the conversation named by the request's `contextId` through the same session cache and per-session lock `POST /prompt` uses, so an A2A turn reuses the session the native route built; an absent `contextId` resolves to the default conversation `identity`, exactly as an absent `X-Session-Id` does. The caller-controlled `contextId` is validated against the anchored `^[A-Za-z0-9_][A-Za-z0-9_-]{0,63}$` regex **before** any session is built, so a leading `-` or a `/` can never reach a backend CLI as a flag or a path. A successful turn returns a `completed` task whose artifact carries the agent's reply; a backend failure returns a `failed` task, logs the error and never returns the error text to the caller. The card's advertised endpoint (`supportedInterfaces[0].url`) is configuration, not a constant: `interactive.A2APublicURLFromEnv` reads `A2A_PUBLIC_URL` and fails closed with an error naming the variable when it is unset or empty, and the address is never derived from the listen address or the request `Host` header, so the container-local `0.0.0.0` can never be advertised. The surface is built on the new `github.com/a2aproject/a2a-go/v2` dependency (pinned `v2.6.0`) rather than a hand-rolled wire format, and both constructors take the public address as a new `publicURL` parameter after `auth` — a breaking change for the consumer repositories.

## v0.95.0

- feat(helm): render `zombieJobTimeoutSeconds` on the agent Config when `agents[].zombieJobTimeoutSeconds` is set; chart 0.6.6→0.6.7. Emitted only when present, so no existing agent's rendered Config changes. Consumed by `agent-task-executor` to set that agent's Job `activeDeadlineSeconds`; older executors ignore the field.

## v0.94.0

- feat: gate the `interactive` service's HTTP surface behind a bearer token, so every route is now either authenticated or explicitly exempt. `POST /prompt` and `GET`/`POST /permission` require an `Authorization: Bearer <token>` header and answer `401` without a valid one, while `GET /readiness` and `GET /metrics` stay open — the exemption is a recorded decision, because a kubelet readiness probe and a Prometheus scrape cannot present a token without the token being written into the pod spec's probe stanza and the scrape configuration. The gate wraps the whole router, so a refused request is answered before the body is read, before a session is built and before the session lock is taken: it emits neither `turn start` nor `turn end` and never calls `SessionFactory.Create`, and a route registered later is gated by default. Both constructors now take an explicit `interactive.Auth` decision as a parameter (before `permissions`), and the zero value fails closed — it refuses every gated request rather than serving everything, so a decision left unmade cannot silently open the surface. `interactive.AuthDisabled` is the deliberate, greppable opt-out for a consumer that is intentionally unexposed; `interactive.NewAuthToken` builds a decision from a known value and `interactive.AuthFromEnv` reads the token from `INTERACTIVE_AUTH_TOKEN` at startup and errors when it is unset, so a service that cannot authenticate fails to start. The token comparison uses `crypto/subtle.ConstantTimeCompare` with no new dependency, so a caller cannot recover the token's length or prefix from response timing, and the token is never logged. The two-parameter constructor change is breaking for the consumer repositories that call `interactive.NewService` / `interactive.NewServiceWithPermissions`.

## v0.93.1

- fix: pass `--permission-mode manual` to the Claude session process whenever a `PermissionDecider` is wired. The CLI's default permission mode is its `auto` mode, which approves a tool invocation without asking, so a wired decider was never consulted and the permission endpoint stayed empty however many turns ran — `GET /permission` could not list a request that was never raised, and no `canUseTool` round-trip was reachable at all. `manual` is the mode that asks, and the existing `--permission-prompt-tool stdio` carries the ask to the decider; the flag pair is added and removed together, so a session built without a decider is unchanged. Measured against CLI 2.1.287: a settings-free config directory reports `permissionMode: "auto"` in its `init` event, and adding `manual` makes a command outside the allow set stop and wait for a verdict instead of running.

## v0.93.0

- feat: add a permission endpoint to the `interactive` service, so a mid-turn tool-permission request raised by a session becomes visible outside the pod and a verdict posted from outside releases the paused turn. `GET /permission` lists the requests currently pending as a JSON array (`{id, tool_name, description, input_preview}`, exactly `[]` when none); `POST /permission` delivers a verdict (`{id, allow, message}`) to the request it names and answers `{}` on success, `404` for an id no request holds, and `400` for a malformed body or a missing id. A new `interactive.NewServiceWithPermissions` takes the registry as a fifth parameter; `interactive.NewService` keeps its four-parameter signature and delegates with none, so `agent-pi` compiles unchanged and simply does not serve the route (`404`). The registry is per-service state — no package variable, no singleton — and `interactive.NewPermissionRegistry` is passed to both the session factory and the service, so a request raised by a session appears on that service's endpoint and nowhere else; it holds its own lock only around its map operations, never across the wait, so a paused turn cannot stall another session, and an entry is removed exactly once, by the verdict or by the waiting turn's cancellation.

## v0.92.0

- feat: add a Claude session implementation (`claude.NewSession` / `claude.NewSessionFactory`) that holds **one long-lived `claude` process per session** and drives it over the CLI's stream-json protocol on stdio, so a second prompt on the same session id reaches the same process and the same conversation instead of being rebuilt from a transcript file. The process is spawned with an argument vector (`--print --input-format stream-json --output-format stream-json --verbose --strict-mcp-config`, plus `--permission-prompt-tool stdio` when a decider is configured, plus the conditional `--allowedTools` / `--model`); the session id is never interpolated into it, which is what makes continuity structural rather than a flag. Mid-turn tool-permission requests are routed out through the new `PermissionDecider` seam — the turn blocks on the held process's answer rather than auto-approving or deadlocking — and a decider error fails the turn instead of hanging. The process is terminated on `Close` (stdin closed first, then a bounded grace, then killed) and when an in-flight turn's context is cancelled; any turn that ends abnormally closes the session, so a dead process surfaces as a per-turn error rather than a silent fresh conversation. `ClaudeRunnerConfig` is reused unchanged and gains no field — the session takes the same config the one-shot runner already carries. `claude.ClaudeRunner` and `claudeRunner.Run` are untouched; the session is a sibling, not a replacement. The protocol itself — flag set, input turn shape, output event vocabulary, turn-boundary rule and the permission-request/response envelopes — is written down in `docs/claude-streaming-protocol.md`. `interactive`'s frozen-contract table is now single-sourced (`contractEntries` + `runContractTable`) so the same rows drive both the mock backend and the Claude one.

## v0.91.0


- feat: extract the interactive agent HTTP service into the library as a backend-independent `Session` / `SessionFactory` seam plus a new `interactive` package that serves `GET /readiness`, `GET /metrics` and `POST /prompt` over a per-session cache of long-lived conversations. The surface previously existed only as caller-side code in `agent-pi/main.go`, so a second interactive image would have been a hand-synced copy of the same router, cache, two-level locking, session-id validation, body cap and readiness dial. `NewService` takes the session factory, listen address, provider base URL and a Prometheus registry, so each binary keeps its own metrics identity; the `:9090` contract is reproduced byte for byte (routes, status codes, the 1 MiB truncating body cap, `X-Session-Id` with `^[A-Za-z0-9_][A-Za-z0-9_-]{0,63}$`, the absent-header default `identity`, present-but-empty `400`, and both readiness body strings) and is now written down in `docs/interactive-service.md`. Locking is two-level — the cache map lock is released before the per-entry lock is taken, so distinct ids run concurrently and one id serialises without ever rejecting a request — and every turn is bracketed by a `turn start id=<id>` / `turn end id=<id>` log pair at `V(2)`, with the prompt logged only as a byte count and truncated digest.

## v0.90.4

- fix: give the Pi runner a real session identity, so a long-running agent actually remembers its conversation. `PersistSession` only omitted `--no-session`, which governs whether pi **writes** the transcript — reading it back is a different flag. So an agent configured for continuity saved every conversation and remembered none of them: a two-prompt proof returned the first answer and then *"No token was previously requested to be remembered"*, which is precisely what a fresh session says. `PiRunnerConfig.SessionID` now passes pi's `--session-id`, creating the session on first use and continuing it thereafter. `--session-id` rather than `--continue` deliberately: it **creates the session when it is missing**, so a brand-new agent's first prompt behaves exactly like its thousandth, where `--continue` would be resuming nothing. Left empty for a task-routed agent, whose runs are unrelated tasks that must not be joined into one identity. Worth recording how this got through: the plan that scoped the work said *"runs `pi --print --mode json --no-session`, so session storage is never written. The delta is dropping `--no-session`."* The first clause is true and the second does not follow — **writing a session and continuing one are different flags** — and nothing exercised the difference until a second prompt was sent to the same pod.

## v0.90.3

- fix: read the answer out of the `message_end` event the current pi CLI emits, not only the `agent_end`/`message_update` pair older builds used. pi is installed **unpinned** in the `agent-pi` image and its event vocabulary has already changed once: a `v0.4.0` agent-pi pod produced `{"type":"message_end","message":{...,"role":"assistant",...}}` followed by `{"type":"agent_settled"}`, and `extractEventText`'s two-case switch matched neither — so a run that had answered correctly came back as `no result found in pi CLI output`. **The symptom points at the model and the defect is in the parser**, and since only a real prompt through the runner exercises the path at all, it survived: the fleet's working agents run older images, and the recently-built ones had never been prompted. The `message_end` case carries a **role guard**, because that event fires for every role — without it a user or system message would be returned as the answer, and a run that failed would look like a successful echo of its own prompt. Specs cover both vocabularies and the role guard, using the file's existing `pi`-shim pattern.

## v0.90.2

- fix: grant the executor's ServiceAccount `create`/`get`/`update` on `apps/statefulsets`, so the service-agent reconcile loop can actually create the StatefulSet it exists to create. `executor-rbac.yaml` granted `batch/jobs` and `""/pods` and nothing under `apps` — because until the `type: service` work the executor never created a StatefulSet — so the loop ran correctly against a live cluster (`event=service_reconcile done configs=17 services=1 failures=1`) and then failed on the one Config that mattered: `create statefulSet failed: statefulsets.apps is forbidden: User "system:serviceaccount:dev:agent-task-executor" cannot create resource "statefulsets" in API group "apps"`. No SC, DoD row or task line named RBAC, so nothing in the task could have caught it before the first live reconcile. `delete` is deliberately **not** granted. The loop's removal path deletes by name, and a StatefulSet's name here is just the Config's name, so it is only safe on an executor that checks the object's Config controller ownerRef first (v0.18.1+). The chart cannot see which executor version it is paired with, so granting `delete` would make safety depend on a comment — and the unsafe pairing is narrow but real, because v0.18.0 shipped the undeploy path *without* the guard and is what dev runs today. Withholding it removes the coupling entirely: `get` lets the guarded path find nothing and return quietly, and no executor version can delete by name through this Role. Grant `delete` only once the pairing is enforced rather than documented — `check-executor-compat` in `nuke/agent` runs before mirror+upgrade and is the platform's existing gate for exactly this class of coupling.

## v0.90.1

- fix: bump the chart version so the `spec.type` render added in v0.90.0 can actually reach the registry, and stop rendering an unused PVC for a `type: service` agent. Chart publishing is a manual `helm package` + `helm push` with no CI, and `helm/Chart.yaml` was left at `0.6.4` when the templates changed — so `oci://registry-1.docker.io/bborbe/agent:0.6.4` still predates the `type` render entirely (verified by pulling it: the only `type:` in its `templates/agents.yaml` is `type: Opaque` on a Secret, and its `crds/config-crd.yaml` declares no `type` property). A deploy pinned to `CHART_VERSION := 0.6.4` therefore renders a Config with **no `spec.type`**, the executor resolves it as a `job` agent, no StatefulSet is created, and nothing errors — the same silent-prune class as the `maxConcurrentJobs` v0.5.0 incident, arriving by a different route. Separately, `templates/agents.yaml` rendered `spec.volumeClaim` and a standalone `PersistentVolumeClaim` whenever `volumeMountPath` was set; a service agent's volume comes from the StatefulSet's own `volumeClaimTemplates` and the reconciler ignores `spec.volumeClaim`, so the chart was creating a second, unmounted claim that nothing could report as wrong. `volumeMountPath` still renders for a service agent, because the reconciler does honour it as the mount point.

## v0.90.0

- feat: render `spec.type` on the Config CR the chart emits and declare it in `helm/crds/config-crd.yaml` as a two-value enum (`job` | `service`) — the chart's `agents:` list had no way to express the discriminator, so an overlay entry could not produce a `type: service` Config at all. The chart's CRD copy is install-only (Helm's `crds/` is never touched by `helm upgrade`) and the authoritative copy is `configSpecProperties()` in `agent-task-executor`, which rewrites the cluster CRD on every executor start — the two must agree or the field is silently pruned within seconds of the next restart. The CEL rule requiring `taskType`/`taskTypes` is relaxed to match, because a service agent is addressed directly and never task-routed and therefore carries neither field; only an explicit `type: service` is exempt, so the clause is `has(self.type) && self.type == 'service'` rather than a `!has(self.type) ||` leading guard — that guard would exempt an untyped Config, which resolves to job and must still carry a taskType. `helm/values.yaml` documents the new key in the `agents:` example.

- feat: make the Pi runner's session flag opt-out via `PiRunnerConfig.PersistSession`, so a long-running identity agent can keep continuity across prompts without changing what a task-routed agent does — `buildCommand` passed `--no-session` unconditionally, and that flag is load-bearing for job agents: `pi-agent` mounts a shared `volumeClaim` at `/home/pi/.pi`, so persisting sessions there would let a later run of a task-routed agent resume an unrelated earlier task's conversation. Default stays false, so every existing Pi agent is byte-identical in behaviour; only an identity agent sets it. `--no-session` remains the first flag after `--print --mode json` for a job agent, and the two new specs pin both directions.

## v0.89.4

- fix: `Agent.unsupportedPhase` reports `needs_input` instead of `failed` when a task's phase is not one the agent registers — the two statuses carry opposite retry semantics (spec 010/021), and `failed` means transient infra, so the deliverer preserved the assignee and the controller kept re-driving a task the agent could never run. `needs_input` means task-wrong, so the deliverer clears the assignee and the task surfaces in the operator inbox. Nothing else bounded the retry for a task carrying neither `ref` nor `max_triggers` — the executor's trigger budget never engages for those — so a rejected phase re-drove forever: the build-fix lane rejected `planning` every ~60s for hours on 2026-09-24 (64 jobs) until its Config stopped dispatching that phase. The message string is unchanged, so log greps and dashboards keyed on `unsupported entry phase` keep working.

## v0.89.3

- fix: `claude.AgentStep` strips a leading markdown section heading (`# `/`## `, the boundary rule `IsMarkdownSectionHeading` now exports) plus any following blank line from the extracted payload before writing it as the output section body — marshalling emits `Heading` then `Body`, so a payload supplying its own heading was written twice, the next phase bounded the section at the second heading, and parsing failed with `json block missing in plan section`; `### ` and deeper sub-headings are kept, and the non-envelope raw-text fallback is unchanged

## v0.89.2

- chore: pin `k8s.io/kube-openapi` in the `require` block instead of a `replace`, and drop the `structured-merge-diff/v7` exclude — both directives are main-module-only, so consumers were resolving two `structured-merge-diff` majors at once and failing to build

## v0.89.1

- fix: `claude.AgentStep` now writes the agent's declared payload — the result envelope's `output` field, a heading plus fenced JSON — into the configured output section instead of the whole envelope, so the next phase can parse the section directly and the pipeline advances; a result that is not an envelope, or an envelope without `output`, still writes its raw runner text, and `AgentResult` gains the matching `output` field

## v0.89.0

- feat: agent results now publish `metrics_agent_turns` (the Claude session's turn total from the CLI's end-of-run summary) and `metrics_interaction_count` (the run's human-authored transcript entries — `0` when the transcript was read and held none, absent when the evidence is unavailable) into the task frontmatter; a count already recorded on the task is never lowered, and a provider without a Claude session publishes neither (spec 053)

## v0.88.1

- fix(helm): remove the hardcoded `24 Tasks/*.md` default from the `executor.taskGlob` chain (`helm/values.yaml` and both `TASK_GLOB` fallbacks in `helm/templates/executor-deployment.yaml`) — the glob is now consumer-supplied, so a vault folder rename can no longer silently stop dispatch for consumers that set it explicitly. Chart 0.6.3→0.6.4.

## v0.88.0

- feat(helm): add `configMapName` / `configMapMountPath` / `configMapItems` to the Config CRD schema shipped in the chart — mirrors the executor's runtime-reconciled schema so a fresh `helm install` bootstraps a CRD that already accepts the ConfigMap mount (and its key→path items mapping) before the executor reconciles. Chart 0.6.2→0.6.3.

## v0.87.6

- chore: update go module dependencies

## v0.87.5

- chore: update github.com/bborbe/kafka to v1.25.16, github.com/bborbe/metrics to v0.6.3, github.com/bborbe/vault-cli to v0.126.3

## v0.87.4

- chore: update github.com/bborbe/errors to v1.6.1, github.com/bborbe/kafka to v1.25.15, github.com/bborbe/metrics to v0.6.2, github.com/bborbe/time to v1.27.14, github.com/bborbe/validation to v1.5.0, github.com/bborbe/vault-cli to v0.126.1

## v0.87.3

- fix: `delivery` `kafkaResultDeliverer` now stamps `target_vault` into the published task frontmatter from the original task content when the generated content lacks it — stub results (failed / needs_input / unsupported-phase with empty or body-only output) no longer drop `target_vault`, so the controller's routing guard skips non-owning results instead of scanning-and-dropping and firing `AgentControllerResultNotFound` (spec 052)

## v0.87.2

- chore: update Go to 1.27.1

## v0.87.1

- chore: update github.com/bborbe/collection to v1.20.26, github.com/bborbe/cqrs to v0.6.10, github.com/bborbe/kafka to v1.25.11, github.com/bborbe/metrics to v0.6.1, github.com/bborbe/time to v1.27.12, github.com/bborbe/vault-cli to v0.121.1

## v0.87.0

- feat: helm chart 0.6.2 — wire the executor's git-rest vault reader (`GITREST_URL`, `GITREST_GATEWAY_SECRET`, `TASK_GLOB` env; executor >= v0.11.0) in both the singular and per-vault (`executors:`) templates, mirroring the controllers' `GIT_REST_URL`/`GATEWAY_SECRET` pattern, and grant the executor Role `secrets: get` so it can read the gateway secret by name at startup

## v0.86.0

- feat: `command/task` `UpdateFrontmatterCommand` and `IncrementFrontmatterCommand` gain an optional `TargetVault` routing field (`targetVault,omitempty`, slug-validated like create-command), and their senders' constructors take a `defaultVault string` parameter substituted at SendCommand time — empty by default so existing messages stay byte-identical; lets cross-vault consumers skip commands that are not theirs
- chore: update golang.org/x/crypto to v0.56.0 (clears GO-2026-6355, GO-2026-6354 module-level vulns that failed vulncheck)

## v0.85.1

- chore: update github.com/bborbe/collection to v1.20.25, github.com/bborbe/cqrs to v0.6.9, github.com/bborbe/errors to v1.6.0, github.com/bborbe/kafka to v1.25.10, github.com/bborbe/metrics to v0.6.0, github.com/bborbe/time to v1.27.11, github.com/bborbe/validation to v1.4.23, github.com/bborbe/vault-cli to v0.118.4, github.com/onsi/gomega to v1.43.0, github.com/prometheus/client_model to v0.6.3

## v0.85.0

- feat(helm): the singular executor Deployment now emits `VAULT_NAME` from the new `executor.vaultName` value (empty default — the legacy v0.6.x executor line ignores it, so existing installs render unchanged; the v0.7+ line requires a non-empty value at startup, enforced at deploy time by nuke's `check-executor-compat`). Closes the chart gap that made every v0.7+ executor pin structurally undeployable. Chart 0.6.0→0.6.1

## v0.84.1

- fix(claude): `agentStep.ShouldRun` re-runs a step whose previous run failed — a `## Failure` section or a `needs_input`/`failed` output-section body now forces re-dispatch instead of being skipped as if completed; `agentStep.Run` no longer writes a success-looking output section for a `needs_input`/`failed` runner body (spec 051)

## v0.84.0

- feat(helm): add `executors` values list to `helm/values.yaml` — values-driven per-vault executor Deployments (`agent-task-executor-<name>`, single replica = one consumer group / offset domain / dedup state per vault); each entry's optional fields (`image`, `logLevel`, `sentry.proxy`, `existingSecret`, `podSecurityContext`, `securityContext`, `resources`, `branch`, `topicPrefix`, `kafkaBrokers`) fall back to the corresponding `executor.*` value, and `vaultName` (required) becomes the `VAULT_NAME` env. Empty by default so a generic install renders the single legacy executor unchanged. Schema only — template rendering ships in a follow-on change.
- feat(helm): add a values-driven `executors` list rendering one per-vault `agent-task-executor-<name>` Deployment per enabled entry — `VAULT_NAME` from `vaultName`, per-entry `TOPIC_PREFIX` selecting the `{prefix}-agent-task-v1-event`/`-request` topics; empty list keeps the single legacy executor unchanged; chart 0.5.2→0.6.0

## v0.83.1

- chore: update Go to 1.27.0 and github.com/bborbe/collection to v1.20.24, github.com/bborbe/cqrs to v0.6.8, github.com/bborbe/errors to v1.5.21, github.com/bborbe/kafka to v1.25.9, github.com/bborbe/log to v1.6.25, github.com/bborbe/metrics to v0.5.15, github.com/bborbe/time to v1.27.10, github.com/bborbe/validation to v1.4.22, github.com/bborbe/vault-cli to v0.116.2, github.com/onsi/ginkgo/v2 to v2.32.1, github.com/prometheus/client_golang to v1.24.1

## v0.83.0

- feat: `command/task` gains `CompleteCommand` + `CompleteCommandSender` ("complete-task") for closing an open vault task as completed on a build red→green transition (spec 076)

## v0.82.1

- chore: Bump errcheck to v1.20.0 and golangci-lint to v2.13.1 for Go 1.27 support

## v0.82.0

- feat: claude: `ClaudeResult` now carries `Partial`, the bounded streamed assistant text captured up to the moment a run terminates (killed, cancelled, or missing result event), surfaced alongside the error so partial output can be salvaged instead of lost

## v0.81.3

- fix(delivery): record `previous_assignee` on `needs_input` escalation too (spec 027). The retry-vs-escalate fix (v0.81.2) records the pre-clear owner only on cap-exhaustion; `needs_input` (task-wrong, permanent) cleared `assignee` without the stamp, so the operator inbox couldn't show which agent parked the task. Both deliverer paths now stamp `previous_assignee` on every assignee-clear.

## v0.81.2

- fix(delivery): resolve the retry-vs-escalate contradiction in the result deliverer. `failed` results now preserve `assignee` so the `trigger_count` / `max_triggers` retry path stays routable (the comment promised retry, but clearing `assignee` made the task unroutable and the retry silently never fired — the 2026-08-10 silent job-failure wedge in `agent-task-executor`). Only at cap exhaustion does a `failed` task escalate: `assignee` cleared to "" (operator-inbox signal), `previous_assignee` recorded (spec 027), phase left as the resume cursor. `needs_input` unchanged (immediate escalation). Applies to both the Kafka and file result-deliverer paths.
## v0.81.1

- chore: bump go directive from 1.26.5 to 1.26.6
- security: bump `golang.org/x/mod` from v0.37.0 to v0.40.0 (GO-2026-6179, GO-2026-6180), which was failing `make vulncheck`
- fix(helm): declare `maxConcurrentJobs` in the Config CRD schema; chart 0.5.1→0.5.2. v0.81.0 added the template rendering but not the CRD property, and the schema is structural with no `x-kubernetes-preserve-unknown-fields` — so the API server pruned the field before any executor could read it. Setting `agents[].maxConcurrentJobs` looked applied and did nothing. Surfaced 2026-08-15 in prod: 84 `github-update-go` tasks emitted against a `pods: "1"` ResourceQuota, all Jobs created anyway, each burning its 1800s `activeDeadlineSeconds` waiting for a slot, 16 Kafka commands expired, 50 tasks stranded on stale `current_job` locks, pipeline silent 17h, 1 of 84 repos updated.

## v0.81.0

- feat(helm): render `maxConcurrentJobs` on the agent Config CRD when `agents[].maxConcurrentJobs` is set; chart 0.5.0→0.5.1. Emitted only when present, so no existing agent's rendered Config changes. Consumed by `agent-task-executor` ≥ v0.4.8 ([#13](https://github.com/bborbe/agent-task-executor/pull/13)) to cap that agent's concurrent Jobs; older executors ignore the field.

  Needed because 20 `github-update-go` Jobs spawned within 40s on 2026-08-10 all exceeded their 1800s `activeDeadlineSeconds` through mutual contention. Measured uncontended, one such Job takes 669s (`cron`) to 903s (`kafka`), so the deadline is adequate and the concurrency is not.

## v0.80.2

- refactor: claude: add V0 boundary logging to `AgentStep.Run` for the claude runner subprocess call — logs invoke (prompt size), failure (duration + error), and success (result size + duration) mirroring `pi/pi-step.go` pattern
- refactor: claude: add V0 boundary logging to plugin installation — `execPluginCommander.Run` logs the command, its outcome and duration at the subprocess boundary, and `PluginInstaller.ensureOne` logs which spec and action it is performing (`plugin list`, `marketplace add`, `plugin install`, `marketplace update`, `plugin update`)

## v0.80.1

- Add `docs/agent-network-security.md` — network posture reference for agent Jobs: K3s enforces NetworkPolicy natively via embedded kube-router (no CNI change needed, verified on the hosts), the two-direction threat model, why a central egress proxy rather than a sidecar, and the traps that have already cost time.

## v0.80.0

- feat: claude: `ClaudeResult` now carries the CLI session's token counts (input, output, cache-creation, cache-read) and turn count, parsed from the terminal result event's usage summary; absent or partial usage parses as zeros without error
- feat: metrics: `JobMetrics` gains `RecordUsage(JobUsage)`, backed by two new pre-initialized counters `agent_job_tokens_total` (label `type`: input, output, cache_read, cache_creation) and `agent_job_turns_total`; negative values are skipped instead of panicking
- feat: metrics: exported `TokenType` newtype with `TokenTypeInput` / `TokenTypeOutput` / `TokenTypeCacheRead` / `TokenTypeCacheCreation` and the `AvailableTokenTypes` collection, so the token-label set is type-checked and pre-initialization iterates the closed set

## v0.79.0

- deliverer: `AgentStatusDone` with empty `NextPhase` is now an in-place save (`status: in_progress`, phase preserved) instead of terminating the task (`phase: done`, `status: completed`) — enforces the documented `Result.NextPhase` contract ("Empty means stay in current phase"). Fixes multi-step agents whose Done+ContinueToNext preflight steps marked live tasks completed mid-run (observed: github-update-go-agent planning preflight republish, ~13 min false-completed window). Applies to both the Kafka deliverer and the content generators (`applyStatusFrontmatter`), which previously clobbered phase to `done` unconditionally.
- **Semantic change (minor bump):** steps that relied on the empty→`done` fallback to complete tasks must now return an explicit `NextPhase: "done"`. In-repo call sites updated: all four `healthcheck` steps (claude, gemini, nop, pi) now emit `NextPhase: "done"`. Config-driven steps (`claude.NewAgentStep`, `pi.NewStep`, `agentlib.NewParseStep`) and single-shot LLM results (`claude.TaskRunner` JSON without `next_phase`) inherit the new semantics — terminal steps must configure/emit `next_phase: "done"` explicitly.
- `AgentResultInfo` gains `ContinueToNext` (forwarded from `Result.ContinueToNext` by `StepRunner`), so deliverers can distinguish mid-run preflight saves.

## v0.78.0

- launch-agent: default new agents to stateless LLM token auth (Agent Design Guide §7.2c) instead of the OAuth-PVC shape; interview Part 2 runtime tier + Part 7 security now cover GitHub App naming (§7.2a) and per-stage App pairs; config-crd-template demotes the PVC to an opt-in exception

## v0.77.2

- Bump `golang.org/x/text` to v0.39.0 (CVE-2026-56852)

## v0.77.1
- suppress no-fix advisory GO-2026-5932 (golang.org/x/crypto/openpgp unmaintained) in govulncheck + osv-scanner so precommit is green
- launch-agent: flexible repo naming — suggest-with-override (`<slug>-agent` / `github-<slug>-agent` for GitHub-triggered, freely overridable) instead of forcing `bborbe/agent-<name>`; aligns with the post-split fleet convention (github-pr-review-agent, github-releaser-agent)

## v0.77.0

- helm: when `executor.kafkaUser.enabled`, pass the executor's own client-cert + CA secret names to the executor as `JOB_KAFKA_CLIENT_CERT_SECRET` / `JOB_KAFKA_CA_CERT_SECRET` env, so it mounts mTLS Kafka certs into the per-task agent Jobs it spawns (agent-task-executor ≥ v0.4.0). Fixes spawned agent Jobs (pr-reviewer, github-releaser) crashing on `open /client-cert/file: no such file` against mTLS Kafka. Default off (`kafkaUser` disabled) → no env, spawned Jobs unchanged. Chart 0.4.1 → 0.5.0.
- chore: bump Go 1.26.4 → 1.26.5 to clear stdlib advisory GO-2026-5856 (blocks precommit/CI).

## v0.76.1

- helm: harden mTLS cert volume `defaultMode` `420` (0644) → `288` (0440) — drops world-read on the mounted client key while keeping group-read so a non-root pod (`runAsUser`+`fsGroup`) can still read it (`0400` would deny it). Chart 0.4.0 → 0.4.1. Matches the `bborbe/maintainer` chart fix.

## v0.76.0

- helm: optional mTLS Kafka support (default off) for executor, controllers, and recurring-task-creator. When `<component>.kafkaUser.enabled: true` the chart emits a Strimzi `KafkaUser` CR (`type: tls`) in `strimziNamespace` AND mounts the client cert/key + cluster CA at the fixed `/client-cert/file`, `/client-key/file`, `/server-cert/file` paths that `github.com/bborbe/kafka` reads for `tls://` brokers. New per-component values `kafkaUser.{userName,clientSecret,caCertSecret}` (secrets referenced by name only — Strimzi issues them, an external syncer places them in the app namespace). Default renders byte-identical to before → plaintext clusters (quant) unaffected. Adds executor + controller `KafkaUser` templates and the cert mount recurring-task-creator previously lacked. Chart 0.3.1 → 0.4.0. Unblocks the Octopus per-stage-Strimzi (mTLS) deploy.

## v0.75.1

- helm(controller): default `controllers[].logLevel` to `"2"` so a controller entry that omits it renders `-v=2` instead of the empty `-v=` that glog rejects (which crashlooped the pod printing usage). Matches the executor's existing default. Chart 0.3.0 → 0.3.1.
- chore(deps): bump bborbe/* libs (collection, cqrs, errors, kafka, log, metrics, time, validation, vault-cli, http, k8s, kv, math, parse, run, sentry, strimzi)
- chore(deps): bump go-openapi/swag, klauspost/compress, prometheus/procfs, k8s.io/kube-openapi, k8s.io/utils

## v0.75.0
- BREAKING(helm): replace the single `controller:` values block with a `controllers:` list so multiple per-vault controllers (e.g. openclaw + personal) install from one release; each entry renders `agent-task-controller-<name>` StatefulSet + Service + Secret. Chart 0.2.0 → 0.3.0.
  - **Migration (0.2.0 → 0.3.0):** `controllers:` defaults to `[]` (empty), so an existing install that set `controller.enabled: true` renders ZERO controllers until migrated. Move the old block into a one-item list and add a `name`:
    ```yaml
    # before (0.2.0)          # after (0.3.0)
    controller:               controllers:
      enabled: true             - name: main        # NEW: names the objects
      vaultName: myvault          enabled: true
      kafkaBrokers: ...           vaultName: myvault
      ...                         kafkaBrokers: ...
                                  ...
    ```
  - **Object rename:** the StatefulSet/Service/Secret/ServiceAccount are now `agent-task-controller-<name>` (were `agent-task-controller`). External RBAC, NetworkPolicies, or tooling that referenced the old fixed name must be updated to the new per-name form. On the quant crossover use `--take-ownership`; the old kubectl-managed objects already carry per-vault names so no rename is needed there.
- helm(agents): make per-agent `volumeMountPath`/`volumeClaim`/PVC and `resources` optional (a stateless agent that declares no `volumeMountPath` gets no PVC), and add an optional `secretName` override (for agents whose existing Secret name differs from the agent name). Lets a cluster reference existing (e.g. teamvault-managed) Secrets by leaving `secretEnv` empty.
- helm(recurring-task-creator): add `recurringTaskCreator.affinity` and `recurringTaskCreator.pullSecrets` overrides (fall back to the globals) — recurring often pins a different node pool / pull secret than the executor + controllers.

## v0.74.1
- Add `helm/README.md`: third-party install guide — prerequisites, `helm install` from the OCI registry, full values reference, a "generic cluster" divergence section (no keel/mirror/TeamVault/Strimzi), and the two-chart (core + maintainer) story.

## v0.74.0
- Extend the Helm chart beyond the executor: add the agent-task-controller StatefulSet (+ Service + Secret), the values-driven leaf agents (`agents` list → Config CR + Secret + PVC + PriorityClass + ResourceQuota per agent), and the optional recurring-task-creator StatefulSet (+ RBAC + Service + Secret + double-gated Strimzi KafkaUser).
- Ship the `configs.agent.benjamin-borbe.de` CRD via `crds/` so leaf Config CRs apply on first install (the executor keeps the schema current at runtime).
- Add `agent.controller.image`, `agent.recurringTaskCreator.image`, and `agent.controller.gitRestUrl` helpers; expand `values.yaml` with `controller`, `agents`, and `recurringTaskCreator` blocks (public docker.io defaults, per-cluster overrides).
- Bump chart version 0.1.0 → 0.2.0.
- Reusability hardening (review): default `controller.storage.storageClassName` to `""` and omit the field when empty so the cluster's default StorageClass is used (explicit `""` would disable dynamic provisioning) — `local-path` is now a quant-overlay-only choice; document the `gitRestUrl` `vault-obsidian-<vault>:9090` naming assumption and the KafkaUser `strimziNamespace` placement/debugging caveats.

## v0.73.0

- feat: add `helm/` chart (`agent`) — first component is the
  agent-task-executor Deployment + SA + RBAC + Service + Secret, templated with
  values for image registry/tag, namespace, kafka brokers, empty-able topic
  prefix, keel annotations, node affinity, and private-registry pull secrets, so
  one chart installs on quant (mirror + keel) or a generic cluster (public
  docker.io). Consumed via a keel-pattern values dir in the quant config repo.
  First slice of the reusable two-chart architecture (see agent-task-executor
  publish-only convergence).

## v0.72.0

**Adopt cqrs v0.6.0 explicit `TopicPrefix` — quant/prod topic names unchanged.**

- feat: Bump `github.com/bborbe/cqrs` v0.5.2 → v0.6.0 — topic construction now takes an explicit `base.TopicPrefix` (empty = unprefixed) instead of `base.Branch`
- BREAKING: `delivery.NewKafkaResultDeliverer` param `branch base.Branch` → `topicPrefix base.TopicPrefix`; callers preserving legacy names pass `base.TopicPrefixFromBranch(branch)`
- test: Freeze golden `agent-task-v1` topic names — `develop-`/`master-` prefixes byte-identical across the bump; empty-prefix Octopus names (`agent-task-v1-*`) locked

## v0.71.0

**Repo becomes dual-purpose: SDK + Claude Code plugin.**

- feat: Publish `.claude-plugin/plugin.json` + `marketplace.json` — install via `claude plugin marketplace add bborbe/agent && claude plugin install agent`
- feat: Add `commands/launch-agent.md` — `/launch-agent <name>` slash command for interview-driven scaffolding of new agents
- feat: Add `agents/agent-shape-picker.md` — Sonnet subagent that classifies a use case into one of the 4 reference shapes (claude/code/gemini/pi) with reasoning
- feat: Add `skills/launch-agent/SKILL.md` — 8-phase workflow orchestrator (interview → shape pick → `gh repo create --template` → customize clone → render Config CRD → write vault artifacts → commit/push → deploy checklist)
- feat: Add `skills/launch-agent/references/` — 7 reference files: `shapes.md` (decision matrix), `interview.md` (~45-Q conversational script covering all 8 parts of the Agent Design Guide), 4 output templates (`config-crd-template.yaml`, `vault-page-template.md`, `goal-template.md`, `scenario-template.md`), and `next-directions-template.md` (v0/v1/v2/v3 deferred-not-cut structure mirroring Anthropic's launch-your-agent NEXT-DIRECTIONS pattern)
- test: Add `scenarios/001-launch-agent-happy-path.md` — end-to-end smoke test (manual walkthrough; verify steps are scriptable)
- docs: Update README for dual-purpose — Quick start (install + first scaffold) + Plugin layout table

Mirrors `anthropics/launch-your-agent` shape: one repo carries both the primitives (SDK here / `cma-primitives.md` there) and the plugin that scaffolds consumers of those primitives.

## v0.70.0

**BREAKING — repo restructure: SDK promoted from `lib/` to repo root; module identity changed.**

- Module: `github.com/bborbe/agent/lib` → `github.com/bborbe/agent` (flat — no `/lib/` in import path)
- Repo shape: was monorepo with `lib/` (SDK) + `agent/{claude,code,gemini,pi}/` (4 reference agents as Go sub-modules) + `task/{controller,executor}/` (2 services as Go sub-modules); now just the SDK at root
- All 6 extracted to standalone repos: `bborbe/agent-claude`, `bborbe/agent-code`, `bborbe/agent-gemini`, `bborbe/agent-pi`, `bborbe/agent-task-controller`, `bborbe/agent-task-executor`
- Per-service docs moved to their new repos: `controller-design.md`, `job-creator-design.md`, `task-service-design.md`, 4 result-writeback scenarios → `bborbe/agent-task-controller`; `agent-crd-specification.md` → `bborbe/agent-task-executor`; `creating-claude-agents.md` → `bborbe/agent-claude`
- Deleted monorepo-shared Makefiles + env files (served the extracted services): `Makefile`, `Makefile.{docker,env,folder,k8s,precommit,variables}`, `common.env`, `dev.env`, `prod.env`
- Deleted `scripts/buca-all.sh` (meta-runner for monorepo services; each new repo has own buca now)
- Kept dark-factory artifacts (`prompts/`, `specs/`) as monorepo archaeology — too many to split cleanly

### Migration

For consumers importing `github.com/bborbe/agent/lib/X`:

1. **go.mod** — bump to `github.com/bborbe/agent v0.70.0`
2. **imports** — rewrite `github.com/bborbe/agent/lib/X` → `github.com/bborbe/agent/X` across all `*.go` files:
   ```
   find . -name '*.go' -exec sed -i '' 's|github.com/bborbe/agent/lib|github.com/bborbe/agent|g' {} +
   ```
3. **vendor + tidy** — `rm go.sum && go mod tidy` (forces fresh resolution of the new module path)
4. **verify** — `go build ./... && go test ./...`

The old import path `github.com/bborbe/agent/lib v0.69.0` (and earlier) continues to resolve via historical tags for any consumer not yet migrated — no rush, but the SDK now ships only at the new path.

## v0.69.0

- feat: export ErrTaskAlreadyExists sentinel from lib/command/task so cross-repo callers can match filename-collision results via errors.Is
- fix(task/controller): create-task executor checks filename existence via git-rest ReadFile instead of local os.Stat/os.ReadFile, and returns the new lib/command/task.ErrTaskAlreadyExists sentinel on collision so replayed CreateCommands no longer overwrite already-materialized recurring task files (stripping claude_session_id/phase)

## v0.68.1

- fix(task/controller): percent-escape relPath segments in the git-rest client URL so vault paths containing `%`, spaces, `#`, etc. (e.g. `24 Tasks/Set up The 5%ers prop firm account.md`) no longer fail with `invalid URL escape` when constructing the GET/POST/DELETE request URL.

## v0.68.0

- refactor(task/controller): rename the vault-identity configuration (env, CLI flag, struct field, and the corresponding routing-validator function) to `VAULT_NAME` / `--vault-name` / `VaultName` for consistency with surrounding ops conventions (`NAMESPACE`, `BRANCH`, `KAFKA_BROKERS`). No behavior change. The skip-log structured key `my=` is renamed to `vault=`.

## v0.67.0

- feat(task/controller, lib/command/task): add `targetVault` field on CreateCommand (omitted from wire form when empty) and require `VAULT_NAME` env var on the task controller; commands whose effective target vault does not match the controller's VAULT_NAME are skipped silently with a V(2) log line, and the legacy empty-targetVault fallback routes to `openclaw`

## v0.66.0

- feat(task/executor): make K8s Job `ttlSecondsAfterFinished` configurable via `--job-ttl-seconds-after-finished` / `JOB_TTL_SECONDS_AFTER_FINISHED` (default 1800); replaces hardcoded constant in `spawner.NewJobSpawner`

## v0.65.0

- fix(lib/claude, lib/pi): redact secret values from subprocess env log lines via new `envparse.RedactForLog` and `envparse.IsSensitiveKey`; keys with markers (TOKEN, SECRET, PASSWORD, PASSWD, CREDENTIAL, API_KEY, PRIVATE_KEY, ACCESS_KEY) become `KEY=***` while non-sensitive vars pass through verbatim
- refactor(lib): rename TaskTypeClaude (value "claude") → TaskTypeLLM (value "llm") — the generic-LLM bucket no longer bakes a specific implementation name into vault frontmatter; both agent-claude and agent-pi declare the new slot in their Config CRD taskTypes
- refactor(agent/pi): rewrite README and cmd/run-task README to be pi-specific; drop stale `CLAUDE_CONFIG_DIR` env var (pi uses `$HOME/.pi`, not a Claude OAuth dir), drop `lib/claude` references in favour of `lib/pi`, fix admin endpoint URLs, point guardrails reference at `AGENTS.md`
- refactor(agent/pi/cmd/run-task): rename dummy task to "Dummy Pi Task" with `assignee: pi-agent`
- chore(k8s): switch both `agent-pi.yaml` and `agent-claude.yaml` taskTypes filter from `claude` to `llm`

## v0.64.0

- feat(task/executor): add ZombieReason enum with stable reason strings for all zombie failure modes (image_pull_backoff, pod_evicted, pod_crash_no_stdout, deadline_exceeded)
- feat(task/executor): add zombieSweeperIntervalSeconds and zombieJobTimeoutSeconds CRD fields with admission validation floors (10s and 30s respectively)
- feat(task/executor): propagate zombieJobTimeoutSeconds through AgentConfiguration and stamp Job.Spec.ActiveDeadlineSeconds on every spawned Job
- feat(task/executor): add Pods informer to JobWatcher for ImagePullBackOff, evicted, and crash-no-stdout failure detection
- feat(task/executor): narrow Job-condition path reason into ZombieReason enum (DeadlineExceeded/BackoffLimitExceeded → deadline_exceeded, other → pod_crash_no_stdout)
- feat(task/executor): add deadline sweeper goroutine that classifies zombie tasks and publishes failure events via result publisher; wired into service.Run lifecycle
- feat(task/controller): add `agent_controller_vault_scanner_skipped_files_total{reason}` counter and promote operator-actionable skip logs to `glog.Errorf`, restoring Prometheus observability for files silently skipped by the vault scanner; references the 2026-05-31 / 2026-06-01 incident and advances [[Make Parked Agent Tasks Visible to Operator]]

## v0.63.35

- refactor(task/controller): extract frontmatter and task-identifier helpers from vault_scanner.go into dedicated files in pkg/scanner/

## v0.63.34

- fix(task/controller): eliminate write-after-read race in result writer by switching to AtomicReadModifyWriteAndCommitPush, ensuring concurrent partial updates are not clobbered

## v0.63.33

- refactor(task/executor): replace concrete `run.Runnable` return type with `CronScheduler` interface in `CreateHealthcheckCron`

## v0.63.32

- fix(task/executor): add X-Agent-Auth header authentication to /agents endpoint protecting K8s resource names and Secret names from unauthenticated access

## v0.63.31

- test(task/executor): add checkActiveCurrentJob parse error test for malformed job_started_at
- test(task/executor): add spawnIfNeeded spawn notification failure test
- test(task/executor): add IsJobActive K8s list error test
- test(task/executor): add applyTaskIDLabel nil map test

## v0.63.30

- test(task/executor): add PublishIncrementTriggerCount coverage tests for happy path, error path, and empty task identifier edge case
- test(task/executor): add PublishRaw test covering base.ParseEvent error path when invalid JSON is passed

## v0.63.29

- fix(task/controller): reject titles containing path separators in resolveCreateTaskPath as defense-in-depth against traversal
- fix(task/controller): check context cancellation before first HTTP attempt in Post and Delete retry loops
- fix(task/controller): limit HTTP response body reads to 10 MiB in Get and List methods

## v0.63.28

- test(task/controller): add coverage tests for NewGitRestVaultScanner, exponentialBackoff, extractFrontmatter CRLF, and processFile YAML unmarshal failure path

## v0.63.27

- feat(task/controller): add Metrics interface to pkg/metrics/metrics.go enabling Counterfeiter mock injection for testability

## v0.63.26

- chore(task/controller): add tools.go declaring build tool dependencies
- chore(task/controller): add consolidated .PHONY declaration to Makefile

## v0.63.25

- test(lib/claude): add test coverage for NewAgentStep, NewNoopResultDeliverer, deliver error path, stepString with escaped chars, buildCommand with AllowedTools/Model/WorkingDirectory flags — overall coverage 76.6% → 85.1%

## v0.63.24

- refactor(agent/gemini): remove `CreateSyncProducer` and `CreateGeminiParser` factory functions — moved error-producing logic to call sites in `main.go` and `cmd/run-task/main.go`

## v0.63.23

- test(agent/gemini/pkg/steps): add Ginkgo v2 test suite covering ExecuteStep, VerifyStep, compute, and needsInput — 95.7% statement coverage

## v0.63.22

- test(agent/code/pkg/steps): add Ginkgo v2 test suite with 26 tests covering PlanStep, ExecuteStep, VerifyStep, and the compute helper — 95.2% statement coverage

## v0.63.21

- refactor(agent/code): simplify `CreateSyncProducer` factory to pure pass-through — accept agentName parameter, remove internal error wrapping, move error propagation to caller

## v0.63.20

- fix(agent/claude): use display:"password" for AnthropicAuthToken to fully mask credentials in process listings
- fix(agent/claude): add display:"length" to SentryProxy to mask embedded credentials in proxy URLs
- fix(agent/claude): add GoDoc comment to agentName constant
- fix(agent/claude): add package documentation to prompts package
- fix(agent/claude/cmd/run-task): use errors.Wrap with string concatenation instead of Wrapf with literal %s

## v0.63.19

- test(agent/claude): add tests for BuildInstructions, CreateKafkaResultDeliverer, CreateFileResultDeliverer, and CreateAgent with ≥80% coverage
- test(agent/claude): fix factory_suite_test.go GinkgoConfiguration with 60s timeout
- test(agent/claude): add //go:generate counterfeiter directive to main_test.go files

## v0.63.18

- refactor(agent/claude): simplify `CreateSyncProducer` factory to pure pass-through — removed internal error wrapping; error propagation now handled by caller in `main.go`

## v0.63.17

- fix(task/executor): handle JSON encode errors in `AgentsHandler.ServeHTTP` — return HTTP 500 when client disconnects mid-write instead of silently returning HTTP 200 with partial JSON

## v0.63.16

- feat(task/executor): add `ImagePullSecret` field to `AgentConfiguration` — allows the image pull secret name to be configured via the Config CR instead of being hardcoded to `docker`

## v0.63.15

- fix(task/controller): partial-update executor now enforces `phase: human_review` → `assignee: ""` doctrine via shared helper `result.ClearAssigneeIfHumanReview`. Closes the sixth `human_review` write site missed by spec 039 (predecessor); fixes the 2026-05-25 prod incident where pr-reviewer-agent emitted `UpdateFrontmatterCommand{Updates: {"phase": "human_review"}}` on PR #3 and the task landed with `assignee: pr-reviewer-agent` still set, bypassing the operator inbox filter.

## v0.63.14

- feat(task/controller): add `ClearAssigneeIfHumanReview` shared helper in `result_writer.go` (spec 042) — centralizes the spec-039 doctrine (`phase: human_review` → `assignee: ""`) in a single exported function; routes through `clearAssignee` which captures prior assignee into `previous_assignee` if non-empty
- feat(task/controller): wire `ClearAssigneeIfHumanReview` into `buildUpdateModifyFn` in partial-update executor (spec 042) — enforces the human_review assignee-clear doctrine inside the same atomic write that performs the frontmatter merge; no-op when the merge does not produce `phase: human_review`
- feat(task/controller): replace inline `phase == "human_review"` guard in `applyRetryCounter` with `ClearAssigneeIfHumanReview` call — observable behavior unchanged; both the result writer and the partial-update executor now share the same chokepoint
- test(task/controller): add four spec-042 Ginkgo tests covering: phase-flip to human_review clears assignee, non-phase updates preserve assignee, idempotent re-clear on already-parked tasks, combined frontmatter+body verdict path (live 2026-05-25 prod reproducer)

## v0.63.13

- fix(controller): `resultWriter.applyRetryCounter` now runs the `phase == "human_review"` assignee-clear guard BEFORE the `spawn_notification` early return, so the spec 039 guard fires on the pr-reviewer agent's first post-spawn handoff. Previously the inherited `spawn_notification: true` on the merged frontmatter short-circuited the function before the guard ran, leaving `assignee: <agent>` on a task at `phase: human_review` and hiding it from the operator inbox filter. Live prod incident 2026-05-25 (~8h after the spec 039 deploy); second instance of the same bug class (precedent: 2026-04-24 `applyTriggerCap` reorder, prompt 075).

## v0.63.12

- fix(task/executor): pass context.Background() to NewHealthcheckTriggerHandler instead of caller's ctx; prevents premature context cancellation when HTTP server is still listening

## v0.63.11

- docs(task/executor): add GoDoc comments to jobSpawner, k8sConnector, and resultPublisher exported structs

## v0.63.10

- fix(task/controller): add suiteConfig.Timeout to metrics/result/command Ginkgo suites; add missing suite setup (time.Local, format.TruncatedDiff, GinkgoConfiguration) to gitrestclient and main test suites; replace time.Now() with libtimetest.ParseDateTime in task_result_executor_test.go

## v0.63.9

- refactor(task/controller): change `vault_scanner_test.go` to `package scanner_test` (external test package); add `RunCycle` to `VaultScanner` interface; export `InjectTaskIdentifier` and `DeduplicateFrontmatter` for test access
- fix(task/controller): reorder `resultWriter.applyRetryCounter` to run `phase == "human_review"` guard BEFORE the `spawn_notification` early return; fixes live-observed regression where merged frontmatter with `spawn_notification: true` skipped the assignee-clear guard and left `assignee: pr-reviewer-agent` on a `human_review` task (spec 039 regression; 2026-05-25 prod incident; task bborbe-agent #3)

## v0.63.8

- fix(task/controller): add context cancellation checks to `scanFiles` and `collectDeleted` loops in vault scanner

## v0.63.7

- fix(task/controller): rename metric `agent_task_controller_frontmatter_commands_total` to `agent_controller_frontmatter_commands_total`
- fix(task/controller): rename metric `controller_gitrest_calls_total` to `agent_controller_git_rest_calls_total`

## v0.63.6

- refactor(task/controller): remove `Fake` prefix from all Counterfeiter `--fake-name` directives — mocks now named `SyncLoop`, `GitRestClient`, `GitClient`, `VaultScanner`, `TaskPublisher`, `ResultWriter`

## v0.63.5

- fix(task/controller): pass context to `injectTaskIdentifier` in vault scanner instead of using `context.Background()`

## v0.63.4

- fix(lib): replace `fmt.Errorf` with `errors.Wrapf` in `PrintResult` and add context parameter
- fix(lib/command/task): wrap bare `return err` in title validation closures with context
- fix(lib/claude): wrap bare `return err` in `EnsureInstalled` and `ensureOne` with context

## v0.63.3

- fix(lib): add non-blocking `ctx.Done()` select checks to long-running loops in `StepRunner.Run` and `EnsureInstalled` to enable graceful shutdown on context cancellation

## v0.63.2

- fix(agent/gemini): pass context.Context to `parser.New` instead of using `context.Background()` internally; context is now propagated to the Gemini client and error wrapping, enabling proper cancellation and deadline handling

## v0.63.1

- fix(agent/code): replace `context.Background()` with `signal.NotifyContext` in `main.go` and `cmd/run-task/main.go` entry points to enable graceful shutdown on SIGTERM/SIGINT signals

## v0.63.0

- feat(lib): `agentlib.Agent.Run` now loops over phases in one process — when a step publishes `Done + NextPhase` and that phase exists on the same Agent, the loop runs it in-process instead of returning. The pod only exits on terminal status, terminal NextPhase (`"done"`/`"human_review"`/empty/unknown-to-this-agent), or ctx cancel. Consequence: one pod boot per agent on the happy path; the executor's 300s respawn grace window now only fires on genuine crashes and cross-agent hops.

## v0.62.29

- fix(controller): stop writing `phase: human_review` on `trigger_count` cap-exhaustion path in `task_increment_frontmatter_executor`; phase now reflects the lifecycle stage and only `assignee` is cleared (completes spec-021 escalation doctrine; spec-021 `needs_input` row superseded)
- fix(lib/delivery): stop writing `phase: human_review` on `AgentStatusNeedsInput` and `AgentStatusFailed`/default branches in `result-deliverer` and `content-generator`; phase now reflects the lifecycle stage and only `assignee` is cleared (completes spec-021 escalation doctrine)

## v0.62.28

- docs: update `docs/task-flow-and-failure-semantics.md` to reflect spec-039 doctrine: `phase: human_review` is reserved for agent-emitted `Result.NextPhase` handoffs; controller-side failure paths leave phase unchanged and clear assignee instead

## v0.62.27

- fix(lib/delivery): `applyStatusFrontmatter` no longer writes `phase: human_review` on `AgentStatusNeedsInput` or `AgentStatusFailed`; clears `assignee` and preserves existing phase instead

## v0.62.26

- fix(task/controller): `IncrementFrontmatterExecutor` cap-escalation now clears `assignee` and preserves `phase` instead of setting `phase=human_review`

## v0.62.25

- chore(task/executor): bump spawned-Job `TTLSecondsAfterFinished` 600s → 1800s; completed pods + logs stay queryable for 30 min instead of 10, giving operators headroom for live debug

## v0.62.24

- test(task/controller): update test inputs and assertions from legacy status `"todo"` → `"next"` and phase `"in_progress"` → `"execution"` in scanner, command, publisher, sync, and result packages
- test(task/controller): add alias roundtrip tests proving `NormalizeTaskPhase("in_progress")` → `TaskPhaseExecution` and `NormalizeTaskStatus("todo")` → `TaskStatusNext` in scanner and command packages

## v0.62.23

- chore(deps): bump `github.com/bborbe/vault-cli` to v0.64.3 across lib, task/controller, task/executor, agent/claude, agent/gemini, agent/code — exposes `TaskStatusNext` and `TaskPhaseExecution` constants
- refactor(lib): `TaskFrontmatter.Phase()` and `Status()` now call `NormalizeTaskPhase` / `NormalizeTaskStatus` so legacy phase `"in_progress"` and status `"todo"` transparently resolve to new canonical values on read
- refactor(lib/delivery): `resolveNextPhase` now uses `NormalizeTaskPhase` so legacy `NextPhase="in_progress"` normalizes to `"execution"` instead of failing validation and falling back to `"done"`
- refactor(task/executor): `defaultTriggerPhases` and `knownPhases` updated to reference `domain.TaskPhaseExecution` instead of `domain.TaskPhaseInProgress`
- refactor(agent/claude): Phase flag default changed from `"in_progress"` to `"execution"`; usage string updated to `planning | execution | ai_review`

## v0.62.22

- test(agent/code,agent/gemini): add compile-only smoke test `cmd/run-task/main_test.go` to mirror the existing claude variant. Closes the gap where `agent/claude/cmd/run-task/` had a Ginkgo `TestSuite` but the code and gemini siblings had none.

## v0.62.21

- feat(agent/claude): route claude CLI to Anthropic-compatible alt-provider via dedicated `AnthropicBaseURL`/`AnthropicAuthToken`/`AnthropicModel` fields on the application struct (mapped to `ANTHROPIC_BASE_URL`/`ANTHROPIC_AUTH_TOKEN`/`ANTHROPIC_MODEL` env vars). The renamed `AnthropicModel` field drives both the `--model` CLI flag and the `ANTHROPIC_MODEL` env var on the claude subprocess — single source of truth replaces the prior `MODEL`/`ANTHROPIC_MODEL` two-knob configuration. Applied to both Kafka entry point (`agent/claude/main.go`) and local CLI entry point (`agent/claude/cmd/run-task/main.go`).
- feat(agent/claude): `k8s/agent-claude.yaml` adds `ANTHROPIC_BASE_URL=https://api.minimax.io/anthropic` + `ANTHROPIC_MODEL=MiniMax-M2.7-highspeed` to `spec.env`; `k8s/agent-claude-secret.yaml` adds `ANTHROPIC_AUTH_TOKEN` sourced from teamvault `MOPmQL`. Enables MiniMax routing for dev canary as part of `[[Switch Agent API Provider]]` work.
- fix(go.mod): vulnerability fix
- chore(go.mod): bump dependencies (multiple cycles)
- chore(prompts/specs): update generated artifacts

## v0.62.20

- fix(task/executor): add deferred-respawn reconciliation loop — when `checkActiveCurrentJob` suppresses respawn inside the grace window, the task is queued for re-evaluation after `defaultRespawnGracePeriod`; `RunDeferredRespawnLoop` polls every 30s and calls `spawnIfNeeded` once grace elapses; emits `event=respawn_after_grace_window` log and `respawn_after_grace_window` metric; eliminates the "stuck forever" failure mode from 2026-05-17 (task `cbe79223`, PR #128 not reviewed for >2h)
- fix(task/executor): terminal-phase Kafka events now remove any pending deferred-respawn entry for the same task, preventing a stale spawn after the task has transitioned to `human_review` or `done`

## v0.62.19

- fix(task/executor): add grace-period gate in `spawnIfNeeded` — when `current_job` is set and the K8s Job is inactive, respawn is suppressed for 300s from `job_started_at` to allow the agent's terminal-phase write to propagate; emits `event=respawn_grace_window` log + metric; closes the duplicate-spawn race from 2026-05-16T20:25Z prod incident
- fix(lib): add `JobStartedAt() (time.Time, error)` accessor to `TaskFrontmatter` to parse the `job_started_at` frontmatter field written by `PublishSpawnNotification`

## v0.62.18

- fix(task/executor): add explicit terminal-phase gate in `parseAndFilter` — tasks with `phase ∈ {human_review, done}` are suppressed before the trigger-phase allowlist, emitting `event=spawn_suppressed` log and `spawn_suppressed_terminal_phase` metric; unknown phases emit `event=unknown_phase`; closes the 2026-05-16 incident where pod 2 dismissed pod 1's GitHub review on task 22fda7e7

## v0.62.17

- fix(lib/delivery): `ParseMarkdownFrontmatter` now returns `map[string]any` preserving native YAML types (int, float64, bool, list, map) — eliminates git merge conflicts caused by one writer serializing `trigger_count: 0` (int) while another serialized `trigger_count: "0"` (quoted string)

## v0.62.16

- refactor(agent/code): factory.go is pure plumbing — `CreateAgentForTaskType` and `CreateDeliverer` removed; new `CreateAgentProvider` returns lib.AgentProvider (healthcheck-only binary); boot-time deliverer construction moved to main.go Run

## v0.62.15

- refactor(agent/gemini): factory.go is pure plumbing — `CreateAgentForTaskType` and `CreateDeliverer` removed; new `CreateAgentProvider` returns lib.AgentProvider (healthcheck-only binary); boot-time deliverer construction moved to main.go Run

## v0.62.14

- refactor(agent/claude): factory.go is pure plumbing — `CreateAgentForTaskType` and `CreateDeliverer` removed; new `CreateAgentProvider` returns lib.AgentProvider; boot-time deliverer construction moved to main.go Run per go-factory-pattern.md

## v0.62.13

- feat(lib): add `AgentProvider` interface for task_type → *Agent dispatch — map-based provider with sorted-accepted-types error message; consumed by per-binary factory refactors that drop `CreateAgentForTaskType` switch statements (factory pattern compliance)

## v0.62.12

- feat(task/executor): probe runner publishes per-stage vault files and task identifiers; `stage:` frontmatter field matches executor branch (spec 033)
- docs: operator cleanup step — after deploy, delete stale `tasks/probe-<agent>.md` files (no stage suffix) from the OpenClaw vault host clone: `git rm tasks/probe-*.md && git commit -m "remove stale shared probe files" && git push`

## v0.62.11

- BREAKING(task/executor): rename oauth-probe probe pipeline to healthcheck — HTTP route `/oauth-probe-trigger` → `/healthcheck-trigger` (404 on old path after deploy); env var `OAUTH_PROBE_CRON_EXPRESSION` → `HEALTHCHECK_CRON_EXPRESSION` (default `0 0 8 * * 1` unchanged); factory `CreateOAuthProbeRunner`/`CreateOAuthProbeCron` → `CreateHealthcheckRunner`/`CreateHealthcheckCron`; interface `OAuthProbeRunner` → `HealthcheckRunner`; published task_type changes from `oauth-probe` to `healthcheck`; in-flight probe tasks with stale frontmatter self-heal on next cron tick via same UUIDv5 task identifier
- chore(lib): `TaskTypeOAuthProbe` constant intentionally retained in `lib/agent_task-type.go` for trading/maintainer consumers — removal deferred until their dispatch specs ship

## v0.62.10

- feat(agent/{claude,gemini,code}): per-task-type dispatch via factory.CreateAgentForTaskType — healthcheck task type routes to a dedicated liveness agent; unknown task_type fails fast with an accepted-types error (spec 031)

## v0.62.9

- feat(agent/claude): add `CreateAgentForTaskType` dispatch function — routes `healthcheck`/`oauth-probe` to liveness agent, `claude` to 3-phase domain agent; update `main.go` to use it (spec 031)

## v0.62.8

- feat(lib/healthcheck): shared liveness handler package — Claude/Gemini/Nop step flavors + NewAgent wrapper (spec 031)
- feat(lib): add TaskTypeHealthcheck constant; update TaskTypeOAuthProbe GoDoc (drop "once introduced" qualifier) (spec 031)

## v0.62.7

- feat(task/executor): inject TASK_TYPE env into every spawned Job from task frontmatter task_type field (spec 030)

## v0.62.6

- feat(agent/claude): add `healthcheck` to `taskTypes` list alongside `claude` + `oauth-probe` — prepares for healthcheck dispatch (rename of `oauth-probe`); no behavior change yet (executor still routes both)
- feat(lib): add TaskType named type with validation, well-known constants, and TaskFrontmatter.TaskType() accessor (spec 030)

## v0.62.5

- feat(agent/{claude,code,gemini}): wire `JobMetrics` into each binary's `Run()` — constructs a fresh registry + pusher at startup, defers `PushContext` for end-of-run metric delivery, records run outcome and duration at every return path; adds `PUSHGATEWAY_URL` (default `http://pushgateway:9090`) and `TASK_TYPE` (default `unknown`) env fields

## v0.62.4

- feat(lib/metrics): per-agent Prometheus PushGateway metrics package — `JobMetrics` interface with `agent_job_run_total` (CounterVec{status}), `agent_job_last_run_timestamp_seconds` (GaugeVec{status}), `agent_job_duration_seconds` (Histogram). Counter pre-initialized for `done`/`failed`/`needs_input`. Counterfeiter mock at `lib/metrics/mocks/job-metrics.go`.

## v0.62.3

- fix(lib/claude): `CLAUDE_CONFIG_DIR` is now always passed to the Claude subprocess, defaulting to `~/.claude` when the consumer has not configured a value. Previously the env var was only set when explicitly configured, which made Claude write `.claude.json` to the agent's ephemeral `$HOME` rather than the persistent `~/.claude/` PVC mount — refresh tokens were silently lost across Job restarts, eventually causing 401 errors. **Behavioral regression**: agents deployed against existing PVCs (which still have `.claude.json` at the old ephemeral path) will fail with "config file not found" on the next Job start. Re-run `claude login` per PVC via [[Agent - Refresh Claude OAuth Login]] after bumping `lib/claude`. A failure to resolve `$HOME` in the pod (rare) now manifests as a hard `Run` error rather than silent ephemeral fallback.

## v0.62.2

- feat(task/executor): add pre-spawn task-type filter — executor computes effective type set (`taskType` ∪ `taskTypes`) from the Config CR and publishes a synthetic failure (phase=ai_review, assignee="" cleared) when a task's `task_type` is absent or mismatched; no Job is spawned and trigger_count/retry_count are not bumped; **NOTE:** tasks without a `task_type` frontmatter field will now be rejected on first event delivery when the agent has `taskType`/`taskTypes` configured — operators must add `task_type` to legacy task templates before deploying this change

## v0.62.1

- feat(task/controller): write `previous_assignee` frontmatter field on every assignee-clear path (trigger cap, retry cap, needs_input) — captures the pre-clear agent name so operator-inbox queries can group parked tasks by parked-by-agent without parsing body content; persists across operator re-delegation

## v0.62.0

- feat: Config CRD gains optional `spec.taskTypes []string` field; `ConfigSpec.Validate` accepts either `taskType` or `taskTypes` (at-least-one-of); `ConfigSpec.Equal` detects `taskTypes` slice diffs; OpenAPIV3Schema gains `taskTypes` array property with item pattern + maxLength and CEL at-least-one-of rule; `taskType` field is marked deprecated in doc comments; generated deepcopy and applyconfiguration updated

## v0.61.6

- feat(task/executor): add POST `/oauth-probe/trigger` HTTP endpoint — fires the OAuth probe loop on demand with fire-and-forget and single-flight semantics; the runner instance is shared with the existing weekly cron so behavior is identical regardless of invocation path

## v0.61.5

- fix(task/executor): OAuth probe task identifiers are now deterministic UUIDv5s per agent (previously `probe-<agent>` literal strings, which the vault scanner silently rewrote with random UUIDs on each scan — producing merge conflicts and breaking `update-frontmatter` re-triggers). Probe vault files remain at the human-readable path `tasks/probe-<agent>.md` (driven by Title, not by task_identifier).

## v0.61.4

- feat(task/executor): add weekly OAuth probe cron (`OAUTH_PROBE_CRON_EXPRESSION`, default `0 0 8 * * 1`) — publishes `create-task` + `update-frontmatter` commands per Config CR on each tick to keep agent PVC OAuth credentials warm; failed probes escalate via existing `human_review` route; new agents auto-enrolled at next tick

## v0.61.3

- chore: bump direct dependencies across `lib/`, `task/controller`, `task/executor`, `agent/claude`, `agent/code`, `agent/gemini`. Notable: `bborbe/time v1.25.10 → v1.27.0`, `bborbe/vault-cli v0.58.1 → v0.64.0`, `bborbe/kafka v1.22.12 → v1.22.15`, `bborbe/errors v1.5.11 → v1.5.13`. Indirect bumps in `IBM/sarama`, `getsentry/sentry-go`, and various `bborbe/*` transitives.

## v0.61.2

- fix(lib/delivery): wrap the failure-section `Reason:` body in a fenced code block. Previously rendered as a single inline bullet, which produced unreadable output in Obsidian / GitHub / generic CommonMark viewers when `Result.Message` was long or contained markdown-confusing characters (asterisks, brackets, braces — common in JSON tails from `lib/v0.61.1`). The fence preserves monospace formatting, prevents stray markdown interpretation, and gives operators a one-click select-and-copy block. Empty-reason fallback keeps its inline form.

## v0.61.1

- fix(lib/claude): surface bounded stdout tail from failed `claude` CLI subprocess runs — ring buffer captures last 5 non-empty stdout lines (512 bytes/line max), joined with ` | `, so the `## Failure` body section on the task page contains the actual CLI diagnostic output (auth failures, rate-limit events, API errors) instead of the empty `claude CLI failed: : exit status 1` rendering caused by stream-json's always-empty stderr

## v0.61.0

- feat: Config CRD gains required `spec.taskType` string field; `ConfigSpec.Validate` rejects empty, non-`^[a-z0-9-]+$`, and >63-char values; `ConfigSpec.Equal` detects `TaskType` diff; OpenAPIV3Schema updated with pattern and maxLength; applyconfiguration regenerated with `WithTaskType` builder; `agent/claude` manifest migrated to `taskType: claude`
- fix(lib/delivery): `passthroughContentGenerator` now writes a `## Failure` body section on `AgentStatusFailed` and `AgentStatusNeedsInput`, mirroring the existing behavior of `fallbackContentGenerator` and `sectionContentGenerator`. Previously, agents using the passthrough generator (e.g. pr-reviewer) lost the failure reason whenever `result.Output` was empty — operators had to dig through TTL-cleaned pod logs to diagnose. Live incident: pr-reviewer task `712b7974-cfbf-5999-a1fc-6946207e21c3` on 2026-05-12 — Claude API 401 → empty task body. Adds table-driven regression test covering every generator × non-success status.

## v0.60.0

- feat: reset `trigger_count` and `retry_count` to 0 when vault scanner detects `assignee` transition from empty to named (operator re-delegation refills spawn budget automatically)
- docs: update `task-flow-and-failure-semantics.md` and `controller-design.md` to document `assignee: ""` as single inbox signal and new escalation shape

## v0.59.0

- feat: clear `assignee` to empty on all escalation paths (trigger cap, retry cap, needs_input) so parked tasks surface in operator inbox by assignee filter
- feat: preserve lifecycle phase on cap escalations — trigger-count and retry-count cap no longer overwrite phase to `human_review`; phase stays at the stage where the cap fired

## v0.58.1

- chore: bump Go toolchain 1.26.2 → 1.26.3 across all modules (stdlib CVE fixes GO-2026-4918, GO-2026-4971)

## v0.58.0

- chore(release): align lib + root tag numbers — paired tag bump to resync `lib/vX.Y.Z` with `vX.Y.Z` at the same commit (latest published `lib/v0.57.0` was stale; this unblocks downstream consumers)
- refactor(lib): move `CreateTaskCommand` (→ `task.CreateCommand`), `UpdateFrontmatterCommand`, `IncrementFrontmatterCommand`, and `BodySection` to `lib/command/task` sub-package; remove flat `agent_task-commands.go`
- refactor(task/controller): migrate command executors to `lib/command/task` types
- refactor(task/executor): migrate `ResultPublisher` to `lib/command/task` types

## v0.54.20

- feat(lib): add `lib/command/task` package with `CreateCommand`, `UpdateFrontmatterCommand`, `IncrementFrontmatterCommand` types, `Validate` methods, and typed command senders

## v0.54.19

- feat(task/controller): create-task executor now writes vault task files at `tasks/{title}.md`; re-validates `Title` on receive with WARN + UUID-path fallback on failure or path collision

## v0.54.18

- feat(lib): add `Title` field to `CreateTaskCommand` with cross-platform-safe validation rules enforced by a new `Validate(ctx)` method
- feat(lib): add `CreateTaskCommandSender` interface and `NewCreateTaskCommandSender` factory with validate-before-send invariant

## v0.54.17

- fix(ci): point `actions/setup-go` at `lib/go.mod` instead of nonexistent root `go.mod`. Multi-module repo has go.mod files only in subdirs (lib, agent/*, task/*); CI was failing immediately at `Set up Go` step.

## v0.54.16

- fix(task/executor): include YAML frontmatter when rendering `TASK_CONTENT` for spawned Jobs. Previously only the body was emitted, causing pr-reviewer (and any agent that reads frontmatter fields like `clone_url`, `ref`, `base_ref`) to fail with `clone_url is missing from task frontmatter`. The executor now emits `---\n<yaml>\n---\n<body>` matching the controller's result writer; round-trips through `lib.ParseMarkdown` cleanly.
- chore(task/controller): drop `agent-task-controller-netpol.yaml` — the K3s+Flannel cluster does not enforce NetworkPolicies; gateway-secret auth on git-rest is the operative defense. Goal [[Enable NetworkPolicy enforcement on K3s cluster]] tracks reintroducing real enforcement.

## v0.54.15

- feat(task/controller): gitrestclient sends `X-Gateway-Secret` + `X-Gateway-Initator` headers on `/api/v1/*` calls when `GATEWAY_SECRET` is set; matches git-rest spec 004 auth contract
- feat(task/controller): add `GATEWAY_SECRET` env / `--gateway-secret` flag (sourced from `OBSIDIAN_OPENCLAW_GATEWAY_SECRET` teamvault key in dev/prod manifests)

## v0.54.14

- feat(task/controller): delete `pkg/gitclient/` and `pkg/conflict/` — all vault I/O now flows through git-rest HTTP API
- feat(task/controller): remove `GIT_URL`, `GIT_BRANCH`, `GEMINI_API_KEY` flags and manifests — git-rest holds the SSH key
- docs: update `docs/controller-design.md` — rewrite vault write sections to reflect git-rest architecture

## v0.54.13

- feat(task/controller): remove SSH key volume from StatefulSet manifest; add `GIT_REST_URL` and `USE_GIT_REST=true` env vars
- feat(task/controller): add `NetworkPolicy` restricting git-rest ingress to agent-task-controller pods only
- docs: add `scenarios/use-git-rest-for-vault-writes.md` — full E2E acceptance criteria for spec-018

## v0.54.12

- feat(task/controller): adapt vault scanner and `FindTaskFilePath` to use `gitclient.GitClient` interface methods instead of `os.DirFS` — enables git-rest HTTP mode
- feat(task/controller): add `USE_GIT_REST` and `GIT_REST_URL` flags to `main.go`; feature flag switches all vault I/O to git-rest HTTP API when enabled
- feat(task/controller): controller `/readiness` reflects git-rest health when `USE_GIT_REST=true`

## v0.54.11

- feat(task/controller): extend `gitclient.GitClient` interface with `ListFiles`, `ReadFile`, `WriteFile` for filesystem-agnostic vault access
- feat(task/controller): add `gitRestGitClientAdapter` in `pkg/gitrestclient` — drop-in `GitClient` implementation backed by git-rest HTTP API

## v0.54.10

- feat(task/controller): add `pkg/gitrestclient` — HTTP client for git-rest API with Get/Post/Delete/List/IsReady, retry with exponential backoff, and Counterfeiter mock
- feat(task/controller): add `controller_gitrest_calls_total` and `controller_kafka_consume_paused_total` Prometheus metrics

## v0.54.9

- feat(lib/claude): add `Resolve()` method to `ClaudeConfigDir` and `AgentDir` that expands a leading `~/` to the user's home directory. `claude-runner.go` now calls `Resolve()` at the env-var emission and working-directory boundaries, so consumers can declare `default:"~/.claude"` (or pass `~/.claude` via env) and have the path correctly expand. Backwards-compatible — existing `.String()` callers see no change.

## v0.54.8

- chore(task/executor): migrate from tools.go to tools.env + Makefile @version pattern; drop obsolete replace directives; bump bborbe/metrics to v0.5.2

## v0.54.7

- chore(task/controller): migrate from tools.go to tools.env + Makefile @version pattern; bump bborbe deps (errors v1.5.11, boltkv v1.12.5, cqrs v0.5.1, http v1.26.11, kafka v1.22.12, kv v1.19.6, log v1.6.12); add GODEBUG=gotypesalias=1 to errcheck for Go 1.24+ generic type alias compatibility

## v0.54.6

- chore(agent/code): migrate from tools.go to tools.env + Makefile @version pattern; drop obsolete replace directives (cellbuf, go-header, go-diskfs, ginkgolinter); bump bborbe deps (errors v1.5.11, cqrs v0.5.1, kafka v1.22.12, sentry v1.9.16, service v1.9.10, time v1.25.10, vault-cli v0.58.1)

## v0.54.5

- chore(agent/claude): migrate from tools.go to tools.env + Makefile @version pattern; drop obsolete replace directives; bump bborbe deps (errors v1.5.11, cqrs v0.5.1, kafka v1.22.12, sentry v1.9.16, service v1.9.10, time v1.25.10, vault-cli v0.58.1)

## v0.54.4

- chore(agent/gemini): migrate from tools.go to tools.env + Makefile @version pattern; drop obsolete replace directives; bump bborbe deps (errors v1.5.11, cqrs v0.5.1, kafka v1.22.12, sentry v1.9.16, service v1.9.10, time v1.25.10, vault-cli v0.58.1)

## v0.54.3

- feat(lib/claude): add `PluginInstaller` + `PluginCommander` + `PluginSpec` — reusable Claude plugin install/update helper, ported from `code-reviewer/agent/pr-reviewer/pkg/plugins` (Phase 2 promotion). Install path runs `marketplace add` + `plugin install`; update path runs `marketplace update` + `plugin update` as soft failures (warn, don't fail). Same fast-path semantics as the local impl. Available to any agent wrapping `claude` CLI.

## v0.54.2

- feat(task/controller): add `CreateTaskCommand` executor — controller now materializes vault task files on Kafka command; idempotent (no-op if file already exists), validates required frontmatter fields (assignee, status)

## v0.54.1

- feat(lib): add `CreateTaskCommand` and `CreateTaskCommandOperation = "create-task"` so producers can request vault task creation via Kafka without embedding vault git logic

## v0.54.0

- refactor(lib): move `AgentStatus`, `AgentResultInfo`, `ResultDeliverer` from `lib/delivery` to `lib` root — removes potential import cycle for new framework primitives; `lib/delivery` still hosts impls (Noop / File / Kafka deliverers, ContentGenerator)
- feat(lib): add agent framework primitives — `Markdown`/`Section` types with `ParseMarkdown`/`Marshal`/`AddSection`/`ReplaceSection`/`InsertSection` mutations; `Step` interface + `Result`; `StepRunner`; `Phase` + `NewPhase`; `Agent` + `NewAgent` dispatcher with unsupported-phase fail-loud sentinel; generic `ExtractSection[T]` / `MarshalSectionTyped` helpers for typed JSON in body sections. Step is the single architectural primitive — code-heavy and AI-heavy agents share the same interface; AI-heavy steps wrap LLM calls, code-heavy steps are pure Go. Multi-step phases enable mid-phase crash resume via guard-based skip-or-run on saved task state.
- feat(lib): add AI step kinds — `AIParser` interface + generic `ParseStep[T]` in lib root for fuzzy markdown → typed Go struct boundary translation (planning-phase pattern); `claude.AgentStepConfig` + `claude.NewAgentStep` in `lib/claude` wraps a Claude CLI invocation as an `agentlib.Step` (single-Claude-call agent pattern, e.g. trade-analysis / pr-reviewer). Concrete `AIParser` impls (Gemini structured output, Claude JSON mode) live in their respective sub-packages.
- feat(lib): add `delivery.NewPassthroughContentGenerator` — returns `result.Output` verbatim with status/phase frontmatter applied on top. Used by the new agent framework: `StepRunner` produces the full marshaled task in `result.Output`; the deliverer must publish it as-is rather than splice into a `## Result` section (which is what `FallbackContentGenerator` does for the legacy single-shot pattern).
- refactor(agent/claude): migrate to the new agent framework. Single `claude.NewAgentStep` per phase, three phases (planning, in_progress, ai_review) sharing the same step preserves CRD trigger compatibility and existing per-invocation behavior (run Claude, mark done). Both Kafka mode (main.go) and file mode (cmd/run-task/main.go) updated. Factory replaces `CreateTaskRunner` with `CreateClaudeRunner`; uses `PassthroughContentGenerator` for both deliverer kinds. Existing tests pass unchanged. Becomes the canonical AI-heavy agent reference — future agents (trade-analysis, pr-reviewer) follow this shape.
- feat(agent/code): canonical pure-code agent reference. Three phases × 1 pure-Go step each (PlanStep / ExecuteStep / VerifyStep), no LLM dependency. Math agent (operation + a + b → result + verify) with typed JSON section handoffs. Demonstrates that the framework works without any AI deps — useful template for orchestration agents, data agents, validation agents. Verified end-to-end via `cmd/run-task` against a frontmatter-only task file.
- feat(agent/gemini): canonical boundary-translator agent reference. Three phases — planning uses generic `lib.NewParseStep[Plan]` wrapping a Gemini-backed `AIParser` (ported from `trading/agent/backtest/pkg/task-content-parser.go`, structured output via `google.golang.org/genai` with reflective schema derivation); in_progress + ai_review are pure-Go ExecuteStep + VerifyStep. Same math domain as agent/code but takes fuzzy human input (e.g. "Compute 3 plus 5"). Demonstrates the canonical AI usage pattern: LLM only at the boundary, deterministic code everywhere else. Concrete `Parser` lives in `agent/gemini/pkg/parser` per Rule of Three — promote to `lib/gemini/` when a 2nd consumer emerges.
- refactor(lib + agents): main.go slim-down. (1) `agentlib.PrintResult` in lib root replaces 6 duplicated `printResult` helpers across the 3 reference agents × 2 entry points. (2) `claude.ParseKeyValuePairs` in lib/claude replaces duplicated parser used by claude main + cmd/run-task. (3) `claude/pkg/factory.CreateAgent` collapses the runner + step + 3-phase agent assembly into one call; `CreateDeliverer` wraps the Kafka-or-Noop deliverer pattern with cleanup. (4) `application.TaskID` switches from `string` to `agentlib.TaskIdentifier` (argumentv2 unmarshals the named string type directly — drops the inline `agentlib.TaskIdentifier(...)` cast). (5) `application.Phase` becomes a typed `domain.TaskPhase` field with `arg/env/default` tags — drops the `os.Getenv("PHASE")` + manual default block in 3 main.go files. (6) `agentlib.Agent.Run` takes `domain.TaskPhase` instead of string; `Phase.Name` and `NewPhase` parameter are also `domain.TaskPhase`. Net: agent/claude main.go drops from 167 → 96 lines.
- feat(lib): `TaskFrontmatter.Int(key)` and `TaskFrontmatter.String(key)` generic accessors — same `int|float64` switch pattern as the existing typed methods (RetryCount/MaxRetries/etc), but for ad-hoc fields without dedicated typed getters. Used by agent/code's PlanStep to read frontmatter operands.
- refactor(agent/code + agent/gemini): align factory shape with agent/claude. Both now expose `CreateAgent(...)` (assembles 3-phase agent) + `CreateDeliverer(...)` (Kafka-or-Noop with cleanup). main.go and cmd/run-task/main.go drop their inline assembly + createDeliverer methods. Gemini's `CreateAgent` takes the `agentlib.AIParser` so the parser stays application-controlled (lifecycle / config). Net: code main.go 111→76 lines, gemini main.go 124→85 lines.

## v0.53.5

- feat(lib): add NewSectionContentGenerator(heading) to lib/delivery for phase-aware agents writing custom section headings (## Plan, ## Review, etc.) — same status-frontmatter + failure-section semantics as FallbackContentGenerator

## v0.53.4

- feat(lib): add AgentStatusInProgress for step-level in-place saves; preserves phase frontmatter, ignores NextPhase. Enables multi-step phase handlers to commit intermediate state without triggering phase advance.

## v0.53.3

- fix(lib): `kafkaResultDeliverer` now keeps `status: in_progress` when an agent returns `status: done` with a `NextPhase` that requests a non-terminal phase (planning/in_progress/ai_review/human_review); only `NextPhase: done` or empty sets `status: completed` — unblocks multi-phase agents from the post-phase-1 stall (live dev bug observed on hypothesis agent task `cde7365b` 2026-04-24)

## v0.53.2

- feat(lib): Agents can request a phase transition via new `NextPhase` field on `AgentResultInfo` and `AgentResultLike` — `kafkaResultDeliverer` writes the requested phase on `status: done`; failure/needs_input paths continue to escalate to `human_review` (074/077 rules win).
- BREAKING: `AgentResultLike` interface gains a `GetNextPhase() string` method — downstream consumers of `lib/claude` (pr-reviewer, backtest-agent, trade-analysis, hypothesis) must add this method to their concrete `AgentResult` types when bumping to this lib version.

All notable changes to this project will be documented in this file.

Please choose versions by [Semantic Versioning](http://semver.org/).

* MAJOR version when you make incompatible API changes,
* MINOR version when you add functionality in a backwards-compatible manner, and
* PATCH version when you make backwards-compatible bug fixes.

## v0.53.1

- fix(lib): agent-returned `status: failed` now routes to `phase: human_review` (was: `ai_review`) and writes a dedicated `## Failure` body section with the failure reason — symmetric with `PublishFailure` behavior for K8s Job crashes
- fix(lib): `kafkaResultDeliverer.DeliverResult` no longer emits `phase: ai_review` on failure; `needs_input` and `failed` both route to `human_review` (retries are the controller's job via `trigger_count`)

## v0.53.0

- feat: Inject BUILD_GIT_VERSION (from `git describe --tags --always --dirty`) into all service images and surface it in startup logs of task/controller and task/executor.

## v0.52.7

- fix: reorder `resultWriter.applyRetryCounter` to run `trigger_count` cap escalation BEFORE the `spawn_notification` early return; fixes a live-observed regression of the 072 hotfix where agent result writes that inherited `spawn_notification: true` via `mergeFrontmatter` skipped the cap check and reverted `phase: human_review` to `ai_review` (task `ba1bad61-5ad4-48e7-ad05-e15ba8dfbfb9` on dev, controller v0.52.4); adds a regression-guard unit test

## v0.52.6

- fix(executor): `PublishFailure` now escalates K8s Job failures to `phase: human_review` (was: `ai_review`) and records the failure reason in a `## Failure` body section with timestamp and job name
- feat(lib): `UpdateFrontmatterCommand` gains an optional `Body` field (`*BodySection`); controller's executor applies `ReplaceOrAppendSection` when set — backward-compatible, nil Body preserves current frontmatter-only behavior

## v0.52.5

- feat(executor): inject `PHASE` env var into spawned agent Jobs, sourced from task frontmatter `phase` field (empty string when absent); enables per-phase dispatch in phase-aware agents without parsing `TASK_CONTENT` frontmatter

## v0.52.4

- fix: enforce `trigger_count >= max_triggers` escalation server-side in `resultWriter.applyRetryCounter` so `phase: human_review` stays sticky across stale-payload result writes; adds `## Trigger Cap Escalation` section with dedup; adds dedup to the existing `## Retry Escalation` path; unit-tested for the live dev clobber scenario

## v0.52.3

- test: add controller integration tests proving UpdateFrontmatterCommand partial-merge semantics preserve trigger_count across spawn-notification and failure sequences

## v0.52.2

- fix: migrate executor PublishSpawnNotification and PublishFailure from full-frontmatter rewrite to UpdateFrontmatterCommand (partial keys only), eliminating clobber of trigger_count; delete PublishRetryCountBump from ResultPublisher interface and implementation (spec 016, builds on spec 015 atomic primitives)

## v0.52.1

- fix: rename CommandOperation strings `increment_frontmatter` → `increment-frontmatter` and `update_frontmatter` → `update-frontmatter` so they pass cqrs regex `^[a-z][a-z-]*$`; unblocks trigger_count increment publish; adds regression test enumerating all lib CommandOperation constants against base.CommandOperation.Validate

## v0.52.0

- feat: trigger_count / max_triggers frontmatter fields bound executor spawn loops; atomic IncrementFrontmatterCommand makes counter non-idempotent; retry_count silently deprecated (executor no longer bumps it)

## v0.51.0

- feat: add AtomicReadModifyWriteAndCommitPush to GitClient interface and implementation for read-modify-write under a single mutex
- feat: add IncrementFrontmatterExecutor command handler that atomically increments a named frontmatter field and escalates phase to human_review when trigger_count reaches max_triggers
- feat: add UpdateFrontmatterExecutor command handler for atomic partial-key frontmatter updates without clobbering concurrent writes
- feat: wire both new executors into CreateCommandConsumer factory with gitClient and taskDir parameters
- feat: export FindTaskFilePath, ExtractFrontmatter, ExtractBody helpers from result package for cross-package reuse
- feat: add FrontmatterCommandsTotal Prometheus counter for increment_frontmatter and update_frontmatter operations

## v0.50.0

- feat: add TriggerCount/MaxTriggers frontmatter accessors and IncrementFrontmatterCommand/UpdateFrontmatterCommand Kafka command types to lib

## v0.49.0

- feat: task-event handler consults per-Config trigger phases/statuses with default fallback; removes hardcoded allowedPhases list

## v0.48.0

- feat: Config CRD gains optional spec.trigger with phases/statuses lists; ConfigSpec.Equal and Validate updated; AgentConfiguration.Trigger wired from config resolver; deepcopy regenerated

## v0.47.0

- feat: priorityClassName field on Config CRD enables K8s-native concurrency cap via ResourceQuota; executor stamps value onto spawned Job PodTemplates; agent-claude bundle includes PriorityClass and per-env ResourceQuota manifests

## v0.46.0

- feat: add `priorityClassName` field to `ConfigSpec`, `AgentConfiguration`, and CRD OpenAPIV3Schema to enable K8s-native concurrency control via PriorityClass + ResourceQuota

## v0.45.2

- fix: fallbackContentGenerator.Generate now trusts AgentResultInfo.Output verbatim when non-empty, eliminating the double `## Result` heading and duplicated `**Message:**` line observed in 2026-04-20b smoke writebacks
- refactor: split fallbackContentGenerator internals into applyStatusFrontmatter + buildMinimalResultSection helpers; public ContentGenerator interface unchanged

## v0.45.1

- fix: ReplaceOrAppendSection now coalesces multiple existing `## Result` sections into exactly one, fixing duplicate sections observed in 2026-04-20 smoke writebacks
- refactor: split markdown section helpers into HasSection, AppendSection, ReplaceSection (ReplaceOrAppendSection now composes them); public API unchanged

## v0.45.0

- Generalize ResultDeliverer and TaskRunner interfaces with AgentResultLike type parameter
- Add AgentResultLike constraint interface with GetStatus/GetMessage/GetFiles/RenderResultSection
- Add getter methods to AgentResult to satisfy AgentResultLike
- Wire agent/claude to use generic claude.TaskRunner[claude.AgentResult] and claude.ResultDeliverer[claude.AgentResult]
- Update golang.org/x/* dependencies (crypto, net, sys, tools, vuln, etc.)
- Bump counterfeiter to v6.12.2

## v0.44.1

- fix: controller result writer no longer increments retry_count — counter is maintained by executor at spawn time, preventing inflation from kubectl job deletions (spec 011)
- refactor: remove spec 010's phase==human_review guard from result writer — dead code after spawn-time accounting

## v0.44.0

- feat: executor publishes retry_count bump to agent-task-v1-request before spawning K8s Job (spawn-time accounting, spec 011)

## v0.43.2

- fix: executor `IsJobActive` now queries the same `agent.benjamin-borbe.de/task-id` label that `SpawnJob` writes onto the Job metadata, fixing the respawn loop where the controller repeatedly spawned duplicate jobs because it could not detect the existing one
- test: add integration test verifying `SpawnJob` + `IsJobActive` share the same label contract
- chore: add go.mod replace directives to work around osv-scanner compile error in containerd@v1.7.30

## v0.43.1

- docs: update agent/claude workflow.md to distinguish `needs_input` (semantically impossible/underspecified task) from `failed` (infrastructure error eligible for retry)

## v0.43.0

- feat: distinguish `needs_input` (task-level, human_review immediately, no retry) from `failed` (infra-level, retry up to max_retries)
- fix: prose-wrapped Claude output no longer synthesises an infra failure; result parser extracts the last balanced JSON object from any surrounding text
- fix: controller result writer skips retry counter when incoming result already has `phase: human_review`

## v0.42.1

- chore: remove unused duplicate `lib/claude.TaskContent` type (use `lib.TaskContent`)
- refactor: replace `errors.Wrapf` with `errors.Wrap` in lib validation helpers (no format verbs)
- refactor: inject `CurrentDateTimeGetter` into `CreateKafkaResultDeliverer` factory for testability
- fix: use `glog.V(2).Infof` consistently inside the V(2)-guarded block in `lib/claude/log-tool-use.go`
- chore: reorder `ClaudeModel` type above its constants

## v0.42.0

- feat: executor watches batch/v1 Jobs via shared informer and publishes synthetic failure results for OOMKilled, evicted, and backoffLimit-exceeded Jobs; feeds controller's retry counter identically to agent-published failures
- feat: executor deletes terminal Jobs after publishing synthetic failure result, preventing stale Job accumulation
- fix: executor taskStore is cleaned up on completed task events so job informer does not emit spurious synthetic failures after agent success

## v0.41.0

- feat: executor adds `agent.benjamin-borbe.de/task-id` label to spawned K8s Jobs for informer lookup
- feat: `SpawnJob` returns `(string, error)` with the spawned job name for spawn-notification publishing
- feat: executor publishes spawn notification to `agent-task-v1-request` after spawning, writing `current_job` and `job_started_at` to task file without incrementing retry counter
- feat: thread-safe `TaskStore` stores original task on spawn for informer failure publishing
- feat: executor checks `current_job` frontmatter field for idempotent spawn detection alongside K8s `IsJobActive`
- refactor: extract `parseAndFilter` and `spawnIfNeeded` helpers in `ConsumeMessage` to satisfy funlen limit

## v0.40.0

- feat: add `SpawnNotification()` and `CurrentJob()` accessors to `TaskFrontmatter` for executor job-spawn tracking
- feat: controller skips retry counter increment when result carries `spawn_notification: true`

## v0.39.0

- BREAKING: `agent.benjamin-borbe.de/v1` `AgentResources` now has nested `requests` and `limits` sub-objects instead of flat `cpu`/`memory`/`ephemeral-storage`. Update existing `Config` manifests before re-applying. Apply the updated CRD first, then re-apply any `Config` resources.
- feat: Propagate `Resources` from `Config` CRD (cpu/memory/ephemeral-storage, requests and limits independent) to spawned agent Job container; fixes OOMKill of Claude-Code-based agents that inherited the namespace LimitRange default of 50Mi.

## v0.38.0

- feat: Implement retry counter in `task/controller` `ResultWriter` — increments `retry_count` on each non-completed result write and escalates to `phase: human_review` with `## Retry Escalation` section when `retry_count >= max_retries` (default 3)

## v0.37.0

- feat: Add `RetryCount()` and `MaxRetries()` typed accessors to `lib.TaskFrontmatter` with int/float64 dual-source handling (YAML and Kafka paths)
- fix: `FallbackContentGenerator` now sets `phase: ai_review` on failure instead of `phase: human_review`, aligning file-based delivery with Kafka delivery and enabling controller retry counter

## v0.36.0

- feat: Add `agent-claude` service — headless Claude Code CLI runner for task execution; spawns `claude --print --output-format stream-json` with configurable model, allowed tools, env, working directory; publishes results via Kafka (when TASK_ID is set) or falls back to noop
- feat: Add `lib/delivery` package — generic `ResultDeliverer` (noop/file/kafka) and `ContentGenerator` with markdown frontmatter helpers; agents in other repos can depend on it for Kafka task-update publishing
- feat: Add `lib/claude` package — generic Claude CLI runtime (`ClaudeRunner`, `TaskRunner`, `BuildPrompt`, `Instructions` XML rendering, `AgentResult` types) moved out of `agent-claude/pkg/` so multiple agent services can share it
- feat: Add agents config handler in task/controller
- fix: Task file write via Kafka pipeline
- docs: Move agent-crd-specification and related docs to `specs/`
- docs: Task-retry design idea

## v0.35.0

- feat!: Rename AgentConfig CRD to Config and move the API group from `agents.bborbe.dev` to `agent.benjamin-borbe.de` to match the bborbe convention (`alerts.monitoring.benjamin-borbe.de`, `schemas.cdb.benjamin-borbe.de`, …); CRD is now `configs.agent.benjamin-borbe.de` with short name `cfg`; no cluster migration needed because the old CRD was never applied
- feat: Example Config CR `agent-claude` under `task/executor/k8s/`; trading-specific CRs (backtest-agent, trade-analysis) ship from the trading repo

## v0.34.0

- feat: Replace hardcoded `agentConfigs` slice in `task/executor/main.go` with a live in-memory store fed by a Kubernetes informer on `Config` resources; introduce `ConfigResolver` for per-lookup conversion with branch tagging; wire `K8sConnector.Listen` via `SharedInformerFactory`; executor binary has no compiled-in agent catalog
- feat: Example Config CRs under `task/executor/k8s/` (agent-claude); trading-specific CRs (agent-backtest-agent, agent-trade-analysis) moved to the trading repo
- feat: RBAC extended to grant executor ServiceAccount cluster-scoped write on `customresourcedefinitions` (self-install) and namespace-scoped `get/list/watch` on `configs.agent.benjamin-borbe.de`

## v0.33.0

- feat: Introduce AgentConfig CRD (`agents.bborbe.dev/v1`) with Go types under `task/executor/k8s/apis/agents.bborbe.dev/v1/`, typed clientset/informers/listers/applyconfigurations generated via `k8s.io/code-generator`, and `K8sConnector` with `SetupCustomResourceDefinition` for CRD self-install (create or update) on startup

## v0.33.0

- docs: Promote `spec.env`, `spec.secretName`, `spec.volumeClaim`, `spec.volumeMountPath` from "Future Extensions" to first-class AgentConfig CRD fields in agent-crd-specification.md; update trade-analysis example to reflect real PVC/secret wiring; align Who-Uses-the-CRD table with job-creator field usage

## v0.32.0

- feat: Add SecretName field to AgentConfiguration; SpawnJob injects per-agent K8s secret as envFrom on the container when SecretName is set; backtest-agent and trade-analysis-agent configured with their respective secrets

## v0.31.0

- feat: Validate task_identifier in vault scanner — non-UUID and duplicate identifiers are automatically replaced with generated UUIDs; valid unique UUIDs are preserved unchanged

## v0.30.0

- feat: Add optional PVC volume mount to AgentConfiguration (VolumeClaim, VolumeMountPath fields); SpawnJob mounts the PVC into agent containers when configured, returns error if VolumeMountPath is missing

## v0.29.0

- refactor: Remove `ANTHROPIC_API_KEY` plumbing from task/executor; trade-analysis-agent now authenticates via `claude /login` instead of API key env var (k8s secret entry, env var, main.go field, and PLACEHOLDER references in dev.env/prod.env all removed)

## v0.28.0

- feat: Add `agent_build_info` Prometheus gauge (`lib.BuildInfoMetrics`) and wire `BUILD_GIT_COMMIT` / `BUILD_DATE` into task/controller + task/executor so Prometheus can report the running commit per service

## v0.27.0

- feat: Add per-agent AgentConfiguration type to task/executor so each agent receives only its required API keys (backtest-agent gets GEMINI_API_KEY, trade-analysis-agent gets ANTHROPIC_API_KEY) instead of sharing a single key across all agents

## v0.26.0

- feat: Add stage filter to task/executor so each executor (dev/prod) only spawns jobs for tasks whose frontmatter `stage` matches its branch; tasks without `stage` default to `prod`

## v0.25.0

- feat: Add Prometheus counters to task/controller (scan cycles, tasks published, results written, git push retries, conflict resolutions) and task/executor (task events consumed, jobs spawned) for pipeline observability

## v0.24.2

- docs: Fix TASK_CONTENT example in agent-job-interface.md to show body-only (no frontmatter)
- docs: Add frontmatter merge, git serialization, push retry, and LLM conflict resolution to controller-design.md
- complete spec-006 (result-writer-conflict-resolution)
- add Prometheus metrics prompt for controller and executor

## v0.24.1

- fix: Merge existing task file frontmatter with agent-provided frontmatter in ResultWriter so keys like assignee, tags, and custom fields are preserved on writeback

## v0.24.0

- feat: Add Gemini LLM conflict resolver to task/controller so rebase merge conflicts are automatically resolved via the Gemini API (gemini-2.5-flash) before retrying push

## v0.23.1

- refactor: Replace in-memory DuplicateTracker with K8s Job label lookup (IsJobActive) in task/executor so deduplication survives restarts and completed tasks can be retriggered

## v0.23.0

- feat: Add push-retry with fetch+rebase in task/controller gitClient so concurrent pushes recover automatically; conflict markers abort rebase and return an error

## v0.22.5

- fix: Serialize concurrent git operations in task/controller with sync.Mutex and AtomicWriteAndCommitPush to prevent dirty commits when scanner and result writer run simultaneously

## v0.22.4

- fix: Enable CQRS result sending in task result executor so command senders receive processing confirmation

## v0.22.3

- fix: Add diagnostic logging to task result executor and result writer for debugging e2e pipeline failures

## v0.22.2

- refactor: Replace hand-built batchv1.Job struct in JobSpawner with bborbe/k8s fluent builders, adding TTL auto-cleanup (600s), pod template labels, and builder validation

## v0.22.1

- fix: Tolerate duplicate YAML frontmatter keys in VaultScanner by deduplicating before unmarshal (last value wins)

## v0.22.0

- feat: Change K8s Job naming in task executor from `agent-{taskID[:8]}` to `{assignee}-{YYYYMMDDHHMMSS}` to eliminate retrigger collisions; inject time via `CurrentDateTimeGetter`

## v0.21.1

- fix: Remove Object from Task.Validate to unblock agent result writeback
- fix: Use teamvaultPassword (not teamvaultUrl) for GEMINI_API_KEY secret
- fix: Rename GEMINI_API_KEY to GEMINI_API_KEY_KEY env var for teamvault resolution

## v0.21.0

- feat: Pass GEMINI_API_KEY from K8s Secret through executor Deployment to spawned agent Jobs

## v0.20.15

- fix: Add imagePullSecrets to spawned K8s Jobs for private registry auth

## v0.20.14

- feat: Add backtest-agent to task/executor assignee→image map
- fix: Derive agent image tag from BRANCH env var at runtime (supports dev/prod)
- fix: Update scenarios to use OpenClaw vault paths (tasks/ not 24 Tasks/)

## v0.20.13

- feat: Add backtest-agent to task/executor assignee→image map (hardcoded tag, superseded by v0.20.14)
## v0.20.12

- fix: Rename command operation from `update-result` to `update` to match CQRS convention
- docs: Update controller-design, job-creator-design, kafka-schema-design, agent-job-lifecycle to reflect current architecture (remove prompt layer, fix result flow)

## v0.20.11

- fix: Rename command operation from PascalCase `UpdateResult` to kebab-case `update` to comply with CQRS naming convention

## v0.20.10

- fix: Sanitize agent result content to escape bare `---` lines that would corrupt task file YAML frontmatter

## v0.20.9

- fix: Inject CurrentDateTimeGetter into taskPublisher to eliminate time.Now() in production code
- fix: Remove time.Local and format.TruncatedDiff from main_test.go to eliminate data race with gexec.Build

## v0.20.8

- Fix git pull with --rebase for diverged branches (controller commits locally)

## v0.20.7

- Fix git pull strategy error by adding --ff-only flag

## v0.20.6

- refactor: Rename TaskFile to Task, introduce TaskContent named type with non-empty validation

## v0.20.5

- Improve trivy ignorefile resolution with local→root→none wildcard fallback
- Add dark-factory prompt for TaskFile→Task rename

## v0.20.4

- Use ROOTDIR for trivy ignorefile, remove per-subdir .trivyignore copies
- Upgrade go-git to v5.17.1 in task/executor (CVE fix)

## v0.20.3

- refactor: Update task/executor handler and job spawner to consume lib.TaskFile from Kafka, reading status/phase/assignee via frontmatter accessors and passing content/UUID as TASK_CONTENT/TASK_ID env vars to K8s Jobs

## v0.20.2

- refactor: Update task/controller scanner, publisher, and sync loop to use lib.TaskFile; parse frontmatter as generic map, extract markdown body via extractBody helper, pass unknown status values through as strings

## v0.20.1

- refactor: Merge Task and TaskFile into single TaskFile type with base.Object[base.Identifier] embed and stable TaskIdentifier business key; remove TaskContent, TaskName, and old Task types; change Phase() accessor to return *domain.TaskPhase

## v0.20.0

- feat: Wire CQRS command consumer in task/controller to consume agent-task-v1-request and write results to vault via ResultWriter
- feat: Add DataDir and NoSync CLI flags to task/controller for BoltDB Kafka offset persistence

## v0.19.0

- feat: Add TaskFrontmatter (typed map with Status/Phase/Assignee accessors) and TaskFile types to lib/
- feat: Add ResultWriter to task/controller that writes agent results back to vault task files

## v0.18.0

- feat: Pass TASK_ID env var to K8s Jobs spawned by task/executor so agents can reference their task on result publish

## v0.17.2

- refactor: Remove prompt layer (prompt/controller, prompt/executor, Prompt types from lib/) — replaced by task/executor

## v0.17.1

- fix: Pin opencontainers/runtime-spec v1.2.0 to resolve osv-scanner compilation error
- docs: Rewrite agent-result-capture spec for agent-publishes-result architecture
- docs: Update agent-job-interface.md with CQRS result publishing and detailed Pattern B contract

## v0.17.0

- refactor: Remove prompt layer (prompt/controller, prompt/executor, Prompt types from lib/) — replaced by task/executor
- fix: Update moby/buildkit to v0.28.1 and containerd to v1.7.30 to resolve OSV vulnerabilities
- docs: Add agent-job-interface.md with three agent patterns (git-native, persistent service, ephemeral Job)

## v0.16.0

- feat: Add K8s manifests for task/executor (Deployment, Service, Secret, ServiceAccount, Role, RoleBinding)

## v0.15.0

- feat: Implement task/executor pipeline with TaskEventHandler (status/phase/assignee filters, dedup), JobSpawner (K8s batch/v1), and factory wiring

## v0.14.0

- feat: Add task/executor service skeleton with standalone go.mod, Makefile, Dockerfile, and bare HTTP server

## v0.13.0

- feat: Add phase filter to TaskEventHandler in prompt/controller to only process tasks in planning, in_progress, or ai_review phases

## v0.12.1

- fix: pass run.NewTrigger() instead of nil to Kafka consumer to prevent nil pointer panic

## v0.12.0

- feat: Add K8s deployment manifests for prompt/controller (Deployment, Service, Secret)
- fix: Add missing Makefile.env and common.env includes to prompt/controller Makefile

## v0.11.1

- Inject PromptIdentifierGenerator into TaskEventHandler for deterministic testing

## v0.11.0

- feat: Add Kafka task event consumer to prompt/controller that converts in-progress tasks into prompt events
- feat: Add kafka-brokers and branch CLI flags to prompt/controller

## v0.10.0

- feat: give prompt/controller its own go.mod as a standalone Go module

## v0.9.2

- bump bborbe/http v1.26.8, bborbe/run v1.9.12
- bump moby/buildkit v0.28.1, containerd/cgroups v3.1.2
- bump opencontainers/runtime-spec v1.3.0
- remove grpc-gateway/v2 indirect dep
- clean osv-scanner ignores after buildkit upgrade

## v0.9.1

- refactor: eliminate `frontmatterID` struct and `parseTask` method from vault_scanner; parse `domain.Task` once in `processFile` removing redundant file read and double-parsing

## v0.9.0

- feat: Inject stable UUIDv4 task_identifier into vault task frontmatter and use UUID as TaskIdentifier on Kafka events

## v0.8.0

- feat: add CommitAndPush to GitClient interface and implement it with git add/commit/push subprocess calls

## v0.7.2

- refactor: wrap bare return err statements in task/controller with errors.Wrapf for operation context

## v0.7.1

- refactor: move trigger channel ownership into SyncLoop; expose Trigger() method on SyncLoop interface; remove raw channel from factory and main.go

## v0.7.0

- feat: add /trigger HTTP endpoint for on-demand vault scan cycles
- feat: add trigger channel to VaultScanner for external scan triggering
- docs: add dark-factory prompts for trigger endpoint and UUID task identifier spec

## v0.6.2

- fix: add separate BRANCH env var for Kafka topic prefix (was using GIT_BRANCH 'main' instead of 'dev'→'develop')

## v0.6.1

- fix: change TASK_DIR from '24 Tasks' to 'tasks' matching OpenClaw vault structure
- fix: return publish errors instead of logging warnings (fail fast via CancelOnFirstErrorWait)
- docs: add deployment guide with buca workflow and useful links

## v0.6.0

- refactor: replace go func() with run.CancelOnFirstErrorWait in sync_loop
- refactor: change VaultScanner interface to caller-owned channel (Run(ctx, chan<- ScanResult))
- fix: reduce cognitive complexity by extracting processResult method
- feat: add /setloglevel endpoint with 5-minute auto-reset
- fix: align glog V-levels (V2=heartbeat, V3=per-item, V4=trace)
- docs: add README with service description and dev/prod setloglevel links

## v0.5.0

- feat: switch git auth from token to SSH key mounted as K8s secret volume
- feat: migrate to per-service go.mod with replace directives for shared lib (matching trading monorepo pattern)
- feat: decouple GIT_BRANCH from BRANCH env var for independent vault repo branch control
- fix: update .gitignore to match trading pattern (vendor without prefix for per-service dirs)
- fix: osv-scanner scans current dir instead of ROOTDIR to avoid vendor false positives

## v0.4.0

- feat: refactor TaskPublisher to use CQRS EventObjectSender stack (SyncProducer → JSONSender → EventObjectSender) matching trading best practices
- feat: add K8s deployment manifests for task/controller (StatefulSet with PVC, Service, Secret with teamvault)
- feat: add shared K8s infra (Makefile.k8s, Makefile.env, env files) for make apply workflow
- chore: align test suites with GinkgoConfiguration + 60s timeout, add gexec compile test to main_test.go

## v0.3.1

- chore: verify all tests pass, linting succeeds, and precommit checks are green

## v0.3.0

- feat: wire VaultScanner to TaskPublisher via SyncLoop in task/controller, publishing changed and deleted task events to Kafka; integrate sync loop with HTTP server in main.go for concurrent operation with graceful shutdown

## v0.2.0

- feat: add VaultScanner service in task/controller that polls git, detects file changes via sha256 content hashing, parses YAML frontmatter, and emits ScanResult events with changed and deleted task identifiers

## v0.1.0

### Added
- Initial project structure
- [Module] github.com/bborbe/agent
- feat: add GitClient interface and implementation in task/controller for git clone/validate via os/exec subprocess
- feat: add CLI flags (git-url, git-token, kafka-brokers, git-branch, poll-interval, task-dir) to task/controller application struct
- fix: update osv-scanner in Makefile.precommit to use ROOTDIR so subdirectory make precommit can find go.mod
- chore: suppress pre-existing moby/buildkit vulnerability in .osv-scanner.toml
