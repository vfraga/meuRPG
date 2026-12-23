package rpcerr

import (
	"encoding/json"
	"maps"
	"os"
	"slices"
	"testing"
)

// The reasons a request line may hold are the body reasons of proto/error-reasons.json.
func TestBodyReasonsAreTheListedOnes(t *testing.T) {
	t.Parallel()
	raw, err := os.ReadFile("../../../../proto/error-reasons.json")
	if err != nil {
		t.Fatal(err)
	}
	var list struct{ Body []struct{ Reason Reason } }
	if err := json.Unmarshal(raw, &list); err != nil {
		t.Fatal(err)
	}
	var listed []Reason
	for _, b := range list.Body {
		listed = append(listed, b.Reason)
	}
	slices.Sort(listed)
	listed = slices.Compact(listed)
	if got := slices.Sorted(maps.Keys(bodyReasons)); !slices.Equal(got, listed) {
		t.Errorf("RecordBody takes %v, the list has %v", got, listed)
	}
}
