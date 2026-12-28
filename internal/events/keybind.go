package events

import "github.com/bkenks/gitkeeper/internal/config"

// KeybindsChanged replaces the whole custom keybind list (from the keybinds
// screen) and is persisted right away.
type KeybindsChanged struct{ Keybinds []config.Keybind }

func (KeybindsChanged) isEvent() {}
