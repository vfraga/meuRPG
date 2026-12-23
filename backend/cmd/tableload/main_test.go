package main

import (
	"strings"
	"testing"
)

// The driver signs invented people in and writes a whole table: only on this machine.
func TestBaseURLMustBeThisMachines(t *testing.T) {
	for url, taken := range map[string]bool{
		"http://localhost:8280":        true,
		"http://127.0.0.1:8280":        true,
		"http://[::1]:8280":            true,
		"https://meurpg.example":       false,
		"http://localhost.example.com": false,
		"http://localhost@example.com": false,
		"http://192.168.0.10:8280":     false,
		"http://0.0.0.0:8280":          false,
		"localhost:8280":               false,
		"":                             false,
	} {
		_, err := parseSettings([]string{"-log", "api.log", "-pid", "api.pid", "-base-url", url})
		switch {
		case taken && err != nil:
			t.Errorf("%q is refused: %v", url, err)
		case !taken && (err == nil || !strings.Contains(err.Error(), "-base-url")):
			t.Errorf("%q: the error is %v, want one naming -base-url", url, err)
		}
	}
}
