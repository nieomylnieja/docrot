// Package plugin registers docrot with the golangci-lint module plugin system.
//
// Import it for its side effect. Use the linter package to run the analyzer directly.
package plugin

import (
	"fmt"
	"strconv"

	"github.com/golangci/plugin-module-register/register"
	"golang.org/x/tools/go/analysis"

	"github.com/nieomylnieja/docrot/linter"
)

//nolint:gochecknoinits // golangci-lint finds module plugins through registration at import time.
func init() {
	register.Plugin("docrot", newPlugin)
}

// The setting names match the command's flags.
type settings struct {
	NoCheckURLs       bool `json:"no-check-urls"`
	NoCheckReferences bool `json:"no-check-references"`
}

type plugin struct {
	settings settings
}

func newPlugin(raw any) (register.LinterPlugin, error) {
	decoded, err := register.DecodeSettings[settings](raw)
	if err != nil {
		return nil, fmt.Errorf("docrot settings: %w", err)
	}
	return &plugin{settings: decoded}, nil
}

// BuildAnalyzers returns the docrot analyzer configured with the plugin settings.
func (p *plugin) BuildAnalyzers() ([]*analysis.Analyzer, error) {
	analyzer := linter.New()
	for name, value := range map[string]bool{
		"no-check-urls":       p.settings.NoCheckURLs,
		"no-check-references": p.settings.NoCheckReferences,
	} {
		if err := analyzer.Flags.Set(name, strconv.FormatBool(value)); err != nil {
			return nil, fmt.Errorf("set %s: %w", name, err)
		}
	}
	return []*analysis.Analyzer{analyzer}, nil
}

// GetLoadMode requests type information, which symbol checks need.
func (p *plugin) GetLoadMode() string {
	return register.LoadModeTypesInfo
}
