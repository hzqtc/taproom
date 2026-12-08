package model

import (
	"slices"
	"taproom/internal/data"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestFilterPackagesByInstallStatus(t *testing.T) {
	tests := []struct {
		name string
		key  rune
		want []string
	}{
		{name: "installed", key: 'i', want: []string{"dependency", "explicit"}},
		{name: "uninstalled", key: 'n', want: []string{"uninstalled"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := InitialModel()
			m.allPackages = []*data.Package{
				{Name: "dependency", InstallStatus: data.InstalledDep},
				{Name: "explicit", InstallStatus: data.ExplicitlyInstalled},
				{Name: "uninstalled", InstallStatus: data.Uninstalled},
			}
			m.filterView, _ = m.filterView.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{tt.key}})
			m.filterPackages()

			var got []string
			for _, pkg := range m.table.Packages() {
				got = append(got, pkg.Name)
			}
			slices.Sort(got)
			if !slices.Equal(got, tt.want) {
				t.Errorf("filtered packages = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestLocateDetailsPackageInTable(t *testing.T) {
	pkgA := &data.Package{Name: "alpha", InstallStatus: data.ExplicitlyInstalled}
	pkgB := &data.Package{Name: "beta", InstallStatus: data.Uninstalled}

	m := InitialModel()
	m.allPackages = []*data.Package{pkgA, pkgB}
	// Filter to installed only (so beta is hidden from table)
	m.filterView, _ = m.filterView.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'i'}})
	m.filterPackages()

	// Inspect beta in Details panel and focus Details
	m.detailPanel.SetPackage(pkgB)
	m.focusMode = focusDetail

	// Press 'f' in Details to locate beta in table
	m.handleDetailsPanelKeys(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'f'}})

	if m.focusMode != focusTable {
		t.Errorf("focusMode = %v, want focusTable", m.focusMode)
	}
	if m.table.Selected() != pkgB {
		t.Errorf("selected table package = %v, want %v", m.table.Selected(), pkgB)
	}
}
