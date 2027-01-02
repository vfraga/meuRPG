package play

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// A held question waits for an offer or a window, so every query that writes one of these, or the questions themselves, is listed
// here with what it owes a question that waits (RN-31). A new query fails the test until its writer says what that is.
var questionWrites = map[string]string{
	// opportunity_offers
	"InsertOpportunityOffer":                    "makes a pending offer, which no question names yet",
	"SetOpportunityOfferState":                  "answers or reopens one offer: a change that leaves it not pending with no attack ends the question of its attack",
	"SkipPendingOpportunityOffersOfMover":       "takes offers out of pending with no attack: the change ends the questions of their attacks",
	"SkipPendingOpportunityOffersBetweenAllies": "takes offers out of pending with no attack: the change ends the questions of their attacks",
	"DeleteOpportunityOffersOfMove":             "deletes the offers of an undone move: the change ends the questions of their attacks",
	"WaitOpportunityOfferAgain":                 "makes a passed over offer wait again: a question its reactor held comes back after it, by the same undo",

	// reaction_windows
	"InsertReactionWindow":              "opens a window, which no question names yet",
	"CloseReactionWindow":               "closes one window: the change ends the question that waits for it",
	"CloseOpenReactionWindowsOfPending": "closes the windows of an undone damage: the change ends their questions",
	"DeleteUnansweredFeatureWindow":     "deletes a window of an undone move or turn: the change ends the question that waits for it",
	"DeleteUnansweredReadiedWindow":     "deletes the window of an undone firing: the change ends the question of its use",
	"DeleteUnansweredZoneMoveWindow":    "deletes the window of an undone move of an area: the change ends the question that waits for it",
	"DeleteReactionWindowsOfEncounter":  "deletes the windows of a combat that ends: the change forgets the questions of its combatants",
	"SetReactionWindowStep":             "keeps the window open at its next step, so its question keeps waiting",
	"SetReactionWindowTrigger":          "keeps the window open, so its question keeps waiting",
	"ReopenReactionWindow":              "opens an answered window again, which no question names",
	"RestartReactionWindowsAfter":       "moves the start of the wait of open windows, which keep waiting",
	"SetReactionHoldState":              "moves the start of the wait of the actor's windows and offers, which keep waiting",
	"KeepAnsweredWindowsOfLeaver":       "takes the reactor off answered windows and restarts the wait after the leaver's open ones",

	// the copy of a removal (combat_removal.sql), written back by its undo: a held roll that waited comes back after these
	"ClearForLeavers": "deletes the offers of the copy that are still there, which RestoreLeavers writes again with their ids in the same undo",
	"RestoreLeavers":  "writes the removal's offers and windows again, those that wait from the undo: a held roll comes back after them",
	"PutBackKept":     "opens again a window the removal closed or moved on, from the undo: a held roll comes back after it",

	// inspiration_holds
	"InsertInspirationHold":            "asks a question",
	"RestoreInspirationHold":           "asks a dropped question again: the Inspiration its drop gave back is spent again, once",
	"DeleteInspirationHold":            "drops one question: called by hold_forget.go only, which gives the Inspiration back; restarts the wait it held",
	"DeleteInspirationHoldsOf":         "drops a roller's questions: called by hold_forget.go only, which gives the Inspiration back",
	"DeleteOrphanInspirationHolds":     "drops the questions of a die that ran out: called by hold_forget.go only, which gives the Inspiration back",
	"AnswerInspirationHold":            "answers the question, which waits for nothing more",
	"AnswerInspirationHoldLucky":       "answers Lucky's question: the roll of the same row goes on",
	"AnswerInspirationHoldReroll":      "answers the reroll's question: the roll of the same row goes on",
	"AskInspirationHoldIndomitable":    "asks one more question on the same row",
	"AnswerInspirationHoldIndomitable": "answers Indomitable's question: the roll of the same row goes on",
	"AskInspirationHoldStroke":         "asks one more question on the same row",
	"AnswerInspirationHoldStroke":      "answers Stroke of Luck's question: the roll of the same row goes on",
}

var (
	queryNameLine = regexp.MustCompile(`^-- name: (\w+) `)
	questionWrite = regexp.MustCompile(`(?i)\b(?:INSERT\s+INTO|UPDATE|DELETE\s+FROM)\s+(?:opportunity_offers|reaction_windows|inspiration_holds)\b`)
)

// writingQueries are the names of the queries of the file that write one of the three tables, comments left out.
func writingQueries(t *testing.T, path string) []string {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	var names []string
	var name, body string
	end := func() {
		if questionWrite.MatchString(body) {
			names = append(names, name)
		}
		body = ""
	}
	for line := range strings.Lines(string(raw)) {
		if m := queryNameLine.FindStringSubmatch(line); m != nil {
			end()
			name = m[1]
		} else if !strings.HasPrefix(strings.TrimSpace(line), "--") {
			body += line
		}
	}
	end()
	return names
}

func TestEveryQueryThatWritesAnOfferAWindowOrAQuestionSaysWhatItOwesTheQuestion(t *testing.T) {
	t.Parallel()
	files, err := filepath.Glob("*.sql")
	if err != nil || len(files) == 0 {
		t.Fatalf("the query files = %v, %v", files, err)
	}
	found := map[string]bool{}
	for _, f := range files {
		for _, name := range writingQueries(t, f) {
			found[name] = true
			if questionWrites[name] == "" {
				t.Errorf("%s (%s) writes opportunity_offers, reaction_windows or inspiration_holds: end the question that waits for what it takes away "+
					"(its Inspiration back once), then list it in questionWrites with the reason", name, f)
			}
		}
	}
	for name := range questionWrites {
		if !found[name] {
			t.Errorf("questionWrites lists %s, which writes none of the three tables", name)
		}
	}
}
