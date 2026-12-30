package client

import (
	"bytes"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"runtime/debug"
	"strings"
	"testing"

	"github.com/hivecommons/crux"
	"github.com/hivecommons/crux/config"
)

// failingRuntime is a Runtime whose server answers every route with a 500,
// with its Logger captured.
func failingRuntime(t *testing.T) (*Runtime, *bytes.Buffer) {
	t.Helper()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, `{"error":"boom"}`, http.StatusInternalServerError)
	}))
	t.Cleanup(ts.Close)
	rt, err := New(ts.URL, testToken)
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	rt.Logger = slog.New(slog.NewTextHandler(&buf, nil))
	return rt, &buf
}

// A failed write or read that has no error return is logged as dropped and
// answers its zero value (crux#595).
func TestDroppedWritesAreLogged(t *testing.T) {
	rt, buf := failingRuntime(t)
	rt.AddAgent("a", config.AgentConfig{})
	rt.SeedTurnLoss("a", crux.TurnLoss{})
	if h := rt.OmpAgentHomes(); h != nil {
		t.Fatalf("OmpAgentHomes on a failing server = %v, want nil", h)
	}
	for _, m := range []string{"AddAgent", "SeedTurnLoss", "OmpAgentHomes"} {
		if !strings.Contains(buf.String(), "crux client: "+m+" dropped") {
			t.Errorf("no dropped log for %s in %q", m, buf.String())
		}
	}
}

// knownVersion maps the "no version" markers to "" and passes a real one
// through; moduleVersionFrom finds this module as the main module, as a
// dependency (preferring a replacement's version) or not at all (crux#595).
func TestModuleVersionForms(t *testing.T) {
	for in, want := range map[string]string{"": "", "(devel)": "", "v1.2.3": "v1.2.3"} {
		if got := knownVersion(in); got != want {
			t.Errorf("knownVersion(%q) = %q, want %q", in, got, want)
		}
	}
	cases := []struct {
		name string
		info debug.BuildInfo
		want string
	}{
		{"main", debug.BuildInfo{Main: debug.Module{Path: modulePath, Version: "v1.0.0"}}, "v1.0.0"},
		{"main devel", debug.BuildInfo{Main: debug.Module{Path: modulePath, Version: "(devel)"}}, ""},
		{"dep", debug.BuildInfo{Main: debug.Module{Path: "host"}, Deps: []*debug.Module{
			{Path: "other", Version: "v9"}, {Path: modulePath, Version: "v2.0.0"}}}, "v2.0.0"},
		{"replaced dep", debug.BuildInfo{Main: debug.Module{Path: "host"}, Deps: []*debug.Module{
			{Path: modulePath, Version: "v2.0.0", Replace: &debug.Module{Version: "v3.0.0"}}}}, "v3.0.0"},
		{"locally replaced dep", debug.BuildInfo{Main: debug.Module{Path: "host"}, Deps: []*debug.Module{
			{Path: modulePath, Version: "v2.0.0", Replace: &debug.Module{}}}}, ""},
		{"absent", debug.BuildInfo{Main: debug.Module{Path: "host"}}, ""},
	}
	for _, tc := range cases {
		if got := moduleVersionFrom(&tc.info); got != tc.want {
			t.Errorf("%s: moduleVersionFrom = %q, want %q", tc.name, got, tc.want)
		}
	}
}
