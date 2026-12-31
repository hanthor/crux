package runtime

import (
	"io"
	"log/slog"
	"testing"

	"github.com/hivecommons/crux/watchdog"
)

func quietLogger() *slog.Logger { return slog.New(slog.NewTextHandler(io.Discard, nil)) }

func TestSourceFleetQueuedWorkRefs(t *testing.T) {
	refs, hiveWide := sourceFleet{}.QueuedWorkRefs("any")
	if refs != nil || !hiveWide {
		t.Fatalf("no hook: got %v, %v; want nil, true", refs, hiveWide)
	}
	want := []watchdog.QueuedRef{{}}
	f := sourceFleet{hooks: WatchdogHooks{QueuedRefs: func() []watchdog.QueuedRef { return want }}}
	refs, hiveWide = f.QueuedWorkRefs("any")
	if len(refs) != 1 || !hiveWide {
		t.Fatalf("hook: got %v, %v; want the hook's refs, true", refs, hiveWide)
	}
}
