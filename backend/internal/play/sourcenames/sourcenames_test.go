package sourcenames

import (
	"slices"
	"strings"
	"testing"

	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"

	_ "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1" // the protos the table is checked against
)

// TestEveryNamedSourcePairIsInTheTable fails when a message of the protos has a source key with a sibling name field that
// Fields does not list, or the table lists a pair that no longer exists.
func TestEveryNamedSourcePairIsInTheTable(t *testing.T) {
	t.Parallel()
	seen := map[protoreflect.FullName]bool{}
	protoregistry.GlobalFiles.RangeFiles(func(fd protoreflect.FileDescriptor) bool {
		checkPairs(t, fd.Messages(), seen)
		return true
	})
	for name := range Fields {
		if !seen[name] {
			t.Errorf("Fields lists %s, which has no such pair in the protos", name)
		}
	}
}

// checkPairs checks every message of ms, and the ones nested in them, and notes those that have a pair.
func checkPairs(t *testing.T, ms protoreflect.MessageDescriptors, seen map[protoreflect.FullName]bool) {
	t.Helper()
	for i := range ms.Len() {
		md := ms.Get(i)
		checkPairs(t, md.Messages(), seen)
		for _, p := range pairsOf(md.Fields()) {
			seen[md.FullName()] = true
			if !slices.Contains(Fields[md.FullName()], p) {
				t.Errorf("%s has %s with %s, which Fields does not list: no name would be filled", md.FullName(), p.Key, p.Name)
			}
		}
	}
}

// pairsOf are the key fields of a message that have a name field beside them.
func pairsOf(fields protoreflect.FieldDescriptors) []Pair {
	var out []Pair
	for j := range fields.Len() {
		k := fields.Get(j)
		n := string(k.Name())
		if k.Kind() != protoreflect.StringKind || k.IsList() || (n != "source_key" && !strings.HasSuffix(n, "treated_as_source")) {
			continue
		}
		want := protoreflect.Name(n + "_name")
		if n == "source_key" {
			want = "source_name"
		}
		if fields.ByName(want) != nil {
			out = append(out, Pair{Key: k.Name(), Name: want})
		}
	}
	return out
}
