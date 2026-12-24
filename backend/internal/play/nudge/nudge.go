// Package nudge keeps when each character was last nudged by the master, to hold back a second nudge.
package nudge

import (
	"sync"
	"time"
)

// Cooldown is the shortest time between two nudges to the same character. Without it a
// master's double tap, or a stuck finger, would buzz a phone in a pocket over and over.
const Cooldown = 10 * time.Second

// Book remembers, in memory, when each character was last nudged. The server runs one
// instance (docs/operations/README.md) and a nudge is ephemeral, so a restart that forgets the times
// costs nothing. The zero value is ready to use.
type Book struct {
	mu   sync.Mutex
	last map[string]time.Time
}

// Take says whether the character may be nudged at now and, if so, records it. Entries past the
// cooldown are dropped on the way, so the map never grows beyond the characters nudged lately.
func (b *Book) Take(characterID string, now time.Time) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.last == nil {
		b.last = map[string]time.Time{}
	}
	for id, at := range b.last {
		if now.Sub(at) >= Cooldown {
			delete(b.last, id)
		}
	}
	if _, waiting := b.last[characterID]; waiting {
		return false
	}
	b.last[characterID] = now
	return true
}
