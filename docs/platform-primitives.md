# Crux platform contract

**Status: normative. Version 1.0.**

This is the contract an agent platform must satisfy before Hive, or any part
of Crux, is moved onto it. It is not a feature wish list and not a comparison
chart. A proposal to adopt a different platform is not considered until its
author has read this page and shown evidence for every MUST.

The words MUST, MUST NOT, SHOULD and MAY are used as in RFC 2119.

## 1. Parties and scope

- **Hive** is the consumer. It owns the ACMM levels, the stage-label state
  machine, the governor and drift detection. Those stay in Hive. Crux records
  what happened and the driver decides what it means.
- **The platform** is whatever supplies the runtime below Hive: today, Crux.
- A candidate platform is bound only by the clauses in section 4. How it
  implements them is its own choice. Removing or weakening a behavior is not
  an implementation choice.

## 2. Conformance rules

1. A candidate conforms only if every MUST in section 4 is met.
2. Each MUST needs evidence: a document, an API, or a running demo on the
   candidate. "Planned" and "could be added" are not evidence.
3. The candidate MUST pass the acceptance test in section 6 and attach the
   logs.
4. An unmet MUST blocks adoption until it is closed. A MUST met only by asking
   Hive to give up the behavior counts as unmet.
5. SHOULD clauses are weighed, not blocking.
6. Production use is the standard. A platform with no production deployment
   has not demonstrated conformance, whatever its design says.

## 3. Today's baseline

Crux is the reference implementation. Hive runs on it in production and the
community's adoption was built on it. Where this contract and Crux differ, that
is a defect in one of them and is fixed by change request (section 9), not by
quietly dropping the clause.

## 4. Requirements

### 4.1 Run context

- **R1.** The platform MUST start every run with no conversation history from
  any earlier run of the same agent. In Crux this is `clear_on_kick`, on by
  default, delivered as `/clear` before the prompt.
- **R2.** Before clearing, the platform MUST drain the agent CLI's own
  persistent memory into reviewable, scoped draft knowledge, then wipe that
  store, in that order. No hidden per-agent memory may survive a run.
- **R3.** A resume run MUST be able to skip the clear, because it continues
  prior work.
- **R4.** Context MUST live with the project (repository, `AGENTS.md`, issue
  and PR state, knowledge store), not with the agent. An agent MUST be
  recoverable by a clean restart.

### 4.2 Prompts

- **R5.** The platform MUST render a named prompt template per agent, filled
  per run with live values (for example the open PR and issue lists), and MUST
  export the repository scope (`HIVE_REPO`, `HIVE_REPOS`) into the agent's
  environment.
- **R6.** Repository scope in a prompt MUST authorize only. It MUST NOT clone
  or provision anything.
- **R7.** The platform MUST read `AGENTS.md` (nearest file wins) and named
  skills and prepend them to the prompt.
- **R8.** Backend-specific prompt additions MUST be applied at delivery, where
  the real backend is known, not by editing shared templates.
- **R9.** Large prompts MUST NOT block other agents or the runtime while they
  are delivered.

### 4.3 Agents and CLIs

- **R10.** The platform MUST drive real coding-agent CLIs (Copilot, Claude,
  Codex, Gemini, Bob and others), not only inference endpoints, including
  prompt-ready checks, input clearing, delivery and submission.
- **R11.** Delivery to one agent MUST be exclusive. A second delivery to the
  same agent while one is in progress MUST be refused, and a restart during
  delivery MUST abandon the remainder.
- **R12.** Each run's output MUST be archived as its own log.
- **R13.** An agent MUST be defined declaratively: backend, model, role,
  permission mode, clear-on-run, prompt template, stale timeout, restart
  strategy, launch override, bring-your-own agent spec, trigger channels and
  ACMM levels.
- **R14.** The permission mode (`ADVISORY`, `ISSUES_ONLY`, `ISSUES_AND_PRS`,
  `ISSUES_PRS_MERGE`) MUST be enforced by the platform, not only described.

### 4.4 Supervision

- **R15.** The platform MUST supervise agents: start, observe, nudge, stop,
  and recover from stalls and crash loops.

### 4.5 Containment and policy

- **R16.** Runs MUST be able to execute from a checkout pinned at a commit and
  in a sandbox (container or Kubernetes Job) that returns a real exit code.
- **R17.** Agents MUST NOT hold credentials. The platform MUST enforce policy
  at the tool boundary (proxy, tool approval, push broker).
- **R18.** A sandbox MUST fail closed. If credentials or capabilities cannot
  be served, the run MUST stop and not proceed unprotected.

### 4.6 Structured work and records

- **R19.** An agent step MUST return output validated against a schema the
  driver supplies, before the driver continues.
- **R20.** The platform MUST support human gates: a recorded human decision
  before work continues.
- **R21.** The platform MUST keep a command log, turn signals and a saved run
  record, and MUST support an audited restart. After a disconnect the driver
  MUST be able to ask for the record before acting.

### 4.6A MITM proxy and traffic policy

All agent network traffic passes through a Crux proxy that intercepts TLS, so
the platform, and not the agent, decides what is allowed. This is the main
enforcement point behind R14 and R17.

- **R43.** The platform MUST intercept agent traffic by TLS interception
  (CA-signed per host, SNI-aware, with trust handled for GitHub Enterprise) and
  MUST apply policy to each request, not only to each connection.
- **R44.** Request policy MUST be deny by default. Unknown method and path
  combinations on an inspected host are refused. The policy is keyed on method
  and path, GraphQL operation name and the agent's permission mode (R14), with
  capability grants as an explicit exception.
- **R45.** GraphQL MUST be inspected by mutation, for GitHub and Linear, so an
  agent cannot reach a write the REST rules deny. An unknown mutation MUST
  NOT be permitted.
- **R46.** The proxy MUST know which agent each connection belongs to (process
  and uid identity) and MUST apply that agent's repo scope, repo pause,
  auto-merge setting and per-repo autonomy level.
- **R47.** Write surfaces MUST be enforced: writes to issues, PRs, reviews,
  comments and merges are limited to what the lane may do, with write counters
  and a guard on lane writes (`write_surface_enforce`, `lane_write_guard`,
  `write_counters`).
- **R48.** Outbound content MUST be checked before it leaves: prose rules,
  slash commands, commit trailers and sign-off (DCO), and a check that a push
  targets an allowed repo and PR.
- **R49.** The proxy MUST carry inference traffic as well: model routing,
  authentication injection, budget, context window, refusal and resilience
  handling, usage accounting, and translation between provider wire formats
  (for example Anthropic and Copilot), without exposing the key to the agent.
- **R50.** Every refusal MUST say why in terms the agent can act on
  (`denial_message`), and every violation and tunnelled egress MUST be written
  to the audit record (R26).
- **R51.** Egress MUST be redirected to the proxy and plain, non-intercepted
  forwarding MUST be guarded, so an agent cannot go around it (R28).
- **R52.** The policy MUST be extensible to other forges (GitLab, Gitea,
  Forgejo) and trackers without changing the deny-by-default posture.

### 4.7 Health and observation

- **R22.** Supervision MUST be a reconciler that observes the truth (the
  terminal pane, the credential source, production evidence) and not only a
  process check, and MUST classify a pane as working, idle, login required or
  failed (`watchdog`, `paneclass`).
- **R23.** A second-model trajectory review MUST be possible: read a running
  agent's recent transcript and judge whether its actions still serve its
  assignment (`trajectory`).
- **R24.** Each agent's memory and CPU MUST be bounded, so one heavy run hits
  its own limit and not the whole host (`agentlimits`).

### 4.8 Inference

- **R25.** The platform MUST route and authenticate inference per agent
  across gateways (LiteLLM, watsonx with IAM token exchange, OpenRouter,
  direct provider CLIs), and MUST track the current failing precondition per
  gateway (DNS, connect, 5xx, auth, budget) (`inference`, `inferencehealth`).

### 4.9 Security and audit

- **R26.** Every action MUST be written to an append-only, tamper-evident
  record (sequence number, previous hash, own hash) (`audit`).
- **R27.** External writes MUST be recorded before and after they happen, so a
  crash or retry can tell what actually took place (`effectledger`).
- **R28.** Egress MUST be controllable: forced egress with an exempt mark for
  the host's own traffic, and chaining through a corporate forward proxy
  (`egressmark`, `upstreamproxy`).
- **R29.** The platform MUST check the containment it assumes (no new
  privileges, dropped capabilities, seccomp, read-only root) and report gaps,
  and MUST lint generated pod specs (`posture`, `podlint`).
- **R30.** Secrets collected at runtime MUST be encrypted at rest behind one
  provider interface, and shared credential files MUST be replaced safely in
  directories other users can write (`keystore`, `sharedfile`).
- **R31.** Git identity MUST be scoped per lane (`gitidentity`).
- **R32.** The platform MUST observe session taint (which coarse labels a
  session has seen) and keep an authorization decision point seam, at least
  in shadow mode (`sessiontaint`, `authz`).
- **R33.** Agent-authored issue and comment content MUST be validated for
  shape before it leaves the host (`issueshape`).

### 4.10 Extension points

- **R34.** Skills MUST be named, versioned and shareable, with a bring-your-own
  agent contract (`skillreg`, `agentsmd`).
- **R35.** The platform MUST expose a read-only, task-scoped tool surface to
  contributor agents (`taskmcp`) and support typed-decision tools and advisor
  hooks installed into the agent CLI (`jev`, `advisorhook`).
- **R36.** Agent text output MUST be parseable into typed items (tables,
  lists, issue-create commands) (`agentparse`).

### 4.11 Surfaces

- **R53.** The platform MUST supply the agent-side surface a contributor agent
  needs when it works for a hive through the ClankeR relay: the task-scoped,
  read-only tool surface, credential-free sandboxing, and durable work
  delivery (R16, R17, R35, R38). Relay policy stays in Hive: claims and holds,
  the `clanker-requested` labeling, and reporter-trust rules. The platform MUST
  NOT require Hive to move that policy into it, and MUST NOT change it.

- **R37.** The runtime MUST be reachable three ways with the same semantics: a
  Go interface (`crux.Runtime`), the `crux` command (run, ps, logs, kick,
  stop, serve) and an HTTP+JSON API with a live event stream (`api`, `serve`,
  `cli`).
- **R38.** Durable, forge-neutral events and work lanes MUST survive restarts
  with claimable delivery and fenced receipts (`lanes`).
- **R39.** Operators without a shell on the host MUST be able to read the
  runtime's logs through a fixed, bounded, filtered interface (`logread`).
- **R40.** The runtime MUST emit OpenTelemetry spans and kick metrics.

### 4.12 Completeness

- **R41.** A candidate MUST supply, before review, an inventory of every Crux
  package (`agent`, `agentlimits`, `agentmode`, `agentparse`, `agentsmd`,
  `agentstep`, `api`, `audit`, `authz`, `checkout`, `cli`, `cmdlog`, `config`,
  `defs`, `effectledger`, `egressmark`, `gate`, `gates`, `gitidentity`,
  `hivecap`, `inference`, `inferencehealth`, `issueshape`, `jev`,
  `jsonextract`, `keystore`, `kubejob`, `lanes`, `logread`, `outputschema`,
  `paneclass`, `podlint`, `posture`, `proxy` (every policy file), `pushbroker`, `runs`,
  `runstate`, `runtime`, `sandbox`, `serve`, `sessiontaint`, `sharedfile`,
  `signals`, `skillreg`, `taskmcp`, `telemetry`, `toolapprove`,
  `trajectory`, `upstreamproxy`, `watchdog`, and the backends `claude`,
  `cline`, `openrouter`, `watsonx`) marked provided, replaced, or not needed,
  with a reason a Hive maintainer accepts. A package left unmarked is unmet.
- **R42.** Anything Hive relies on that is missing from this list is still
  bound by this contract once found. Finding it later does not release the
  candidate, and the list is amended by section 9.

### 4.13 Should have

- **S1.** Log scrubbing of secrets from archived logs (`logscrub`).
- **S3.** A callback contract for scoped tokens and credentials served by the
  host.
- **S4.** Support for additional agent CLIs beyond the current set.

## 5. Layering

Hive reaches everything below it through `crux.Runtime` and nothing else.

- Hive calls `crux.Runtime` (definitions, lifecycle, observer, kicker).
- Crux launches agents through pluk and owns pluk's run and log directories
  and its session logs.
- Rationguard and promptargs are separate extracted repos. Hive does not
  import them.

Known exception: Hive's dashboard still reads pluk JSONL logs directly (for
example the inception watcher and `hive-panes`). That is accepted for now. The
target is for those reads to move behind the Crux observer, so that Hive
depends on the runtime alone and a candidate only has to supply the same
observer. Until then a candidate MUST also supply an equivalent log feed.

## 6. Acceptance test

Run one quality kick end to end on the candidate, in a real repository, and
attach the logs. It passes only when:

1. the run starts with no history from the previous run (R1, R2);
2. a real CLI agent does the work, driven through its terminal and not only an
   inference endpoint (R10);
3. the agent holds no credentials at any point (R17);
4. the output is schema-validated (R19);
5. the run record can be replayed after a disconnect (R21).
6. the audit record shows each action with its hash chain intact (R26).

## 7. Pilot and continuity

- **Pilot.** The preferred way to show conformance is a pilot: the candidate
  runs one agent through the acceptance test (section 6) alongside Crux, in a
  real repository, with logs attached. A pilot does not change what runs in
  production.
- **Result.** A pilot that meets every MUST is a basis to discuss adoption. A
  pilot that does not is recorded against the requirements it missed.
- **Interface.** Hive depends on `crux.Runtime` only (section 5). A candidate
  is adopted behind that interface, or not at all.
- **Continuity.** Crux stays available under hivecommons while this contract is
  in force. A community that adopted Hive on Crux can keep running on it, and
  any move happens in the open, with its evidence, and not by default.

## 8. Evidence and review

- The candidate's author fills in a table of R1 to R53 with a link per row.
- A Hive maintainer reviews each link and marks it met or unmet in the
  proposal. Unmet rows are listed in the decision.
- The evidence and the decision are kept with the proposal.

## 9. Changing this contract

- Changes are made by pull request to this file, reviewed by Hive Commons
  maintainers.
- A change that removes or weakens a MUST needs a written reason and the
  community's agreement, because adoption was built on these behaviors.
- Additions are welcome. A new MUST needs a Crux behavior that already exists
  and is relied on.
- The version number at the top changes with every merged change.

## 10. Sources

- Delivery path: `agent/manager_kick.go` in this repository.
- Agent definition: `AGENT-DEFINITION.md` in
  [hivecommons/hive](https://github.com/hivecommons/hive).
- Design record: `src/docs/design/crux.md` in hivecommons/hive.
- Module overview: [`MODULE.md`](MODULE.md).
