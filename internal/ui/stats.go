package ui

import (
	"fmt"
	"taproom/internal/data"
	"taproom/internal/util"

	"github.com/charmbracelet/lipgloss"
)

type StatsModel struct {
	pkgs                    []*data.Package
	formulaeNum             int
	casksNum                int
	installedFormulaeNum    int
	installedFormulaeDepNum int
	installedCasksNum       int
	formulaeSize            int64
	casksSize               int64
	style                   lipgloss.Style
}

func NewStatsModel() StatsModel {
	return StatsModel{
		style: lipgloss.NewStyle().
			Padding(1 /* top */, 2 /* horizontal */, 0 /* bottom */),
	}
}

func (m *StatsModel) SetPackages(pkgs []*data.Package) {
	m.pkgs = pkgs
	m.Refresh()
}

func (m *StatsModel) Refresh() {
	m.formulaeNum = 0
	m.casksNum = 0
	m.installedFormulaeNum = 0
	m.installedFormulaeDepNum = 0
	m.installedCasksNum = 0
	m.formulaeSize = 0
	m.casksSize = 0

	for _, pkg := range m.pkgs {
		if pkg.IsCask {
			m.casksNum++
		} else {
			m.formulaeNum++
		}

		if pkg.InstallStatus == data.Uninstalled {
			continue
		}

		if pkg.IsCask {
			m.installedCasksNum++
			m.casksSize += pkg.Size
		} else {
			m.installedFormulaeNum++
			m.formulaeSize += pkg.Size
			if pkg.InstallStatus == data.InstalledDep {
				m.installedFormulaeDepNum++
			}
		}
	}
}

func (m *StatsModel) SetWidth(w int) {
	m.style = m.style.Width(w)
}

func (m StatsModel) View() string {
	return m.style.Render(
		fmt.Sprintf(
			"%s Formulae available | %s Casks available | %s Formulae (incl. %s deps) installed taking %s | %s Casks installed taking %s",
			keyStyle.Render(fmt.Sprintf("%d", m.formulaeNum)),
			keyStyle.Render(fmt.Sprintf("%d", m.casksNum)),
			keyStyle.Render(fmt.Sprintf("%d", m.installedFormulaeNum)),
			keyStyle.Render(fmt.Sprintf("%d", m.installedFormulaeDepNum)),
			keyStyle.Render(util.FormatSize(m.formulaeSize)),
			keyStyle.Render(fmt.Sprintf("%d", m.installedCasksNum)),
			keyStyle.Render(util.FormatSize(m.casksSize)),
		))
}
