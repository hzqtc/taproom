package ui

import (
	"strings"
	"taproom/internal/data"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestDetailsPanelNavigationAndHistory(t *testing.T) {
	pkgA := &data.Package{
		Name:          "pkg-a",
		Desc:          "Package A",
		InstallStatus: data.ExplicitlyInstalled,
		Dependencies:  []string{"pkg-b"},
		Dependents:    []string{"pkg-c"},
	}
	pkgB := &data.Package{
		Name:          "pkg-b",
		Desc:          "Package B",
		InstallStatus: data.InstalledDep,
		Dependents:    []string{"pkg-a"},
	}
	pkgC := &data.Package{
		Name:          "pkg-c",
		Desc:          "Package C",
		InstallStatus: data.ExplicitlyInstalled,
		Dependencies:  []string{"pkg-a"},
	}

	pkgs := map[string]*data.Package{
		"pkg-a": pkgA,
		"pkg-b": pkgB,
		"pkg-c": pkgC,
	}
	origLookup := lookupPackage
	lookupPackage = func(name string, _ bool) *data.Package {
		return pkgs[name]
	}
	t.Cleanup(func() { lookupPackage = origLookup })

	m := NewDetailsPanelModel()
	m.SetDimension(50, 25)
	m.SetPackage(pkgA)
	m.SetFocused(true)

	if len(m.navItems) != 2 || m.selectedIdx != 0 {
		t.Fatalf("navItems=%d selectedIdx=%d, want 2 and 0", len(m.navItems), m.selectedIdx)
	}
	if !strings.Contains(m.View(), "▸") {
		t.Errorf("expected focused Details view to show cursor indicator '▸'")
	}

	// Move down to pkg-c (Required By) and press enter
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}})
	if m.selectedIdx != 1 || m.navItems[m.selectedIdx].pkg != pkgC {
		t.Fatalf("selectedIdx=%d, want 1 (pkg-c)", m.selectedIdx)
	}

	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m.pkg != pkgC {
		t.Fatalf("after enter, pkg = %v, want pkg-c", m.pkg)
	}
	if len(m.history) != 2 || m.historyIdx != 1 {
		t.Fatalf("history len=%d idx=%d, want len=2 idx=1", len(m.history), m.historyIdx)
	}
	if !strings.Contains(m.View(), "Details [2/2]") {
		t.Errorf("expected View() title to contain 'Details [2/2]'")
	}

	// Go back with '['
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'['}})
	if m.pkg != pkgA || m.historyIdx != 0 {
		t.Fatalf("after '[', pkg=%v idx=%d, want pkg-a idx=0", m.pkg, m.historyIdx)
	}

	// Go forward with ']'
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{']'}})
	if m.pkg != pkgC || m.historyIdx != 1 {
		t.Fatalf("after ']', pkg=%v idx=%d, want pkg-c idx=1", m.pkg, m.historyIdx)
	}

	// Go back to pkg-a and branch to pkg-b (selectedIdx=0) — forward history (pkg-c) is truncated
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'['}})
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m.pkg != pkgB || len(m.history) != 2 || m.history[1] != pkgB {
		t.Fatalf("expected branched history [pkg-a, pkg-b], got %v (current %v)", m.history, m.pkg)
	}
}
