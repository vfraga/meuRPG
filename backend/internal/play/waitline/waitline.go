// Package waitline gathers what the open windows a member does not answer say of the wait.
package waitline

import (
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/rules/reaction"
)

// Line is what the windows the caller does not answer say of the wait: who is waited for, and what
// the first of them holds.
type Line struct {
	Wait  reaction.Wait
	holds reaction.Holds
	held  bool
}

// New is a line of no window yet.
func New() *Line { return &Line{holds: reaction.HoldsTurn} }

// Held says a window has told what it holds.
func (l *Line) Held() bool { return l.held }

// HoldFirst remembers what a window holds; only the first one counts.
func (l *Line) HoldFirst(h reaction.Holds) {
	if !l.held {
		l.holds, l.held = h, true
	}
}

// Build is the line the caller reads, with what the windows hold for the player; nil when nothing is waited for.
func (l *Line) Build(master bool) *playv1.ReactionWait {
	title := l.Wait.Title()
	if title == "" {
		return nil
	}
	out := &playv1.ReactionWait{TitlePt: title}
	if !master {
		out.DetailPt = reaction.Detail(l.holds, l.Wait, "")
	}
	return out
}
