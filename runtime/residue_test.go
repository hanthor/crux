package runtime_test

import (
	"bytes"
	"strings"
	"testing"
	"time"

	cruxruntime "github.com/hivecommons/crux/runtime"
)

// The runtime package re-exports process-level entry points of crux/agent
// and crux/cline. These tests pin the delegation (crux#595): each wrapper
// reaches its target and returns the target's own answer.

func TestRunClineTurnHelpExitsZero(t *testing.T) {
	var out, errb bytes.Buffer
	if code := cruxruntime.RunClineTurn([]string{"-h"}, &out, &errb); code != 0 {
		t.Fatalf("RunClineTurn -h = %d, want 0; stderr: %s", code, errb.String())
	}
}

func TestRunClaudeTurnArgErrors(t *testing.T) {
	var out, errb bytes.Buffer
	if code := cruxruntime.RunClaudeTurn([]string{"-h"}, &out, &errb); code != 0 {
		t.Fatalf("RunClaudeTurn -h = %d, want 0", code)
	}
	errb.Reset()
	if code := cruxruntime.RunClaudeTurn([]string{"--no-such-flag"}, &out, &errb); code != 2 {
		t.Fatalf("RunClaudeTurn bad flag = %d, want 2", code)
	}
	if !strings.Contains(errb.String(), "claude-turn") {
		t.Fatalf("stderr %q does not name the subcommand", errb.String())
	}
}

func TestNewSharedSessionPoolClient(t *testing.T) {
	for _, c := range [][3]string{{"", "h", "t"}, {"http://hub", "", "t"}, {"http://hub", "h", ""}} {
		if p, err := cruxruntime.NewSharedSessionPoolClient(c[0], c[1], c[2]); err == nil || p != nil {
			t.Fatalf("NewSharedSessionPoolClient(%q) = %v, %v; want an error", c, p, err)
		}
	}
	p, err := cruxruntime.NewSharedSessionPoolClient(" http://hub/ ", "hive", "tok")
	if err != nil || p == nil {
		t.Fatalf("valid arguments: %v, %v", p, err)
	}
}

func TestObserveCodeWorkTranscriptZeroSinceIsNil(t *testing.T) {
	if cw := cruxruntime.ObserveCodeWorkTranscript(strings.NewReader("{}\n"), t.TempDir(), time.Time{}, time.Now()); cw != nil {
		t.Fatalf("zero since must yield nil, got %+v", cw)
	}
}

func TestUserSessionsConstructorAndLogPath(t *testing.T) {
	if cruxruntime.NewUserSessions(quietLogger()) == nil {
		t.Fatal("NewUserSessions returned nil")
	}
	a, b := cruxruntime.UserSessionPlukLogPath("one"), cruxruntime.UserSessionPlukLogPath("two")
	if a == "" || a == b || !strings.HasSuffix(a, ".jsonl") {
		t.Fatalf("log paths %q, %q: want distinct non-empty .jsonl paths", a, b)
	}
}
