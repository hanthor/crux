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
is a defect in one of them and is fixed by change request (section 8), not by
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

### 4.7 Should have

- **S1.** Observation: stall watchdog, trajectory, log scrubbing.
- **S2.** Durable work lanes with claimable delivery and fenced receipts.
- **S3.** A callback contract for scoped tokens and credentials served by the
  host.
- **S4.** OpenTelemetry spans and metrics.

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

## 7. Evidence and review

- The candidate's author fills in a table of R1 to R21 with a link per row.
- A Hive maintainer reviews each link and marks it met or unmet in the
  proposal. Unmet rows are listed in the decision.
- The evidence and the decision are kept with the proposal.

## 8. Changing this contract

- Changes are made by pull request to this file, reviewed by Hive Commons
  maintainers.
- A change that removes or weakens a MUST needs a written reason and the
  community's agreement, because adoption was built on these behaviors.
- Additions are welcome. A new MUST needs a Crux behavior that already exists
  and is relied on.
- The version number at the top changes with every merged change.

## 9. Sources

- Delivery path: `agent/manager_kick.go` in this repository.
- Agent definition: `AGENT-DEFINITION.md` in
  [hivecommons/hive](https://github.com/hivecommons/hive).
- Design record: `src/docs/design/crux.md` in hivecommons/hive.
- Module overview: [`MODULE.md`](MODULE.md).
