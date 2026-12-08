package ui

import (
	"fmt"
	"strings"
	"taproom/internal/brew"
	"taproom/internal/data"
	"taproom/internal/util"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

var lookupPackage = brew.GetPackage

type navItem struct {
	pkg  *data.Package
	line int // 0-based line index in wrapped viewport content
}

type DetailsPanelModel struct {
	pkg         *data.Package
	content     string
	vp          viewport.Model
	style       lipgloss.Style
	focused     bool
	navItems    []navItem
	selectedIdx int
	history     []*data.Package
	historyIdx  int

	keyDown    key.Binding
	keyUp      key.Binding
	keyEnter   key.Binding
	keyBack    key.Binding
	keyForward key.Binding
}

var (
	headerStyle = lipgloss.NewStyle().
			Foreground(highlightColor).
			Bold(true)

	selectedDepStyle = lipgloss.NewStyle().
				Foreground(highlightColor).
				Bold(true)

	installedStyle = lipgloss.NewStyle().
			Foreground(installedColor)

	deprecatedStyle = lipgloss.NewStyle().
			Foreground(deprecatedColor)

	uninstalledStyle = lipgloss.NewStyle().
				Foreground(uninstalledColor)

	outdatedStyle = lipgloss.NewStyle().
			Foreground(highlightColor)

	pinnedStyle = lipgloss.NewStyle().
			Foreground(pinnedColor)
)

const (
	disabledSymbol            = "󰜺"
	deprecatedSymbol          = "󰀦"
	uninstalledSymbol         = "󰅖"
	installedSymbol           = "󰄬"
	explicitlyInstalledSymbol = "󰄭"
	outdatedSymbol            = "󰓦"
	pinnedSymbol              = "󰐃"
)

func NewDetailsPanelModel() DetailsPanelModel {
	return DetailsPanelModel{
		style:       baseStyle.Padding(0, 1),
		selectedIdx: -1,
		historyIdx:  -1,
		keyDown:     key.NewBinding(key.WithKeys("j", "down")),
		keyUp:       key.NewBinding(key.WithKeys("k", "up")),
		keyEnter:    key.NewBinding(key.WithKeys("enter")),
		keyBack:     key.NewBinding(key.WithKeys("[")),
		keyForward:  key.NewBinding(key.WithKeys("]")),
	}
}

func (m *DetailsPanelModel) SetDimension(width, height int) {
	m.vp.Width = width
	m.vp.Height = height
	m.renderContent(false)
}

func (m *DetailsPanelModel) Package() *data.Package {
	return m.pkg
}

func (m *DetailsPanelModel) SetPackage(pkg *data.Package) {
	if pkg == nil {
		m.pkg = nil
		m.history = nil
		m.historyIdx = -1
		m.selectedIdx = -1
		m.navItems = nil
		m.renderContent(true)
		return
	}

	if pkg == m.pkg {
		m.renderContent(false)
		return
	}

	m.pkg = pkg
	m.history = []*data.Package{pkg}
	m.historyIdx = 0
	m.selectedIdx = 0
	m.renderContent(true)
}

func (m *DetailsPanelModel) navigateTo(pkg *data.Package) {
	if pkg == nil || pkg == m.pkg {
		return
	}
	if m.historyIdx >= 0 && m.historyIdx < len(m.history) {
		m.history = append(m.history[:m.historyIdx+1], pkg)
	} else {
		m.history = []*data.Package{pkg}
	}
	m.historyIdx = len(m.history) - 1
	m.pkg = pkg
	m.selectedIdx = 0
	m.renderContent(true)
}

func (m *DetailsPanelModel) navigateBack() {
	if m.historyIdx <= 0 {
		return
	}
	m.historyIdx--
	m.pkg = m.history[m.historyIdx]
	m.selectedIdx = 0
	m.renderContent(true)
}

func (m *DetailsPanelModel) navigateForward() {
	if m.historyIdx < 0 || m.historyIdx >= len(m.history)-1 {
		return
	}
	m.historyIdx++
	m.pkg = m.history[m.historyIdx]
	m.selectedIdx = 0
	m.renderContent(true)
}

func (m *DetailsPanelModel) SetFocused(focused bool) {
	wasFocused := m.focused
	m.focused = focused
	if focused {
		m.style = m.style.BorderForeground(focusedBorderColor)
	} else {
		m.style = m.style.BorderForeground(borderColor)
	}
	if wasFocused != focused {
		m.renderContent(false)
	}
}

func (m DetailsPanelModel) Update(msg tea.Msg) (DetailsPanelModel, tea.Cmd) {
	if keyMsg, ok := msg.(tea.KeyMsg); ok {
		switch {
		case key.Matches(keyMsg, m.keyBack):
			m.navigateBack()
			return m, nil
		case key.Matches(keyMsg, m.keyForward):
			m.navigateForward()
			return m, nil
		case key.Matches(keyMsg, m.keyEnter):
			if m.selectedIdx >= 0 && m.selectedIdx < len(m.navItems) {
				m.navigateTo(m.navItems[m.selectedIdx].pkg)
			}
			return m, nil
		case key.Matches(keyMsg, m.keyDown):
			if len(m.navItems) > 0 {
				if m.selectedIdx < len(m.navItems)-1 {
					m.selectedIdx++
					m.renderContent(false)
					m.ensureSelectedVisible()
				} else {
					m.vp.ScrollDown(1)
				}
				return m, nil
			}
		case key.Matches(keyMsg, m.keyUp):
			if len(m.navItems) > 0 {
				if m.selectedIdx > 0 {
					m.selectedIdx--
					m.renderContent(false)
					m.ensureSelectedVisible()
				} else {
					m.vp.ScrollUp(1)
				}
				return m, nil
			}
		}
	}

	var cmd tea.Cmd
	m.vp, cmd = m.vp.Update(msg)
	return m, cmd
}

func (m *DetailsPanelModel) ensureSelectedVisible() {
	if m.selectedIdx < 0 || m.selectedIdx >= len(m.navItems) || m.vp.Height <= 0 {
		return
	}
	line := m.navItems[m.selectedIdx].line
	if line < m.vp.YOffset {
		m.vp.SetYOffset(line)
	} else if line >= m.vp.YOffset+m.vp.Height {
		m.vp.SetYOffset(line - m.vp.Height + 1)
	}
}

func (m DetailsPanelModel) View() string {
	title := "Details"
	if len(m.history) > 1 {
		title = fmt.Sprintf("Details [%d/%d]", m.historyIdx+1, len(m.history))
	}
	return m.style.
		BorderStyle(getRoundedBorderWithTitle(title, m.vp.Width+2)).
		Render(m.vp.View())
}

func formatStatus(pkg *data.Package) string {
	return fmt.Sprintf("%s %s", formatStatusSymbol(pkg), pkg.DisplayStatus())
}

func formatStatusSymbol(pkg *data.Package) string {
	if pkg.DeprecationStatus == data.Deleted {
		return deprecatedStyle.Render(disabledSymbol)
	} else if pkg.DeprecationStatus == data.Deprecated {
		return deprecatedStyle.Render(deprecatedSymbol)
	} else if pkg.UpdateStatus == data.Pinned {
		return pinnedStyle.Render(pinnedSymbol)
	} else if pkg.UpdateStatus == data.Outdated {
		return outdatedStyle.Render(outdatedSymbol)
	} else if pkg.InstallStatus != data.Uninstalled {
		if pkg.InstallStatus == data.InstalledDep {
			return installedStyle.Render(installedSymbol)
		} else {
			return installedStyle.Render(explicitlyInstalledSymbol)
		}
	} else {
		return uninstalledStyle.Render(uninstalledSymbol)
	}
}

// Use OSC8 to wrap a string in a hyperlink. The id lets terminals underline the
// whole link on hover even when it wraps across multiple lines.
func hyperLink(url, text string) string {
	return ansi.SetHyperlink(url, "id=link") + text + ansi.ResetHyperlink()
}

func (m *DetailsPanelModel) renderContent(resetScroll bool) {
	if m.pkg == nil {
		m.content = ""
		m.navItems = nil
		m.selectedIdx = -1
		m.vp.SetContent("No packages selected.")
		return
	}

	var header strings.Builder
	fmt.Fprintf(&header, "%s", headerStyle.Render(fmt.Sprintf("%s %s", m.pkg.Symbol(), m.pkg.Name)))
	fmt.Fprintf(&header, "\n%s\n\n", m.pkg.Desc)
	fmt.Fprintf(&header, "Version: %s\n", m.pkg.LongVersion())
	fmt.Fprintf(&header, "Tap: %s\n", m.pkg.Tap)
	fmt.Fprintf(&header, "Homepage: %s\n", hyperLink(m.pkg.Homepage, m.pkg.Homepage))
	fmt.Fprintf(&header, "License: %s\n", m.pkg.License)
	fmt.Fprintf(&header, "Installs (90d): %d\n", m.pkg.Installs90d)

	fmt.Fprintf(&header, "\nStatus: %s\n", formatStatus(m.pkg))
	if m.pkg.DeprecationStatus != data.Active {
		if m.pkg.DeprecationReason != "" && m.pkg.DeprecationDate != "" {
			fmt.Fprintf(&header, "Reason: %s (%s)\n", m.pkg.DeprecationReason, m.pkg.DeprecationDate)
		} else if m.pkg.DeprecationReason != "" {
			fmt.Fprintf(&header, "Reason: %s\n", m.pkg.DeprecationReason)
		} else if m.pkg.DeprecationDate != "" {
			fmt.Fprintf(&header, "Date: %s\n", m.pkg.DeprecationDate)
		}
		if m.pkg.Replacement != "" {
			fmt.Fprintf(&header, "Replacement: %s\n", m.pkg.Replacement)
		}
	}
	if m.pkg.InstallStatus != data.Uninstalled {
		fmt.Fprintf(&header, "Size: %s\n", m.pkg.FormattedSize)
		fmt.Fprintf(&header, "Installed on: %s\n", m.pkg.InstalledDate)
		if m.pkg.HasService() {
			svcStatus := m.pkg.ServiceStatus
			if svcStatus == "none" {
				svcStatus = "stopped"
			}
			if m.pkg.IsServiceStarted() {
				svcStatus = installedStyle.Render(svcStatus)
			}
			fmt.Fprintf(&header, "Service: %s\n", svcStatus)
		}
	}

	headerStr := header.String()
	curLine := strings.Count(headerStr, "\n")
	if m.vp.Width > 0 {
		curLine = strings.Count(lipgloss.NewStyle().Width(m.vp.Width).Render(headerStr), "\n")
	}

	var items []navItem
	var body strings.Builder

	writeDepLine := func(indent string, p *data.Package, label string) {
		idx := len(items)
		items = append(items, navItem{pkg: p, line: curLine})
		if m.focused && idx == m.selectedIdx {
			prefix := indent
			if len(prefix) >= 2 {
				prefix = prefix[:len(prefix)-2] + selectedDepStyle.Render("▸ ")
			} else {
				prefix = selectedDepStyle.Render("▸ ")
			}
			fmt.Fprintf(&body, "%s%s %s\n", prefix, formatStatusSymbol(p), selectedDepStyle.Render(label))
		} else {
			fmt.Fprintf(&body, "%s%s %s\n", indent, formatStatusSymbol(p), label)
		}
		curLine++
	}

	if len(m.pkg.Conflicts) > 0 {
		fmt.Fprintf(&body, "\nConflicts:\n")
		curLine += 2
		for _, c := range m.pkg.Conflicts {
			if p := lookupPackage(c, m.pkg.IsCask); p != nil {
				writeDepLine("  ", p, c)
			}
		}
	}

	if len(m.pkg.Dependencies) > 0 {
		fmt.Fprintf(&body, "\nDependencies:\n")
		curLine += 2
		for _, dep := range m.pkg.Dependencies {
			depPkg := lookupPackage(dep, m.pkg.IsCask)
			if depPkg == nil {
				continue
			}
			writeDepLine("  ", depPkg, dep)
			if depPkg.InstallStatus == data.Uninstalled {
				// For uninstalled dependencies, show all recursive uninstalled dependencies
				recursiveDeps := util.SortAndUniq(brew.GetRecursiveMissingDeps(dep, depPkg.IsCask))
				for _, d := range recursiveDeps {
					if p := lookupPackage(d, depPkg.IsCask); p != nil && p.InstallStatus == data.Uninstalled {
						writeDepLine("    ", p, d)
					}
				}
			}
		}
	}

	if len(m.pkg.BuildDependencies) > 0 {
		fmt.Fprintf(&body, "\nBuild dependencies:\n")
		curLine += 2
		for _, dep := range m.pkg.BuildDependencies {
			if p := lookupPackage(dep, false); p != nil {
				writeDepLine("  ", p, dep)
			}
		}
	}

	if len(m.pkg.Dependents) > 0 {
		fmt.Fprintf(&body, "\nRequired By:\n")
		curLine += 2
		for _, dep := range m.pkg.Dependents {
			depPkg := lookupPackage(dep, m.pkg.IsCask)
			if depPkg == nil {
				continue
			}
			writeDepLine("  ", depPkg, dep)
			if depPkg.InstallStatus != data.Uninstalled {
				// For installed dependents, show all recursive explicitly installed dependents
				recursiveDependents := util.SortAndUniq(brew.GetRecursiveInstalledDependents(dep, depPkg.IsCask))
				for _, d := range recursiveDependents {
					if p := lookupPackage(d, depPkg.IsCask); p != nil && p.InstallStatus == data.ExplicitlyInstalled {
						writeDepLine("    ", p, d)
					}
				}
			}
		}
	}

	if caveats := strings.TrimSpace(m.pkg.Caveats); caveats != "" {
		fmt.Fprintf(&body, "\nCaveats:\n%s\n", caveats)
	}

	m.navItems = items
	if len(m.navItems) == 0 {
		m.selectedIdx = -1
	} else if m.selectedIdx < 0 {
		m.selectedIdx = 0
	} else if m.selectedIdx >= len(m.navItems) {
		m.selectedIdx = len(m.navItems) - 1
	}

	m.content = headerStr + body.String()
	m.vp.SetContent(lipgloss.NewStyle().Width(m.vp.Width).Render(m.content))
	if resetScroll {
		m.vp.GotoTop()
	}
}
