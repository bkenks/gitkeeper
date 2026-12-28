package app

import (
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/bkenks/gitkeeper/internal/constants"
	"github.com/bkenks/gitkeeper/internal/events"
	"github.com/bkenks/gitkeeper/internal/styles"
)

const (
	toastHold     = 4 * time.Second       // full-opacity dwell before fading out
	toastFrame    = 45 * time.Millisecond // fade animation frame interval
	toastFadeStep = 0.18                  // opacity delta per fade frame
)

type toastPhase int

const (
	toastFadeIn toastPhase = iota
	toastHolding
	toastFadeOut
)

// toast is the footer's status message and where it is in its fade.
type toast struct {
	events.Toast
	seq     int
	opacity float64
	phase   toastPhase
}

// show replaces the current toast and starts fading the new one in.
func (t *toast) show(msg events.Toast) tea.Cmd {
	*t = toast{Toast: msg, seq: t.seq + 1}
	return toastTick(t.seq, toastFrame)
}

// animate advances the fade by one frame and schedules the next.
func (t *toast) animate(msg events.ToastAnim) tea.Cmd {
	if msg.Seq != t.seq {
		return nil // stale animation from a superseded toast
	}
	switch t.phase {
	case toastFadeIn:
		if t.opacity += toastFadeStep; t.opacity >= 1 {
			t.opacity = 1
			t.phase = toastHolding
			return toastTick(t.seq, toastHold)
		}
	case toastHolding:
		t.phase = toastFadeOut
	case toastFadeOut:
		if t.opacity -= toastFadeStep; t.opacity <= 0 {
			t.Msg = ""
			return nil
		}
	}
	return toastTick(t.seq, toastFrame)
}

func (t *toast) view() string {
	width := constants.WindowSize.Width
	if t.Msg == "" {
		return styles.ToastIdleStyle.Width(width).Render("")
	}
	return styles.RenderToast(t.Msg, t.Level == events.ToastError, t.opacity, width)
}

// toastTick schedules the next fade frame for the toast numbered seq.
func toastTick(seq int, after time.Duration) tea.Cmd {
	return tea.Tick(after, func(time.Time) tea.Msg { return events.ToastAnim{Seq: seq} })
}
