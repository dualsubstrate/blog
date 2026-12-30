package servectl

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/zalando/go-keyring"
)

const (
	keyringService = "content-pipelines-mcp"
	// The pipelines key decides whose essays open, so DSS has its own entry.
	dssKeyAccount = "DSS_PIPELINES_API_TOKEN"

	pipelinesProxyURL = "http://127.0.0.1:3860"
)

// RunContentPipelinesMCP starts content-pipelines-mcp with the DSS key, rebuilding it when its source changes.
func RunContentPipelinesMCP(root string, extraArgs []string) error {
	root, err := filepath.Abs(root)
	if err != nil {
		return fmt.Errorf("root: %w", err)
	}
	mcp := filepath.Join(root, "providers", "content-pipelines-mcp")
	cfg := filepath.Join(root, "content-pipelines-mcp.yaml")

	if _, err := os.Stat(mcp); err != nil {
		return fmt.Errorf("providers/content-pipelines-mcp missing; run link-providers")
	}
	if _, err := os.Stat(cfg); err != nil {
		return fmt.Errorf("content-pipelines-mcp.yaml missing")
	}

	token, err := dssKey(keyring.Get)
	if err != nil {
		return err
	}

	which := exec.Command("go", "tool", "-n", "wgo")
	which.Dir = root
	wgo, err := which.Output()
	if err != nil {
		return fmt.Errorf("find wgo: %w", err)
	}

	args := []string{
		"-file", ".go", "-file", ".html", "-file", ".css",
		"go", "run", "./cmd/content-pipelines-mcp",
		"--config", cfg,
	}
	args = append(args, extraArgs...)

	cmd := exec.Command(strings.TrimSpace(string(wgo)), args...)
	// wgo watches its working directory, so it runs in the MCP module and not in the whole site.
	cmd.Dir = mcp
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Env = mcpEnv(os.Environ(), token)
	return cmd.Run()
}

func dssKey(get func(service, account string) (string, error)) (string, error) {
	token, err := get(keyringService, dssKeyAccount)
	if err != nil {
		return "", fmt.Errorf("DSS key (keychain service %s, account %s): %w", keyringService, dssKeyAccount, err)
	}
	if token = strings.TrimSpace(token); token == "" {
		return "", errors.New("the DSS key in the keychain is empty")
	}
	return token, nil
}

// mcpEnv points the screens at pipelines-proxy with the DSS key. Any PIPELINES_ value already
// in the shell belongs to the Behaviour Engineering site, so it is dropped.
func mcpEnv(base []string, token string) []string {
	env := slices.DeleteFunc(slices.Clone(base), func(entry string) bool {
		return strings.HasPrefix(entry, "PIPELINES_")
	})
	return append(env, "PIPELINES_API_URL="+pipelinesProxyURL, "PIPELINES_API_TOKEN="+token)
}
