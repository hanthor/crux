package sessionbackend

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestSelectDefaultsToTmux(t *testing.T) {
	t.Setenv(EnvVar, "")
	b, err := Select()
	if err != nil || b.Kind() != KindTmux {
		t.Fatalf("Select() = %v, %v; want tmux", b, err)
	}
	if _, err := New("bogus"); err == nil {
		t.Fatal("New(bogus) succeeded, want error")
	}
}

func TestEncodePasteGating(t *testing.T) {
	if got := encodePaste("hi", false); got != "hi" {
		t.Fatalf("unbracketed paste = %q, want plain (markers leak literally)", got)
	}
	got := encodePaste("a\x1b[201~b", true)
	if got != "\x1b[200~ab\x1b[201~" {
		t.Fatalf("bracketed paste = %q, want markers with embedded end stripped", got)
	}
}

// conformance is the contract both backends must pass (crux#209):
// spawn/capture/send/wait-idle/kill, incl. alt-screen output.
func conformance(t *testing.T, b Backend) {
	t.Helper()
	s, err := b.Spawn(SpawnOptions{ID: "conformance", Dir: t.TempDir(), Argv: []string{"sh", "-c",
		"printf 'hello-backend\\n'; read line; printf 'got:%s\\n' \"$line\"; sleep 30"}})
	if err != nil {
		t.Fatalf("Spawn: %v", err)
	}
	defer s.Kill()
	if s.ID() != "conformance" {
		t.Fatalf("ID = %q, want the caller's", s.ID())
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := s.WaitIdle(ctx, 300*time.Millisecond); err != nil {
		t.Fatalf("WaitIdle: %v", err)
	}
	out, err := s.Capture()
	if err != nil || !strings.Contains(out, "hello-backend") {
		t.Fatalf("Capture = %q, %v; want hello-backend", out, err)
	}
	if err := s.Send("ping"); err != nil {
		t.Fatalf("Send: %v", err)
	}
	if err := s.SendKeys("Enter"); err != nil {
		t.Fatalf("SendKeys: %v", err)
	}
	if err := s.WaitIdle(ctx, 300*time.Millisecond); err != nil {
		t.Fatalf("WaitIdle after send: %v", err)
	}
	out, _ = s.Capture()
	if !strings.Contains(out, "got:ping") {
		t.Fatalf("Capture after send = %q; want got:ping (paste markers must not leak)", out)
	}
	if err := s.Kill(); err != nil {
		t.Fatalf("Kill: %v", err)
	}
}

func TestTmuxConformance(t *testing.T) {
	conformance(t, NewTmux())
}

func TestLibghosttySelection(t *testing.T) {
	b, err := New("libghostty")
	if err != nil {
		// Default build: opt-in backend must refuse cleanly, not panic.
		if !strings.Contains(err.Error(), "libghostty") {
			t.Fatalf("New(libghostty) error = %v", err)
		}
		t.Skipf("libghostty not built in: %v", err)
	}
	conformance(t, b)
}

// defaults rejects an empty argv before any backend is consulted, and a
// backend Spawn surfaces the same refusal.
func TestSpawnArgvRequired(t *testing.T) {
	if err := (&SpawnOptions{}).defaults(); err == nil {
		t.Fatal("defaults accepted an empty argv, want an error")
	}
	if _, err := NewTmux().Spawn(SpawnOptions{}); err == nil {
		t.Fatal("Spawn({}) succeeded, want argv required")
	}
}

// A missing tmux binary is a Spawn error, not a panic.
func TestTmuxSpawnWithoutTmuxOnPath(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	if _, err := NewTmux().Spawn(SpawnOptions{Argv: []string{"sh"}}); err == nil {
		t.Fatal("Spawn without tmux on PATH succeeded, want an error")
	}
}

// new-session's own failure (here an impossible size) propagates instead
// of returning a session that was never created.
func TestTmuxSpawnNewSessionFailurePropagates(t *testing.T) {
	if _, err := NewTmux().Spawn(SpawnOptions{ID: "bad-size", Argv: []string{"sleep", "30"}, Cols: -1}); err == nil {
		t.Fatal("Spawn with an impossible size succeeded, want a new-session error")
	}
}

// A session the tmux server no longer holds: reads and pastes must error,
// never return a silent success.
func TestTmuxSessionDeadTargetErrors(t *testing.T) {
	s := &tmuxSession{backend: NewTmux(), id: "crux-sb-no-such-session"}
	if _, err := s.Capture(); err == nil {
		t.Fatal("Capture of a dead session succeeded, want an error")
	}
	if err := s.Send("x"); err == nil {
		t.Fatal("Send to a dead session succeeded, want an error")
	}
}

// WaitIdle on an already-cancelled context returns at once with the
// context's error rather than waiting out the idle window.
func TestTmuxWaitIdleCancelledContext(t *testing.T) {
	s, err := NewTmux().Spawn(SpawnOptions{ID: "waitidle-ctx", Argv: []string{"sleep", "30"}})
	if err != nil {
		t.Fatalf("Spawn: %v", err)
	}
	defer s.Kill()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := s.WaitIdle(ctx, time.Hour); !errors.Is(err, context.Canceled) {
		t.Fatalf("WaitIdle on a cancelled context = %v, want context.Canceled", err)
	}
}

// Send reports a failure to stage its paste buffer.
func TestTmuxSendWithoutWritableTempDir(t *testing.T) {
	t.Setenv("TMPDIR", filepath.Join(t.TempDir(), "missing"))
	s := &tmuxSession{backend: NewTmux(), id: "unused"}
	if err := s.Send("x"); err == nil {
		t.Fatal("Send without a writable TMPDIR succeeded, want an error")
	}
}
