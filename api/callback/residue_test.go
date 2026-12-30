package callback

import (
	"context"
	"errors"
	"fmt"
	"net"
	"path/filepath"
	"strings"
	"testing"
)

// The redacting GoString forms keep %#v from printing a credential (crux#595).
func TestGoStringRedacts(t *testing.T) {
	for _, v := range []fmt.GoStringer{
		MintTokenResponse{Token: testToken},
		LinearCredential{AccessToken: testLinearTok, APIKey: testLinearKey},
		AgentMintResponse{Token: testToken},
		BobCredential{APIKey: testToken},
	} {
		got := fmt.Sprintf("%#v", v)
		if strings.Contains(got, testToken) || strings.Contains(got, testLinearTok) || strings.Contains(got, testLinearKey) || got != fmt.Sprint(v) {
			t.Fatalf("%%#v of %T = %q, want the redacted String form", v, got)
		}
	}
}

// Policy, repo auto-merge, set-route and inference-activity routes surface a
// failing capability as ErrUnavailable and answer when it succeeds (crux#595).
func TestPolicyAndInferenceRoutesFailAndActivity(t *testing.T) {
	caps := &fakeCaps{}
	c, _ := serveUnix(t, NewServer(caps, ""), "")
	ctx := context.Background()
	got, err := c.InferenceActivity(ctx)
	if err != nil || got == nil {
		t.Fatalf("InferenceActivity = %v, %v", got, err)
	}
	caps.mu.Lock()
	caps.fail = errors.New("hive down")
	caps.mu.Unlock()
	if _, err := c.InferenceActivity(ctx); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("failing InferenceActivity = %v, want ErrUnavailable", err)
	}
	if _, err := c.Policy(ctx); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("failing Policy = %v, want ErrUnavailable", err)
	}
	if _, err := c.RepoAutoMergeEnabled(ctx, "o/r"); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("failing RepoAutoMergeEnabled = %v, want ErrUnavailable", err)
	}
	if err := c.SetInferenceRoute(ctx, "a", InferenceRoute{Backend: "b"}); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("failing SetInferenceRoute = %v, want ErrUnavailable", err)
	}
}

// Listen refuses a socket another endpoint already serves and a TCP address
// that cannot be bound, leaving no listener behind (crux#595).
func TestListenRefusesLiveSocketAndBusyTCP(t *testing.T) {
	sock := filepath.Join(shortSocketDir(t), SocketName)
	first, err := Listen(ListenConfig{Socket: sock})
	if err != nil {
		t.Fatal(err)
	}
	defer first.Close()
	if _, err := Listen(ListenConfig{Socket: sock}); err == nil || !strings.Contains(err.Error(), "already listening") {
		t.Fatalf("second Listen = %v, want already listening", err)
	}

	busy, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer busy.Close()
	sock2 := filepath.Join(shortSocketDir(t), SocketName)
	if _, err := Listen(ListenConfig{Socket: sock2, Listen: busy.Addr().String(), Token: "t"}); err == nil || !strings.Contains(err.Error(), "listen ") {
		t.Fatalf("Listen on busy TCP = %v, want a listen error", err)
	}
}
