package nudge

import (
	"testing"
	"time"
)

func TestBookCooldown(t *testing.T) {
	t.Parallel()
	var b Book
	at := time.Date(2026, 10, 11, 20, 0, 0, 0, time.UTC)
	if !b.Take("a", at) {
		t.Fatal("the first nudge was refused")
	}
	if b.Take("a", at.Add(Cooldown-time.Millisecond)) {
		t.Error("a nudge inside the cooldown was allowed")
	}
	if !b.Take("b", at.Add(time.Second)) {
		t.Error("another character was held back")
	}
	if !b.Take("a", at.Add(Cooldown)) {
		t.Error("a nudge after the cooldown was refused")
	}
}
