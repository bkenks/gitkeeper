package constants

import (
	"charm.land/bubbles/v2/key"
)

///////////////////////////////////////////////////////////////////////////////////////////////////////////////
// Global Key Map

type globalKeyMap struct {
	Quit key.Binding
}

var GlobalKeyMap = globalKeyMap{
	Quit: key.NewBinding(
		key.WithKeys("q", "ctrl+c"),
		key.WithHelp("q", "quit"),
	),
}

// ListQuit replaces the list component's own quit binding, which bubbles v2
// sets to "v". Only q quits; esc is always back.
var ListQuit = key.NewBinding(
	key.WithKeys("q"),
	key.WithHelp("q", "quit"),
)

// End "Global Key Map"
///////////////////////////////////////////////////////////////////////////////////////////////////////////////

///////////////////////////////////////////////////////////////////////////////////////////////////////////////
// Repo List Key Map

type repoListKeyMap struct {
	Clone       key.Binding
	Delete      key.Binding
	Settings    key.Binding
	Refresh     key.Binding
	CopyPath    key.Binding
	Shell       key.Binding
	Keybinds    key.Binding
	Quit        key.Binding
	PullAll     key.Binding
	RepoConfig  key.Binding
	ToggleStats key.Binding
	CycleSort   key.Binding
}

var RepoListKeyMap = repoListKeyMap{
	Clone: key.NewBinding(
		key.WithKeys("c"),
		key.WithHelp("c", "clone"),
	),
	Delete: key.NewBinding(
		key.WithKeys("d"),
		key.WithHelp("d", "delete"),
	),
	Settings: key.NewBinding(
		key.WithKeys("1"),
		key.WithHelp("1", "settings"),
	),
	Refresh: key.NewBinding(
		key.WithKeys("r"),
		key.WithHelp("r", "refresh"),
	),
	CopyPath: key.NewBinding(
		key.WithKeys("y"),
		key.WithHelp("y", "copy path"),
	),
	Shell: key.NewBinding(
		key.WithKeys("s"),
		key.WithHelp("s", "shell"),
	),
	Keybinds: key.NewBinding(
		key.WithKeys("2"),
		key.WithHelp("2", "keybinds"),
	),
	Quit: GlobalKeyMap.Quit,
	PullAll: key.NewBinding(
		key.WithKeys("p"),
		key.WithHelp("p", "pull all"),
	),
	RepoConfig: key.NewBinding(
		key.WithKeys("3"),
		key.WithHelp("3", "repo settings"),
	),
	ToggleStats: key.NewBinding(
		key.WithKeys("t"),
		key.WithHelp("t", "git stats"),
	),
	CycleSort: key.NewBinding(
		key.WithKeys("S"),
		key.WithHelp("S", "sort"),
	),
}

// RepoListCommand is one repo-list binding with its help text. InShortHelp puts
// it in the always-visible help bar; every command shows in the full help.
type RepoListCommand struct {
	Binding     key.Binding
	Full        string
	InShortHelp bool
}

// Commands lists every repo-list binding in help order. It is the one list the
// help bars, the --help text and the custom-keybind clash check derive from.
func (k repoListKeyMap) Commands() []RepoListCommand {
	return []RepoListCommand{
		{k.Settings, "open settings", true},
		{k.Keybinds, "manage custom keybinds", true},
		{k.RepoConfig, "open repo settings", true},
		{k.Shell, "shell in repo dir", false},
		{k.CopyPath, "copy path", false},
		{k.Refresh, "refresh list", false},
		{k.Clone, "clone new repos", true},
		{k.PullAll, "git pull every repo (skips conflicts)", false},
		{k.ToggleStats, "show/hide branch & change counts", false},
		{k.CycleSort, "cycle sort order", false},
		{k.Delete, "delete repo", false},
		{k.Quit, "quit", false},
	}
}

// All returns every repo-list binding, for checking custom keybinds against.
func (k repoListKeyMap) All() []key.Binding {
	commands := k.Commands()
	binds := make([]key.Binding, len(commands))
	for i, c := range commands {
		binds[i] = c.Binding
	}
	return binds
}

// ShortHelp returns the bindings in the always-visible help bar.
func (k repoListKeyMap) ShortHelp() []key.Binding {
	var binds []key.Binding
	for _, c := range k.Commands() {
		if c.InShortHelp {
			binds = append(binds, c.Binding)
		}
	}
	return binds
}

// FullHelp returns every binding, labelled with its full help text.
func (k repoListKeyMap) FullHelp() []key.Binding {
	binds := k.All()
	for i, c := range k.Commands() {
		binds[i].SetHelp(c.Binding.Help().Key, c.Full)
	}
	return binds
}

// End "Repo List Key Map"
///////////////////////////////////////////////////////////////////////////////////////////////////////////////

///////////////////////////////////////////////////////////////////////////////////////////////////////////////
// Confirm Key Map

type confirmKeyMap struct {
	Left     key.Binding
	Right    key.Binding
	Move     key.Binding // display-only: the ←/→ hint shown in help
	Activate key.Binding
	Proceed  key.Binding // ctrl+p: instant confirm shortcut (hidden from help)
	Exit     key.Binding
}

var ConfirmKeyMap = confirmKeyMap{
	Left: key.NewBinding(
		key.WithKeys("left", "h"),
	),
	Right: key.NewBinding(
		key.WithKeys("right", "l"),
	),
	// Move carries Left and Right's keys only so help shows it: help hides a
	// binding without keys.
	Move: key.NewBinding(
		key.WithKeys("left", "h", "right", "l"),
		key.WithHelp("←/→", "select"),
	),
	Activate: key.NewBinding(
		key.WithKeys("enter"),
		key.WithHelp("enter", "confirm"),
	),
	Proceed: key.NewBinding(
		key.WithKeys("ctrl+p"),
		key.WithHelp("ctrl+p", "delete now"),
	),
	Exit: key.NewBinding(
		key.WithKeys("esc"),
		key.WithHelp("esc", "back"),
	),
}

func (k confirmKeyMap) ShortHelp() []key.Binding {
	return []key.Binding{k.Move, k.Activate, k.Exit, GlobalKeyMap.Quit}
}

// End "Confirm Key Map"
///////////////////////////////////////////////////////////////////////////////////////////////////////////////

///////////////////////////////////////////////////////////////////////////////////////////////////////////////
// Clone Repo Key Map

type cloneRepoKeyMap struct {
	Exit    key.Binding
	Proceed key.Binding
}

var CloneRepoKeyMap = cloneRepoKeyMap{
	Exit: key.NewBinding(
		key.WithKeys("esc"),
		key.WithHelp("esc", "back"),
	),
	// Proceed takes ctrl+s, the save key on every form, and keeps ctrl+p.
	Proceed: key.NewBinding(
		key.WithKeys("ctrl+s", "ctrl+p"),
		key.WithHelp("ctrl+s", "proceed"),
	),
}

func (k cloneRepoKeyMap) ShortHelp() []key.Binding {
	return []key.Binding{k.Proceed, k.Exit}
}

// End "Clone Repo Key Map"
///////////////////////////////////////////////////////////////////////////////////////////////////////////////
