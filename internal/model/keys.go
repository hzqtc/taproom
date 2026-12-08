package model

import "github.com/charmbracelet/bubbles/key"

// keyMap defines the keybindings for the application.
type keyMap struct {
	// General
	SwitchFocus key.Binding
	FocusSearch key.Binding
	Enter       key.Binding
	Esc         key.Binding
	Refresh     key.Binding
	ToggleHelp    key.Binding
	LocateInTable key.Binding
	Quit          key.Binding

	// Package Commands
	OpenHomePage key.Binding
	OpenBrewUrl  key.Binding
	Upgrade      key.Binding
	UpgradeAll   key.Binding
	Install      key.Binding
	Remove       key.Binding
	Pin          key.Binding
	Unpin        key.Binding
	CleanUp        key.Binding
	Autoremove     key.Binding
	ToggleService  key.Binding
	RestartService key.Binding
}

// defaultKeyMap returns a map of default keybindings.
func defaultKeyMap() keyMap {
	return keyMap{
		// General
		SwitchFocus: key.NewBinding(key.WithKeys("tab")),
		FocusSearch: key.NewBinding(key.WithKeys("/")),
		Enter:       key.NewBinding(key.WithKeys("enter")),
		Esc:         key.NewBinding(key.WithKeys("esc")),
		Refresh:     key.NewBinding(key.WithKeys("R")),
		ToggleHelp:    key.NewBinding(key.WithKeys("?")),
		LocateInTable: key.NewBinding(key.WithKeys("f")),
		Quit:          key.NewBinding(key.WithKeys("q", "ctrl+c")),

		// Package Commands
		OpenHomePage: key.NewBinding(key.WithKeys("h")),
		OpenBrewUrl:  key.NewBinding(key.WithKeys("b")),
		Upgrade:      key.NewBinding(key.WithKeys("u")),
		UpgradeAll:   key.NewBinding(key.WithKeys("U")),
		Install:      key.NewBinding(key.WithKeys("t")),
		Remove:       key.NewBinding(key.WithKeys("x")),
		Pin:          key.NewBinding(key.WithKeys("p")),
		Unpin:        key.NewBinding(key.WithKeys("P")),
		CleanUp:        key.NewBinding(key.WithKeys("L")),
		Autoremove:     key.NewBinding(key.WithKeys("A")),
		ToggleService:  key.NewBinding(key.WithKeys("m")),
		RestartService: key.NewBinding(key.WithKeys("M")),
	}
}
