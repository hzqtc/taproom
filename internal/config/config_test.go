package config

import (
	"slices"
	"testing"

	"github.com/spf13/pflag"
)

func TestParseTOMLAndApply(t *testing.T) {
	toml := `
# Taproom configuration
theme = "dark" # inline comment
sort_column = 'Installs'
hide_columns = [
  "Tap",
  "Date", # trailing comma allowed
]
filters = ["Formulae", "Expl. Installed"]
hide-help = true
load_timer = false
`
	entries, err := parseTOML(toml)
	if err != nil {
		t.Fatalf("parseTOML failed: %v", err)
	}

	fs := pflag.NewFlagSet("test", pflag.ContinueOnError)
	theme := fs.String("theme", "auto", "")
	sortCol := fs.String("sort-column", "Name", "")
	hideCols := fs.StringSlice("hide-columns", nil, "")
	filters := fs.StringSlice("filters", nil, "")
	hideHelp := fs.Bool("hide-help", false, "")
	loadTimer := fs.Bool("load-timer", false, "")

	// Simulate CLI override of --theme light
	if err := fs.Parse([]string{"--theme", "light"}); err != nil {
		t.Fatalf("fs.Parse failed: %v", err)
	}

	if err := applyEntries(fs, entries); err != nil {
		t.Fatalf("applyEntries failed: %v", err)
	}

	// CLI flag should win over config file
	if *theme != "light" {
		t.Errorf("theme = %q, want %q (CLI override)", *theme, "light")
	}
	if *sortCol != "Installs" {
		t.Errorf("sort-column = %q, want %q", *sortCol, "Installs")
	}
	if !slices.Equal(*hideCols, []string{"Tap", "Date"}) {
		t.Errorf("hide-columns = %v, want [Tap Date]", *hideCols)
	}
	if !slices.Equal(*filters, []string{"Formulae", "Expl. Installed"}) {
		t.Errorf("filters = %v, want [Formulae Expl. Installed]", *filters)
	}
	if !*hideHelp {
		t.Errorf("hide-help = false, want true")
	}
	if *loadTimer {
		t.Errorf("load-timer = true, want false")
	}
}

func TestUnknownConfigKeyErrors(t *testing.T) {
	entries, err := parseTOML(`unknown_option = "foo"`)
	if err != nil {
		t.Fatalf("parseTOML failed: %v", err)
	}
	fs := pflag.NewFlagSet("test", pflag.ContinueOnError)
	if err := applyEntries(fs, entries); err == nil {
		t.Errorf("expected error for unknown config key, got nil")
	}
}
