# Agent platform primitives Crux provides

This page lists what Crux provides to Hive today, so that any other agent
platform can be compared against it. The test for "is this platform a drop-in
for Crux" is whether it supplies these primitives, not whether it can run an
agent.

Hive sits one level above this list. The ACMM levels, the stage-label state
machine, the governor and drift detection are Hive's own logic and stay in
Hive. Crux records what happened and the driver decides what it means.

## Must have

Hive's behavior breaks without these.

| # | Primitive | What it means in Crux |
|---|---|---|
| 1 | Agent as a definition | A portable YAML definition: backend, model, role, `clearOnKick`. Context is cleared between kicks, so context stays with the project and not the agent. |
| 2 | Real CLI agents | Copilot, Claude, Codex, Gemini, Bob and others run as managed CLI sessions, not only as inference endpoints. Includes kick delivery, prompt templating and `AGENTS.md` injection. |
| 3 | Lifecycle supervision | Start, observe, nudge, stall and crash-loop recovery, stop. |
| 4 | Contained runs | Pinned worktree checkouts, a sandboxed command with a real exit code, a podman or Kubernetes Job backend. |
| 5 | Policy at the tool boundary | A MITM proxy, tool approval, and a push broker, so agents never hold credentials. |
| 6 | Schema-checked agent steps | The agent's JSON answer is validated against the driver's schema before the driver continues. |
| 7 | Human gates | A recorded human decision before work continues. |
| 8 | Records and replay | Command log, turn signals, a saved run record, an audited restart. After a disconnect the driver asks for the record before acting. |

## How each primitive behaves

The one-line table above hides the details that make Hive work. These are the
behaviors a replacement platform has to match, taken from the delivery path in
`agent/manager_kick.go` and the agent definition spec.

### Clearing context on every run

- `clear_on_kick` is on by default. Before each kick Crux sends `/clear` to the
  agent's CLI, so a run never starts from the last run's conversation.
- The order is fixed: drain the CLI's own persistent memory into draft
  knowledge entries, wipe that store, then send `/clear`, then type the prompt.
  The CLI's hidden memory is therefore reviewed, scoped and expiring instead of
  silently carrying over.
- A resume kick skips the clear, because it continues prior work (for example
  after CI finishes on a PR).
- Context lives with the project instead: the repository, its `AGENTS.md`, the
  issue and PR state, and the knowledge store. An agent that goes wrong has no
  history to build on, which is why a clean restart is the recovery path.

### Templated prompts

- Each agent names a `kick_template`. Crux fills it per kick with live values
  such as `${PR_LIST}` and `${ISSUE_LIST}`, and exports `HIVE_REPO` and
  `HIVE_REPOS` into the agent's environment so a template can say
  `gh ... --repo "$HIVE_REPO"`.
- The repo scope is added to the kick as prompt text only. It authorizes repos
  and does not clone them.
- `AGENTS.md` at the repo root (closest file wins for nested directories) and
  named skills (`## Skill: <name>` sections or `skills/<name>.md`) are turned
  into text that is prepended to the kick.
- Backend-specific suffixes are added at delivery, where the real backend is
  known. Weak inference-backend models get an action-forcing block so they run
  tools rather than reply with a plan; commercial CLIs do not.
- Large prompts are typed in chunks with the manager lock released between
  chunks, so a 350-PR kick does not freeze the rest of the runtime.

### Driving a real CLI

- Agents run in tmux sessions, one per agent. Crux sends keys, so it works with
  CLIs that have no API: it checks the prompt is ready, clears pending input,
  types the kick, and submits it. Text and Enter are always separate calls.
- Delivery is exclusive per pane. A second kick for the same agent is refused
  while one is still being typed, and a restart mid-send abandons the rest
  rather than typing into a pane that now belongs to another run.
- Each kick's scrollback is archived and cleared first, so every run has its own
  log.

### Agent definition

- Fields: `backend`, `model`, `role`, `mode` (`ADVISORY`, `ISSUES_ONLY`,
  `ISSUES_AND_PRS`, `ISSUES_PRS_MERGE`), `clear_on_kick`, `kick_template`,
  `stale_timeout`, `restart_strategy`, `launch_cmd`, `agent_spec` (bring your
  own agent), `channels` (what triggers it) and the ACMM `acmm_levels` it works
  at.
- `mode` is the permission ceiling: what the agent may do to issues, PRs and
  merges. The platform has to enforce it, not only describe it.

## Should have

- Observation: watchdog, trajectory, log scrubbing.
- Durable work lanes with claimable delivery and fenced receipts.
- A callback contract for scoped tokens and credentials the host serves.
- OpenTelemetry spans and metrics.

## How Hive uses Crux

Hive reaches everything below it through `crux.Runtime` and nothing else.

- Hive calls `crux.Runtime` (definitions, lifecycle, observer, kicker).
- Crux launches agents through pluk and owns pluk's run and log directories and its session logs.
- Rationguard and promptargs are separate extracted repos. Hive does not import them.

Known exception: Hive's dashboard still reads pluk JSONL logs directly (for
example the inception watcher and `hive-panes`). That is accepted for now. The
target is for those reads to move behind the Crux observer, so that Hive depends
on the runtime alone and a different platform only has to supply the same
observer.

## Parity test

Run one quality kick end to end on the platform under test. It passes when it:

1. clears context between kicks;
2. drives a real CLI agent, not only an inference endpoint;
3. holds no credentials inside the agent;
4. produces a record that can be replayed after a disconnect.

## Where this is defined

- [`MODULE.md`](MODULE.md): the packages and the public surface.
- Design record: `src/docs/design/crux.md` in [hivecommons/hive](https://github.com/hivecommons/hive).
- Integration guide: `src/docs/crux-integration-guide.md` in hivecommons/hive.
