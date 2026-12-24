package archtest

import (
	"fmt"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// backendRoot is the backend module's directory, seen from this package's
// directory (go test runs a test in its package's directory).
const backendRoot = "../.."

// linkPackage is the one package of a module that any other module may
// import: the plain types that cross the interfaces between modules
// (maps/link, notes/link, play/link, progression/link). The interfaces are
// declared by the modules and wired in cmd/api.
const linkPackage = "link"

// sharedRoots are the modules whose packages every other module may import
// directly. The value says which: false is the module's root package only,
// true is the root and every package under it.
var sharedRoots = map[string]bool{
	"authz":           false, // who may do what in a campaign
	"identity":        false, // the signed-in person (identitydb stays private)
	"campaignpackage": false, // the Part interface each module implements for the export
	"rules":           true,  // the rules engine and the SRD content, pure (rules/combat, rules/grid...)
	"platform":        true,  // configuration, database, logs, dice: the shared plumbing
}

// outsideInternal are the top-level directories of the backend module, other
// than internal/, that code under internal/ may import: the generated API
// contracts and the embedded migrations (platform/dbtest applies them).
// cmd/ is never imported: it wires the modules and depends on all of them.
var outsideInternal = []string{"gen", "migrations"}

// testHelpers are the packages of another module that a test file may import
// besides that module's root and link packages: fakes and fixtures for the
// integration harnesses.
var testHelpers = []string{
	"characters/contenttest", // the live content source the other suites build characters with
	"identity/oidctest",      // the OIDC provider for tests
	"maps/images/gen",        // the image generator, for its fake
	"play/voice",             // the voice generator, for its fake
}

// prodEdges is every module-level dependency of the production code: each
// module and the modules its non-test files import. It is exact: a new edge
// fails until it is added here on purpose, and an edge that is gone fails
// until it is removed, so this table always tells how the modules are coupled.
// An edge to a module that is not a shared root goes through its link package.
var prodEdges = map[string][]string{
	"authz":           {"platform"},
	"campaignpackage": {"authz", "platform"},
	"campaigns":       {"authz", "campaignpackage", "identity", "platform", "rules"},
	"characters":      {"authz", "campaignpackage", "identity", "maps", "platform", "play", "progression", "rules"}, // maps, play, progression: link
	"identity":        {"platform"},
	"maps":            {"authz", "campaignpackage", "notes", "platform", "play", "progression", "rules"}, // notes, play, progression: link
	"notes":           {"authz", "platform"},
	"play":            {"authz", "campaignpackage", "maps", "platform", "progression", "rules"}, // maps, progression: link
	"progression":     {"authz", "platform", "rules"},
	"rules":           {"platform"}, // rules stays a leaf: it knows no module
}

// testEdges is every module-level dependency that only test files add, on top
// of prodEdges, exact in the same way. The integration harnesses start the
// real services of the modules they talk to, and leaktest starts them all.
var testEdges = map[string][]string{
	"campaignpackage": {"campaigns", "characters", "identity", "maps", "notes", "play", "rules"},
	"characters":      {"campaigns"},
	"leaktest":        {"authz", "campaignpackage", "campaigns", "characters", "identity", "maps", "notes", "platform", "play", "progression", "rules"},
	"maps":            {"campaigns", "characters", "identity"},
	"platform":        {"system"}, // platform/nostore's test serves the system service
	"play":            {"campaigns", "characters", "identity"},
	"progression":     {"campaigns", "characters", "identity", "maps", "play"},
}

// knownCycles are the module-level cycles of the production code, each as its
// modules in order, joined by " <-> ". maps and play need each other (the map
// reads the combat's positions, the combat reads the map's terrain and traps),
// each through the other's link package, so there is no package cycle.
var knownCycles = []string{"maps <-> play"}

// importSite is one import of one file under internal/.
type importSite struct {
	file   string // the importing file, relative to backend/
	module string // the importing file's module
	target string // the imported package, relative to backend/
	test   bool   // whether the importing file is a _test.go file
}

// TestModuleBoundaries reads the imports of every Go file under internal/
// and fails when a module reaches into another one. A module is a directory
// right under internal/ (platform counts as one). The rules:
//
//   - A non-test file of module A may import, from another module B, only
//     B's link package (internal/B/link), unless B is a shared root:
//     authz, identity and campaignpackage (their root package only), rules
//     (rules and rules/*) and platform (platform/*).
//   - No file under internal/ imports cmd/; outside internal/, only gen/ and
//     migrations may be imported.
//   - The module-level edges of the non-test files are exactly prodEdges,
//     and the only cycles among them are knownCycles (maps <-> play).
//   - Test files are checked on their own list: besides the above, they may
//     import another module's root package (the integration harnesses start
//     the real services) and the packages in testHelpers, never another
//     module's other packages (its sqlc queries, say). The edges only they
//     add are exactly testEdges. Cycles through test files are allowed: they
//     do not exist when the server is built, and Go refuses a real one.
func TestModuleBoundaries(t *testing.T) {
	sites := scanImports(t)

	var violations []string
	prod := map[string]map[string]string{} // from -> to -> one importing file, for the message
	test := map[string]map[string]string{}
	for _, s := range sites {
		if v := checkSite(s); v != "" {
			violations = append(violations, v)
		}
		to, ok := targetModule(s.target)
		if !ok || to == s.module {
			continue
		}
		edges := prod
		if s.test {
			edges = test
		}
		if edges[s.module] == nil {
			edges[s.module] = map[string]string{}
		}
		if _, seen := edges[s.module][to]; !seen {
			edges[s.module][to] = s.file + " imports " + s.target
		}
	}
	// An edge that the production code already has is not a test edge.
	for from, tos := range test {
		for to := range tos {
			if _, ok := prod[from][to]; ok {
				delete(tos, to)
			}
		}
	}
	slices.Sort(violations)
	for _, v := range violations {
		t.Error(v)
	}
	compareEdges(t, "prodEdges", prod, prodEdges)
	compareEdges(t, "testEdges", test, testEdges)

	got := cyclesOf(prod)
	if !slices.Equal(got, knownCycles) {
		t.Errorf("the module-level cycles of the production code are %q, knownCycles says %q: "+
			"a new cycle means a module now needs one that needs it back (cut it with an interface "+
			"and a link package); a cycle that is gone is removed from knownCycles", got, knownCycles)
	}
	t.Logf("%d imports of the project's own packages checked", len(sites))
}

// scanImports parses the imports of every Go file under backend/internal and
// returns those of the backend's own packages.
func scanImports(t *testing.T) []importSite {
	t.Helper()
	root := os.DirFS(backendRoot)
	module := modulePath(t, root)
	fset := token.NewFileSet()
	var sites []importSite
	err := fs.WalkDir(root, "internal", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			// The go tool ignores these directories too.
			if name := d.Name(); name == "testdata" || strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_") {
				return fs.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") {
			return nil
		}
		src, err := fs.ReadFile(root, path)
		if err != nil {
			return err
		}
		f, err := parser.ParseFile(fset, path, src, parser.ImportsOnly)
		if err != nil {
			return err
		}
		for _, imp := range f.Imports {
			p, err := strconv.Unquote(imp.Path.Value)
			if err != nil {
				return fmt.Errorf("%s: %w", path, err)
			}
			target, own := strings.CutPrefix(p, module+"/")
			if !own {
				continue
			}
			sites = append(sites, importSite{
				file:   path,
				module: strings.Split(path, "/")[1],
				target: target,
				test:   strings.HasSuffix(path, "_test.go"),
			})
		}
		return nil
	})
	if err != nil {
		t.Fatalf("reading the backend's source: %v", err)
	}
	if len(sites) == 0 {
		t.Fatal("found no import of the backend's own packages: is backendRoot right?")
	}
	return sites
}

// modulePath reads the module path from backend/go.mod.
func modulePath(t *testing.T, root fs.FS) string {
	t.Helper()
	mod, err := fs.ReadFile(root, "go.mod")
	if err != nil {
		t.Fatalf("reading go.mod: %v", err)
	}
	for line := range strings.Lines(string(mod)) {
		if path, ok := strings.CutPrefix(strings.TrimSpace(line), "module "); ok {
			return strings.TrimSpace(path)
		}
	}
	t.Fatal("go.mod has no module line")
	return ""
}

// targetModule returns the module of a package under internal/.
func targetModule(target string) (string, bool) {
	parts := strings.Split(target, "/")
	if len(parts) < 2 || parts[0] != "internal" {
		return "", false
	}
	return parts[1], true
}

// checkSite returns what is wrong with one import, or "" when it is allowed.
func checkSite(s importSite) string {
	top, _, _ := strings.Cut(s.target, "/")
	if top == "cmd" {
		return fmt.Sprintf("%s imports %s: nothing under internal/ imports cmd/, which wires the modules", s.file, s.target)
	}
	if top != "internal" {
		if slices.Contains(outsideInternal, top) {
			return ""
		}
		return fmt.Sprintf("%s imports %s: outside internal/, only %v may be imported (outsideInternal)", s.file, s.target, outsideInternal)
	}
	to, _ := targetModule(s.target)
	if to == s.module {
		return ""
	}
	rest := strings.TrimPrefix(strings.TrimPrefix(s.target, "internal/"+to), "/")
	if rest == linkPackage {
		return ""
	}
	if all, shared := sharedRoots[to]; shared && (all || rest == "") {
		return ""
	}
	if s.test && (rest == "" || slices.Contains(testHelpers, to+"/"+rest)) {
		return ""
	}
	if s.test {
		return fmt.Sprintf("%s imports %s: a test may import another module's root package, its link package "+
			"or a helper in testHelpers, never its other packages", s.file, s.target)
	}
	if _, shared := sharedRoots[to]; shared {
		return fmt.Sprintf("%s imports %s: from %s, a shared root, import only its root package (internal/%s)",
			s.file, s.target, to, to)
	}
	return fmt.Sprintf("%s imports %s: from another module, import only its link package (internal/%s/link), "+
		"through an interface declared here and wired in cmd/api", s.file, s.target, to)
}

// compareEdges fails for every observed edge the table lacks and every table
// edge nothing observed has any more.
func compareEdges(t *testing.T, name string, observed map[string]map[string]string, table map[string][]string) {
	t.Helper()
	var problems []string
	for from, tos := range observed {
		for to, example := range tos {
			if !slices.Contains(table[from], to) {
				problems = append(problems, fmt.Sprintf("new module edge %s -> %s (%s): add it to %s on purpose, or remove the import",
					from, to, example, name))
			}
		}
	}
	for from, tos := range table {
		for _, to := range tos {
			if _, ok := observed[from][to]; !ok {
				problems = append(problems, fmt.Sprintf("%s lists %s -> %s, which nothing imports any more: remove it", name, from, to))
			}
		}
	}
	slices.Sort(problems)
	for _, p := range problems {
		t.Error(p)
	}
}

// cyclesOf returns the module-level cycles of a graph: each group of two or
// more modules that all reach each other, sorted and joined by " <-> ".
func cyclesOf(edges map[string]map[string]string) []string {
	var nodes []string
	for from, tos := range edges {
		nodes = append(nodes, from)
		for to := range tos {
			nodes = append(nodes, to)
		}
	}
	slices.Sort(nodes)
	nodes = slices.Compact(nodes)
	reach := map[string]map[string]bool{}
	for _, n := range nodes {
		reach[n] = reachable(edges, n)
	}
	grouped := map[string]bool{}
	var cycles []string
	for _, a := range nodes {
		if grouped[a] {
			continue
		}
		group := []string{a}
		for _, b := range nodes {
			if b != a && reach[a][b] && reach[b][a] {
				group = append(group, b)
			}
		}
		if len(group) > 1 {
			for _, m := range group {
				grouped[m] = true
			}
			cycles = append(cycles, strings.Join(group, " <-> "))
		}
	}
	return cycles
}

// reachable returns the modules reachable from one module, following edges.
func reachable(edges map[string]map[string]string, from string) map[string]bool {
	seen := map[string]bool{}
	stack := []string{from}
	for len(stack) > 0 {
		n := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		for to := range edges[n] {
			if !seen[to] {
				seen[to] = true
				stack = append(stack, to)
			}
		}
	}
	return seen
}

// playSubpackages are the subpackages of play that hold logic moved out of it (docs/architecture/play/README.md#subpackages): each
// with the other play subpackages it may import. A subpackage that is not here, and is not one of
// playSeamPackages, fails the test, so a new one is added on purpose with its place in the order.
var playSubpackages = map[string][]string{
	"battleplan":   {},                           // what a request of the encounter builder may hold, how a saved encounter is written and read, its refusals
	"castrow":      {"effecttext"},               // the row of a cast made outside a combat: its audience and who reads it, the spell's duration and rest, the dice faces, the API names
	"contestopts":  {},                           // the grapple, shove, Hide and Help of a combatant's turn options
	"against":      {},                           // what a saving throw is against, from its source: a spell, an effect that lasts or a trap
	"advantage":    {},                           // the modes, the source kinds of the API and the sentence of each source
	"consumable":   {},                           // the dice, the healing, the resistance and the payload of the use of a consumable
	"deathsave":    {},                           // the outcomes of a death saving throw and what a d20 does to it
	"damagesteps":  {},                           // what a damage lands as after the target's modifiers, the stored steps and their text
	"effectmods":   {"enchant"},                  // the modifiers and the definition of a catalog effect as one cast makes them
	"effecttext":   {"effectmods"},               // the words of an effect: the title, the whole length and the time left of its card, the note on a hit's part and the line of a cast's result
	"freeroll":     {},                           // the free dice roller's roll: what may be asked, the dice, its words, its event's payload and its proto
	"infusion":     {},                           // the session event kinds of an Artificer's infusions, their payload and the characters a change names
	"mount":        {},                           // the turn options of a mount that carries a rider, over plain values
	"steed":        {},                           // the rules of Find Steed over plain values: the spells that reach the steed, its notes, the Intelligence floor
	"cutting":      {},                           // the rules of Cutting Words on an NPC check over plain values: the bards asked, their sight, the asks and the settled total
	"autopass":     {},                           // the idempotency key of a reaction window's automatic pass, as the master's screen derives it
	"aid":          {},                           // the arithmetic of Aid's bonus to the hit point maximum: what a new Aid raises, what an ending one takes back
	"copies":       {},                           // the labels of the copies of a creature in a combat: "Goblin 1", "Goblin 2", the longest label
	"moving":       {},                           // the arithmetic of movement over plain values: the speeds, the cost of standing up, the jumps and the squares in reach
	"tvstage":      {},                           // what the table screen shows: the screen of the mirror order or of the pin, whether a map may go to the TV and the items of the master's panel
	"landing":      {},                           // the square a teleport puts its caster on: what refuses it, what makes the cast fail and the sentence of the cause
	"wall":         {},                           // a wall (Wall of Fire) over plain values: the line or ring a caster lays, its geometry and the reading of a request's or a row's wall
	"heldmsg":      {},                           // the messages of a held action: what its kept request says, the response of its answer
	"vitalsdiff":   {},                           // what a change of a character's vitals asks and ends, and the payload of a correction's event
	"tvline":       {},                           // the sentence of a combat log entry on the table screen
	"reach":        {},                           // how far a spell or an attack reaches, in a combat and out of one, the words that say a target is not in reach and the marking of the Distant Spell range
	"sight":        {},                           // whether a creature sees another now, over its senses, its conditions and the subject's, and the map's answer
	"sourcenames":  {},                           // the messages of an answer that name a feature next to its content key
	"apiwords":     {},                           // the API's names and the sentences of plain values
	"waitline":     {},                           // what the open windows a member does not answer say of the wait
	"sunlit":       {},                           // the squares of a combat the sunlight reaches, as the master's request changes them
	"statblock":    {"reach", "rulewarn"},        // the actions of a stat block over plain values: the one a sheet attack was made from, its texts and who it lists
	"enchant":      {},                           // a spell cast on a weapon (Magic Weapon): which weapons it takes, the bonus on their attack lines and what the card says
	"mirror":       {},                           // Mirror Image's duplicates: the number the d20 needs, a duplicate's armor class, what one attack does to them and what each viewer reads of it
	"puzzlekinds":  {"apiwords", "puzzlereason"}, // the kinds of puzzle: how each checks what the master wrote, starts, moves, is solved, and its fewest moves
	"shaping":      {},                           // what play works out from plain values alone: a start's digest, a sheet's names, a spell's dice and a cast's reveal
	"settling":     {},                           // what a change made outside a combat's write read before its transaction, against what the transaction found
	"zonedef":      {"wall"},                     // the catalog of the spell zones: what each does and the form a zone row stores
	"spellreason":  {},                           // the sentence of a disabled spell of a turn's options, with the spell's name
	"rulewarn":     {},                           // the master's warning over plain values: the rules a call breaks, the ones confirmed and what the event keeps
	"spelloptions": {"vitalsdiff"},               // the cast options of a character's table features: which fit a spell, the sheet's list and the damage they change
	"latejoin":     {},                           // what the undo of a running fight's entry and initiative keeps
	"loglines":     {},                           // what the kind of a combat log line says: who reads it, when the master acted for a player, its round group
	"puzzlerules":  {},                           // a puzzle's limits and the checks of an imported one
	"floors":       {},                           // the lowest number a die counts as: Reliable Talent and the table's minimum on a d20 and on the damage dice
	"lucky":        {},                           // the die the halfling's Lucky rolls again, over plain values
	"traprolls":    {"floors", "lucky"},          // what a fired trap rolls against the creatures it caught, over plain values
	"critdice":     {},                           // the extra weapon dice of Brutal Critical and Savage Attacks on a critical hit
	"favorwords":   {},                           // the words of the combat log's lines about the Inspiration, for each reader
	"nudge":        {},                           // when each character was last nudged by the master, and the cooldown
	"rollbonus":    {"damagesteps"},              // the fixed bonuses effects add to a roll: their sum and the sources that show them
	"space":        {},                           // the room a creature's space takes on the grid: who holds each square, the master's refusals and the nearest free place
	"conditions":   {},                           // a combatant's list of conditions with some added or taken off
	"puzzlereason": {},                           // the reason of the API for an error of rules/puzzle
	"npcslots":     {},                           // an NPC's spell slots in a combat: what is spent, what is free, the master's table
	"featurepay":   {},                           // whether a spell slot may pay a table feature's summon in place of a use
	"summoned":     {},                           // what a casting that brings creatures records: the source, the casting and the spell of its concentration
	"command":      {},                           // when a creature does what its owner gives it: the attack a warlock gives up to the familiar of the Pact of the Chain, and options turned off with a reason
	"seat":         {},                           // where a creature that its owner's bonus action commands sits, when it is in the turn
	"coverwire":    {},                           // a cover as the API says it, and taking it off what an attacker ignores it for
	"resourcepool": {},                           // a combatant of the combat as the API says it, and the empty target list of a resource's action
	"featureuse":   {},                           // a feature's use read from a sheet and from the options of a turn
	"critrule":     {},                           // the table's critical rule as the rules read it
	"rollnote":     {"advantage", "damagesteps"}, // the circumstances behind a roll as the roll keeps them, and what each reader reads of them
}

// playSeamPackages are the subpackages of play that are not moved logic: the seam to other modules, the live hub, the
// sqlc queries and the voice generator. They are not held to playSubpackages.
var playSeamPackages = []string{"link", "live", "playdb", "voice"}

// playSubpackageForbidden are the imports a play subpackage never has: play itself, its queries, the database driver and the
// transport (play itself is checked on its own). Other modules' packages are refused by the module rules above.
var playSubpackageForbidden = []string{"internal/play/playdb", "github.com/jackc/pgx", "connectrpc.com/connect"}

// TestPlaySubpackagesStayBelowPlay reads every non-test file of every directory under internal/play that is not a seam package:
// it must be listed in playSubpackages, and its imports are the ones its row allows and none of playSubpackageForbidden.
func TestPlaySubpackagesStayBelowPlay(t *testing.T) {
	root := os.DirFS(backendRoot)
	module := modulePath(t, root)
	entries, err := fs.ReadDir(root, "internal/play")
	if err != nil {
		t.Fatalf("read internal/play: %v", err)
	}
	seen := map[string]bool{}
	for _, e := range entries {
		name := e.Name()
		if !e.IsDir() || name == "testdata" || strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_") || slices.Contains(playSeamPackages, name) {
			continue
		}
		if goFiles, _ := fs.Glob(root, "internal/play/"+name+"/*.go"); len(goFiles) == 0 {
			continue // a directory with no Go file is no package
		}
		seen[name] = true
		allowed, listed := playSubpackages[name]
		if !listed {
			t.Errorf("internal/play/%s is a new subpackage of play: add it to playSubpackages in boundaries_test.go with the play subpackages it may import", name)
			continue
		}
		for _, imp := range playSubpackageImports(t, root, "internal/play/"+name) {
			rel, own := strings.CutPrefix(imp.path, module+"/")
			if !own {
				rel = imp.path
			}
			for _, bad := range playSubpackageForbidden {
				if rel == bad || strings.HasPrefix(rel, bad+"/") {
					t.Errorf("%s imports %s: a play subpackage never imports it (docs/architecture/play/README.md#subpackages)", imp.file, rel)
				}
			}
			if sub, ok := strings.CutPrefix(rel, "internal/play/"); ok && !slices.Contains(allowed, sub) && sub != "link" && sub != name && !strings.HasPrefix(sub, name+"/") {
				t.Errorf("%s imports play/%s, which the row of play/%s in playSubpackages does not list", imp.file, sub, name)
			}
			if rel == "internal/play" {
				t.Errorf("%s imports play itself: a subpackage stays below play", imp.file)
			}
		}
	}
	for name := range playSubpackages {
		if !seen[name] {
			t.Errorf("playSubpackages lists play/%s, which is no directory of internal/play: remove the row", name)
		}
	}
}

type playImport struct{ file, path string }

// playSubpackageImports returns the imports of the non-test Go files of dir and of every directory under it.
func playSubpackageImports(t *testing.T, root fs.FS, dir string) []playImport {
	t.Helper()
	fset := token.NewFileSet()
	var imports []playImport
	err := fs.WalkDir(root, dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if name := d.Name(); name == "testdata" || strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_") {
				return fs.SkipDir // the go tool ignores these directories too
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		src, err := fs.ReadFile(root, path)
		if err != nil {
			return err
		}
		f, err := parser.ParseFile(fset, path, src, parser.ImportsOnly)
		if err != nil {
			return err
		}
		for _, imp := range f.Imports {
			p, err := strconv.Unquote(imp.Path.Value)
			if err != nil {
				return fmt.Errorf("%s: %w", path, err)
			}
			imports = append(imports, playImport{file: path, path: p})
		}
		return nil
	})
	if err != nil {
		t.Fatalf("read %s: %v", dir, err)
	}
	return imports
}
