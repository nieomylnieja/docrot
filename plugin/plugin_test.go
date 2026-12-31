package plugin_test

import (
	"path/filepath"
	"testing"

	"github.com/golangci/plugin-module-register/register"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"

	_ "github.com/nieomylnieja/docrot/plugin" // Registers the plugin under test.
)

func TestPluginAppliesSettings(t *testing.T) {
	testdata, err := filepath.Abs("../linter/testdata")
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name     string
		settings map[string]any
		fixture  string
	}{
		{
			name:     "references checked",
			settings: map[string]any{"no-check-urls": true},
			fixture:  "sample",
		},
		{
			name:     "references disabled",
			settings: map[string]any{"no-check-urls": true, "no-check-references": true},
			fixture:  "referencesdisabled",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			analyzer := buildAnalyzer(t, tt.settings)
			if got := analyzer.Flags.Lookup("no-check-urls").Value.String(); got != "true" {
				t.Errorf("no-check-urls = %s, want true", got)
			}
			analysistest.Run(t, testdata, analyzer, tt.fixture)
		})
	}
}

func TestPluginWithoutSettingsKeepsDefaults(t *testing.T) {
	analyzer := buildAnalyzer(t, nil)
	for _, name := range []string{"no-check-urls", "no-check-references"} {
		if got := analyzer.Flags.Lookup(name).Value.String(); got != "false" {
			t.Errorf("%s = %s, want false", name, got)
		}
	}
}

func TestPluginRejectsUnknownSettings(t *testing.T) {
	build, err := register.GetPlugin("docrot")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := build(map[string]any{"no-check-url": true}); err == nil {
		t.Error("misspelled setting was accepted")
	}
}

func buildAnalyzer(t *testing.T, settings any) *analysis.Analyzer {
	t.Helper()
	build, err := register.GetPlugin("docrot")
	if err != nil {
		t.Fatal(err)
	}
	plugin, err := build(settings)
	if err != nil {
		t.Fatal(err)
	}
	if got := plugin.GetLoadMode(); got != register.LoadModeTypesInfo {
		t.Errorf("load mode = %q, want %q", got, register.LoadModeTypesInfo)
	}
	analyzers, err := plugin.BuildAnalyzers()
	if err != nil {
		t.Fatal(err)
	}
	if len(analyzers) != 1 {
		t.Fatalf("plugin built %d analyzers, want 1", len(analyzers))
	}
	return analyzers[0]
}
