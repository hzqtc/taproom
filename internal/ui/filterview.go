package ui

import (
	"fmt"
	"os"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/spf13/pflag"
)

type FilterChangedMsg struct {
	filters []Filter
}

type FilterViewModel struct {
	fg    filterGroup
	style lipgloss.Style

	filterAll         key.Binding
	filterFormulae    key.Binding
	filterCasks       key.Binding
	filterInstalled   key.Binding
	filterUninstalled key.Binding
	filterOutdated    key.Binding
	filterExplicit    key.Binding
	filterActive      key.Binding
	filterOrphaned    key.Binding
}

var flagFilters = pflag.StringSliceP(
	"filters",
	"f",
	[]string{},
	"Filters to enable (comma separated no space).\n"+
		"Filters are combined with AND. Mutually exclusive: (Formulae, Casks), "+
		"(Installed, Expl. Installed, Uninstalled); Uninstalled also conflicts with Outdated.",
)

func NewFilterViewModel() FilterViewModel {
	fg, err := parseFilterGroup(*flagFilters)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	return FilterViewModel{
		fg:                fg,
		style:             baseStyle.Padding(0, 1).Margin(1, 0),
		filterAll:         key.NewBinding(key.WithKeys("a")),
		filterFormulae:    key.NewBinding(key.WithKeys("f")),
		filterCasks:       key.NewBinding(key.WithKeys("c")),
		filterInstalled:   key.NewBinding(key.WithKeys("i")),
		filterUninstalled: key.NewBinding(key.WithKeys("n")),
		filterOutdated:    key.NewBinding(key.WithKeys("o")),
		filterExplicit:    key.NewBinding(key.WithKeys("e")),
		filterActive:      key.NewBinding(key.WithKeys("v")),
		filterOrphaned:    key.NewBinding(key.WithKeys("d")),
	}
}

func (m FilterViewModel) Update(msg tea.Msg) (FilterViewModel, tea.Cmd) {
	prevFg := m.fg
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch {
		case key.Matches(msg, m.filterAll):
			m.fg.reset()
		case key.Matches(msg, m.filterFormulae):
			m.fg.toggleFilter(FilterFormulae)
		case key.Matches(msg, m.filterCasks):
			m.fg.toggleFilter(FilterCasks)
		case key.Matches(msg, m.filterInstalled):
			m.fg.toggleFilter(FilterInstalled)
		case key.Matches(msg, m.filterUninstalled):
			m.fg.toggleFilter(FilterUninstalled)
		case key.Matches(msg, m.filterOutdated):
			m.fg.toggleFilter(FilterOutdated)
		case key.Matches(msg, m.filterExplicit):
			m.fg.toggleFilter(FilterExplicitlyInstalled)
		case key.Matches(msg, m.filterActive):
			m.fg.toggleFilter(FilterActive)
		case key.Matches(msg, m.filterOrphaned):
			m.fg.toggleFilter(FilterOrphaned)
		}
	}

	if prevFg != m.fg {
		return m, m.sendFilterChangedMsg()
	} else {
		return m, nil
	}
}

func (m *FilterViewModel) sendFilterChangedMsg() tea.Cmd {
	return func() tea.Msg {
		return FilterChangedMsg{
			filters: m.Value(),
		}
	}
}

func (m FilterViewModel) View() string {
	return m.style.Render(m.fg.String())
}

func (m *FilterViewModel) SetWidth(w int) {
	m.style = m.style.
		BorderStyle(getRoundedBorderWithTitle("Filters", w)).
		Width(w)
}

func (m *FilterViewModel) Clear() {
	m.fg.reset()
}

func (m *FilterViewModel) Value() []Filter {
	return m.fg.split()
}
