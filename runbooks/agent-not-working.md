# Runbook: `crux serve` is unhealthy or an agent is not doing work

Use this when `GET /v1/health` fails or reports a problem, `crux ps` shows an
agent that is not making progress, or a harness reports
`hive_callback_unavailable`. For a bad release, use `release-rollback.md`.
For metrics that help locate impact, see [OpenTelemetry signals](signals.md).

Clients below reach the server with `--server ADDR` or `CRUX_SERVER`
(`unix:///path`, a socket path, or `host:port`). Add `--token`/`CRUX_TOKEN`
for a TCP listener.

## 1. Is the server up?

```sh
crux --server "$CRUX_SERVER" ps
curl --unix-socket "$CRUX_SOCKET" http://localhost/v1/health
```

`/v1/health` returns `version`, `agents`, `started_at` and `uptime_seconds`,
plus `background` (the in-process loops the server runs) and `hive_callback`
when configured, and `tmux` (where tmux resolves on PATH). When tmux cannot be
found the endpoint answers 503 with `error` and `code` set, so a failing
health check can mean agents cannot start.

| Observation | Meaning | Action |
| --- | --- | --- |
| Connection refused / no socket | `crux serve` is not running | Restart it; check its stderr for a config load error (`crux: ...`) |
| `uptime_seconds` keeps resetting | The supervisor is restart-looping the server | Read the server's stderr; fix the config it reports; do not just keep restarting |
| `agents` lower than expected | The `--config` file defines fewer agents than you think | Check the file and `CRUX_SOCKET`: you may be talking to a different server |
| `background` missing or empty on a server meant to run it | The credential and session refresh loops (`StartAgentTokenRefresh`, `StartCredentialWatchdog`, `StartCopilotSessionRefresh`, `StartTranscriptActivityRefresh`) are not running, so agent credentials will not be refreshed | The host embedding the server must set `Server.Background`; do not treat a 200 from `/v1/health` as proof they are running |
| `/v1/health` returns 503 with an `error` starting with `tmux not found on PATH:` and an empty `tmux` field | tmux is missing from the server's PATH, so no agent can start | Install tmux or fix the PATH the server runs with, then restart it |
| 401 / 403 | Missing or wrong bearer token | Pass the token the server was started with |

## 2. Is the hive callback reachable?

Only when the server was started with `--hive-callback` (or the callback
socket env var). `/v1/health` then carries a `hive_callback` object.

- `reachable: false`: calls that need hive **fail closed** during the outage;
  `failed_calls` counts them. `last_error` and `since` say what and when.
- Fix the hive side or the socket path/token, not the agents. Once hive
  answers, `reachable` returns to true and `last_success` moves.

## 3. Why is one agent not working?

```sh
crux --server "$CRUX_SERVER" ps
crux --server "$CRUX_SERVER" logs NAME
```

The watchdog classifies each agent pane. `crux ps` does not print the pane
class, the busy condition or the start failure class. It shows name, id,
state, backend, model, uptime, last kick and restart count (`--json` adds
paused and started_at). Read the pane class from the server log line
`watchdog: liveness transition` (`agent`, `from`, `to`, `reason`) or from the
published watchdog condition events. `unknown` is "cannot tell yet": it
never restarts and never reports healthy.

The busy condition (`busy_condition`) and start failure class
(`start_failure_class`) are fields of `GET /v1/agents/NAME` on the server.
`GET /v1/agents/NAME/supervision` returns the full `start_failure` state.
A state of `failed` in `crux ps` can mean the agent is blocked from
relaunching (see "Agent blocked after failed starts" below).

| Pane class | Meaning | Action |
| --- | --- | --- |
| `ready` | CLI at its ready prompt | Agent is fine; check whether it is paused or busy |
| `auth-required` | Login or credential screen | Re-authenticate the backend. Restarting does not help and is deliberately not done |
| `shell-prompt` | The CLI exited; the pane is a bare shell | Restart the agent; if it repeats, read `logs` for the crash |
| `stuck-overlay` | A modal (onboarding, update prompt) sat unanswered | Dismiss it in the pane, or restart |
| `no-output` | Pane silent past the threshold | Restart; if it repeats, suspect the backend or network |
| `no-session` | The tmux session is gone | Restart the agent |

### Agent blocked after failed starts

A start that fails is classified into one of six classes. After 3
consecutive failures of the same class the agent is marked blocked and the
tick no longer relaunches it. A `kick` to it is refused with
`it is blocked after repeated failed starts: <reason> (N consecutive failed starts)`.

| Start failure class | Meaning | Action |
| --- | --- | --- |
| `login-required` | The CLI is up but has no interactive session (a `/login` or device-code prompt) | Authenticate the backend as a human, then restart |
| `credential-rejected` | A credential was presented and refused (invalid or expired key, 401) | Replace the credential, then restart |
| `credential-missing` | No credential is configured | Configure one, then restart |
| `backend-mismatch` | `backend` and `launch_cmd` disagree, so the readiness probe watches for a prompt the launched binary never prints | Make them agree in the definition, then restart |
| `binary-missing` | The backend's CLI is not on PATH | Install it or fix the server's PATH, then restart |
| `no-output` | No readiness marker and no diagnosis: not known why it did not start | Read `logs NAME`, then restart |

Relaunch attempts are paced by a backoff ladder of 1m, 5m, 15m, 30m (capped
at 30m), applied from the first failure. Tune it with
`HIVE_START_FAILURE_BACKOFF_LADDER` (comma-separated positive Go durations,
for example `30s,2m,10m`) and the block threshold with
`HIVE_START_FAILURE_BLOCK_THRESHOLD` (default 3) on the deployment.

To clear it, fix the named cause, then `stop` and `run` the agent. A manual
restart clears the backoff; waiting does not unblock an agent the automatic
loop has given up on.

`watchdog.mode` is `off`, `observe` or `heal`. Only `heal` restarts or
pauses; `observe` raises conditions and alerts only. If a restart loop is
making things worse, set `HIVE_WATCHDOG_PAUSE=1` (also `true`, `yes`, `on`)
on the deployment: heal drops to observe at the next config resolve, with no
redeploy. It can only reduce authority and never turns the watchdog on.

### Nudge or restart one agent

```sh
crux --server "$CRUX_SERVER" logs -n 200 NAME   # -f follows the ring buffer
crux --server "$CRUX_SERVER" kick NAME "message"
crux --server "$CRUX_SERVER" stop NAME
crux --server "$CRUX_SERVER" run -detach NAME
```

`kick` sends a message to an agent that is up but idle; `-` reads the message
from stdin. "Restart the agent" in the table above is `stop` then `run`;
`run` also takes a definition file path instead of a name. `-f` on `logs` is
only available with `--server`.

## 4. Stop an agent that is doing harm

```sh
crux --server "$CRUX_SERVER" stop NAME
```

Do not clear a pause or breaker you did not set: a pause that is still
attributed to the fleet breaker is released only by releasing the breaker.

## 5. Verify recovery

- `/v1/health` answers and `uptime_seconds` grows across two checks.
- `crux ps` shows the agent running and not paused, and the latest
  `watchdog: liveness transition` log line for it has `to=ready`.
- With a hive callback, `hive_callback.reachable` is true.

If users were affected, write the postmortem with
`runbooks/postmortem-template.md`.
