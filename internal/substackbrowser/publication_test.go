package substackbrowser

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// This repository started as a copy of the Behaviour Engineering site, so its settings must not
// send a DSS post to that site's publications.
func TestCommittedConfigs_targetOnlyDSS(t *testing.T) {
	for _, name := range []string{
		"SUBSTACK_PUBLICATION_SUBDOMAIN", "SUBSTACK_POST_EDITOR_URL",
		"SUBSTACK_WRITER_HOME_URL_OVERRIDE", "SUBSTACK_NEW_ARTICLE_DIRECT_URL",
	} {
		t.Setenv(name, "")
	}
	root := filepath.Join("..", "..")
	base := filepath.Join(root, "substack.json")
	tests := []struct {
		name, global, config, wantPub string
	}{
		{"main settings", "", base, "dualsubstrate"},
		{"English overlay", base, filepath.Join(root, "substack.overlay.en.json"), "dualsubstrate"},
		{"Spanish overlay has no publication yet", base, filepath.Join(root, "substack.overlay.es.json"), ""},
		{"example copied by sb-config-init", "", filepath.Join(root, "docs", "substack-html", "substack-config.example.json"), "dualsubstrate"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			raw, err := os.ReadFile(tt.config)
			require.NoError(t, err)
			assert.NotContains(t, strings.ToLower(string(raw)), "behaviorengineering")

			cfg, found, err := LoadLocalConfigWithGlobal(tt.global, tt.config)
			require.NoError(t, err)
			require.True(t, found)
			assert.Equal(t, tt.wantPub, cfg.Pub)
			assert.Empty(t, cfg.URL)
			assert.Empty(t, cfg.CommandCenterURL)
			assert.Empty(t, cfg.NewArticleURL)
		})
	}
}
