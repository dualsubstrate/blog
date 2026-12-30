package servectl

import (
	"errors"
	"net"
	"os"
	"slices"
	"testing"
)

func TestBelongsTo(t *testing.T) {
	const root = "/work/dss/blog"
	tests := []struct {
		name, command, cwd string
		want               bool
	}{
		{"works in the repository", "hugo server", root, true},
		{"works in a folder inside it", "carousel-save", root + "/cmd", true},
		{"names a config inside it", "content-pipelines-mcp --config " + root + "/content-pipelines-mcp.yaml", "/work/mcp", true},
		{"belongs to the other site", "content-pipelines-mcp --config /work/be/site/content-pipelines-mcp.yaml", "/work/mcp", false},
		{"sits in a sibling with a longer name", "hugo server", root + "--preview", false},
		{"cannot be read", "", "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := belongsTo(root, tt.command, tt.cwd); got != tt.want {
				t.Fatalf("belongsTo = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestFreePort_leavesAnotherFoldersListener(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = listener.Close() }()

	// This test process is the listener, so stopping it would end the test run.
	others, err := freePort("/nowhere/dss-blog", listener.Addr().(*net.TCPAddr).Port)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(others, os.Getpid()) {
		t.Fatalf("others = %v, want this process %d", others, os.Getpid())
	}
}

func TestMCPEnv_dropsTheOtherSitesValues(t *testing.T) {
	base := []string{"HOME=/home/x", "PIPELINES_API_TOKEN=other", "PIPELINES_BIN=/bin/pipelines", "PIPELINES_API_URL=http://elsewhere"}
	want := []string{"HOME=/home/x", "PIPELINES_API_URL=" + pipelinesProxyURL, "PIPELINES_API_TOKEN=dss"}
	if got := mcpEnv(base, "dss"); !slices.Equal(got, want) {
		t.Fatalf("mcpEnv = %v, want %v", got, want)
	}
	if base[1] != "PIPELINES_API_TOKEN=other" {
		t.Fatal("mcpEnv changed its input")
	}
}

func TestDSSKey(t *testing.T) {
	missing := errors.New("not found")
	if _, err := dssKey(func(string, string) (string, error) { return "", missing }); !errors.Is(err, missing) {
		t.Fatalf("err = %v, want the keychain's error", err)
	}
	if _, err := dssKey(func(string, string) (string, error) { return " ", nil }); err == nil {
		t.Fatal("an empty key was accepted")
	}
	got, err := dssKey(func(service, account string) (string, error) { return service + "/" + account, nil })
	if err != nil || got != "content-pipelines-mcp/DSS_PIPELINES_API_TOKEN" {
		t.Fatalf("dssKey = %q, %v", got, err)
	}
}
