package browsererror

import (
	_ "embed"
	"encoding/json"
)

// listsJSON holds the closed values of a report. A web spec compares it with the app's routes and with
// what its reporter sends (web/src/app/core/system/browser-report-lists.spec.ts).
//
//go:embed lists.json
var listsJSON []byte

// set holds each of its values under itself: a lookup gives the server's own copy, which is what the log gets.
type set map[string]string

type closedLists struct{ classes, routes, browsers set }

func loadLists() closedLists {
	var raw struct{ Classes, Routes, Browsers []string }
	if err := json.Unmarshal(listsJSON, &raw); err != nil {
		panic("browsererror: lists.json: " + err.Error()) // embedded: a test fails first
	}
	of := func(values []string) set {
		s := set{}
		for _, v := range values {
			s[v] = v
		}
		return s
	}
	return closedLists{classes: of(raw.Classes), routes: of(raw.Routes), browsers: of(raw.Browsers)}
}
