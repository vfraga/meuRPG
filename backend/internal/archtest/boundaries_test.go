package archtest

import (
	"fmt"
	"go/parser"
	"go/token"
	"io/fs"
	"maps"
	"os"
	"path"
	"slices"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"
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
// with the other play subpackages it may import. A subpackage that is not here, in playSubjects
// or in playSeamPackages fails the test, so a new one is added on purpose with its place in the order.
var playSubpackages = map[string][]string{
	"battleplan":   {},                                                   // what a request of the encounter builder may hold, how a saved encounter is written and read, its refusals
	"castrow":      {"effecttext"},                                       // the row of a cast made outside a combat: its audience and who reads it, the spell's duration and rest, the dice faces, the API names
	"contestopts":  {},                                                   // the grapple, shove, Hide and Help of a combatant's turn options
	"against":      {},                                                   // what a saving throw is against, from its source: a spell, an effect that lasts or a trap
	"advantage":    {},                                                   // the modes, the source kinds of the API and the sentence of each source
	"consumable":   {},                                                   // the dice, the healing, the resistance and the payload of the use of a consumable
	"deathsave":    {},                                                   // the outcomes of a death saving throw and what a d20 does to it
	"damagesteps":  {},                                                   // what a damage lands as after the target's modifiers, the stored steps and their text
	"effectmods":   {"enchant"},                                          // the modifiers and the definition of a catalog effect as one cast makes them
	"effecttext":   {"effectmods"},                                       // the words of an effect: the title, the whole length and the time left of its card, the note on a hit's part and the line of a cast's result
	"freeroll":     {},                                                   // the free dice roller's roll: what may be asked, the dice, its words, its event's payload and its proto
	"infusion":     {},                                                   // the session event kinds of an Artificer's infusions, their payload and the characters a change names
	"mount":        {},                                                   // the turn options of a mount that carries a rider, over plain values
	"steed":        {},                                                   // the rules of Find Steed over plain values: the spells that reach the steed, its notes, the Intelligence floor
	"cutting":      {},                                                   // the rules of Cutting Words on an NPC check over plain values: the bards asked, their sight, the asks and the settled total
	"autopass":     {},                                                   // which reaction windows pass by themselves, since when and until when
	"aid":          {},                                                   // the arithmetic of Aid's bonus to the hit point maximum: what a new Aid raises, what an ending one takes back
	"copies":       {},                                                   // the labels of the copies of a creature in a combat: "Goblin 1", "Goblin 2", the longest label
	"moving":       {},                                                   // the arithmetic of movement over plain values: the speeds, the cost of standing up, the jumps and the squares in reach
	"tvstage":      {},                                                   // what the table screen shows: the screen of the mirror order or of the pin, whether a map may go to the TV and the items of the master's panel
	"landing":      {},                                                   // the square a teleport puts its caster on: what refuses it, what makes the cast fail and the sentence of the cause
	"wall":         {},                                                   // a wall (Wall of Fire) over plain values: the line or ring a caster lays, its geometry and the reading of a request's or a row's wall
	"heldmsg":      {"distance"},                                         // the messages of a held action: what its kept request says, the response of its answer
	"vitalsdiff":   {},                                                   // what a change of a character's vitals asks and ends, and the payload of a correction's event
	"crossing":     {"zonedef"},                                          // what of a change of a combat a player reads, over plain values: who crossed an area and which area is felt
	"tvline":       {"effecttext"},                                       // the sentence of a combat log entry on the table screen
	"reach":        {},                                                   // how far a spell or an attack reaches, in a combat and out of one, the words that say a target is not in reach and the marking of the Distant Spell range
	"sight":        {},                                                   // whether a creature sees another now, over its senses, its conditions and the subject's, and the map's answer
	"sourcenames":  {},                                                   // the messages of an answer that name a feature next to its content key
	"apiwords":     {},                                                   // the API's names and the sentences of plain values
	"waitline":     {},                                                   // what the open windows a member does not answer say of the wait
	"sunlit":       {},                                                   // the squares of a combat the sunlight reaches, as the master's request changes them
	"statblock":    {"reach", "rulewarn"},                                // the actions of a stat block over plain values: the one a sheet attack was made from, its texts and who it lists
	"enchant":      {},                                                   // a spell cast on a weapon (Magic Weapon): which weapons it takes, the bonus on their attack lines and what the card says
	"mirror":       {},                                                   // Mirror Image's duplicates: the number the d20 needs, a duplicate's armor class, what one attack does to them and what each viewer reads of it
	"puzzlekinds":  {"apiwords", "puzzlereason"},                         // the kinds of puzzle: how each checks what the master wrote, starts, moves, is solved, and its fewest moves
	"shaping":      {},                                                   // what play works out from plain values alone: a start's digest, a sheet's names, a spell's dice and a cast's reveal
	"settling":     {},                                                   // what a change made outside a combat's write read before its transaction, against what the transaction found
	"zonemove":     {"zonedef"},                                          // moving an area by hand over plain values: how far past its range, and the place an event keeps
	"zonedef":      {"wall"},                                             // the catalog of the spell zones: what each does and the form a zone row stores
	"spellreason":  {},                                                   // the sentence of a disabled spell of a turn's options, with the spell's name
	"rulewarn":     {},                                                   // the master's warning over plain values: the rules a call breaks, the ones confirmed and what the event keeps
	"spelloptions": {"vitalsdiff", "zonedef"},                            // the cast options of a character's table features: which fit a spell, the sheet's list and the damage they change
	"latejoin":     {},                                                   // what the undo of a running fight's entry and initiative keeps
	"groupverdict": {},                                                   // when no answer still to come can change the verdict of a group check
	"loglines":     {},                                                   // what the kind of a combat log line says: who reads it, when the master acted for a player, its round group
	"puzzlerules":  {},                                                   // a puzzle's limits and the checks of an imported one
	"floors":       {},                                                   // the lowest number a die counts as: Reliable Talent and the table's minimum on a d20 and on the damage dice
	"lucky":        {},                                                   // the die the halfling's Lucky rolls again, over plain values
	"traprolls":    {"floors", "lucky"},                                  // what a fired trap rolls against the creatures it caught, over plain values
	"critdice":     {},                                                   // the extra weapon dice of Brutal Critical and Savage Attacks on a critical hit
	"favorwords":   {},                                                   // the words of the combat log's lines about the Inspiration, for each reader
	"nudge":        {},                                                   // when each character was last nudged by the master, and the cooldown
	"rollbonus":    {"damagesteps"},                                      // the fixed bonuses effects add to a roll: their sum and the sources that show them
	"space":        {},                                                   // the room a creature's space takes on the grid: who holds each square, the master's refusals and the nearest free place
	"conditions":   {},                                                   // a combatant's list of conditions with some added or taken off
	"puzzlereason": {},                                                   // the reason of the API for an error of rules/puzzle
	"npcslots":     {},                                                   // an NPC's spell slots in a combat: what is spent, what is free, the master's table
	"featurepay":   {},                                                   // whether a spell slot may pay a table feature's summon in place of a use
	"summoned":     {},                                                   // what a casting that brings creatures records: the source, the casting and the spell of its concentration
	"command":      {},                                                   // when a creature does what its owner gives it: the attack a warlock gives up to the familiar of the Pact of the Chain, and options turned off with a reason
	"seat":         {},                                                   // where a creature that its owner's bonus action commands sits, when it is in the turn
	"coverwire":    {},                                                   // a cover as the API says it, and taking it off what an attacker ignores it for
	"resourcepool": {},                                                   // a combatant of the combat as the API says it, and the empty target list of a resource's action
	"featureuse":   {},                                                   // a feature's use read from a sheet and from the options of a turn
	"critrule":     {},                                                   // the table's critical rule as the rules read it
	"rollnote":     {"advantage", "damagesteps"},                         // the circumstances behind a roll as the roll keeps them, and what each reader reads of them
	"lingering":    {},                                                   // a concentration that outlives a combat: the cast that holds it, the time left and who may read it
	"featurestate": {},                                                   // the document of the features' state of a combatant: entries, their marks and limits
	"contestrule":  {"advantage", "apiwords", "damagesteps", "rollnote"}, // the plain part of the contests: values, API labels, roll notes and log lines
	"seconddmg":    {"floors"},                                           // the second creature of a weapon cantrip: who may be picked, the dice and their roll
	"spellarea":    {"zonedef", "apiwords"},                              // how a spell's area is laid on a grid: its placement, origin, shape and size
	"words":        {},                                                   // the words the rows keep for some API enums, read both ways
	"riders":       {},                                                   // the rules of what a hit offers: the monk's, the push and the pull of a feature and the line of an answer
	"checkpin":     {},                                                   // the circumstances of a check kept with a roll that waits for an answer
	"beside":       {},                                                   // who stands beside whom in a combat without a map: the fact an event keeps and what the facts add up to
	"distance":     {"beside"},                                           // how far a target is in a combat without a map: the choices, the distance taken and what it does to who is beside
}

// playSeamPackages are the subpackages of play that are neither moved logic nor a subject: the seam to other modules, the
// live hub, the sqlc queries, the seam to a subject and the voice generator. They are not held to playSubpackages.
var playSeamPackages = []string{"link", "live", "playdb", "seam", "voice"}

// playSubpackageForbidden are the imports a logic package of play never has: play itself, its queries, the database driver and the
// transport (play itself is checked on its own). Other modules' packages are refused by the module rules above.
var playSubpackageForbidden = []string{"internal/play/playdb", "github.com/jackc/pgx", "connectrpc.com/connect"}

// TestPlaySubpackagesStayBelowPlay reads every non-test file of every directory under internal/play that is not a seam package
// or a subject (playSubjects):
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
		if !e.IsDir() || name == "testdata" || strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_") || notPlayLogic(name) {
			continue
		}
		if goFiles, _ := fs.Glob(root, "internal/play/"+name+"/*.go"); len(goFiles) == 0 {
			continue // a directory with no Go file is no package
		}
		seen[name] = true
		allowed, listed := playSubpackages[name]
		if !listed {
			t.Errorf("internal/play/%s is a new subpackage of play: add it to playSubpackages (logic) or playSubjects in boundaries_test.go with the play subpackages it may import", name)
			continue
		}
		for _, imp := range playSubpackageImports(t, root, "internal/play/"+name) {
			rel, own := strings.CutPrefix(imp.path, module+"/")
			if !own {
				rel = imp.path
			}
			for _, bad := range playSubpackageForbidden {
				if rel == bad || strings.HasPrefix(rel, bad+"/") {
					t.Errorf("%s imports %s: a logic package of play never imports it (docs/architecture/play/README.md#subpackages)", imp.file, rel)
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

// playSubjects are the subpackages of play that do one thing of the live session through play/seam (the subjects), each with the
// other play packages its row names. The boundaries rule and the checks on publishing, hints, writes and conditions read them.
var playSubjects = map[string][]string{
	"conversation": {"nudge", "voice"},
}

// playSubjectImports are the packages of play that every subject may import.
var playSubjectImports = []string{"link", "live", "playdb", "seam"}

// notPlayLogic reports whether the directory of internal/play is a seam package or a subject, which have rules of their own.
func notPlayLogic(name string) bool {
	_, subject := playSubjects[name]
	return subject || slices.Contains(playSeamPackages, name)
}

// playDirs returns the directories that the checks on publishing, hints, writes and conditions read: play, its subjects
// (sorted) and play/seam.
func playDirs(subjects map[string][]string) []string {
	dirs := []string{"internal/play"}
	for _, name := range slices.Sorted(maps.Keys(subjects)) {
		dirs = append(dirs, "internal/play/"+name)
	}
	return append(dirs, "internal/play/seam")
}

// playLists are the lists that say what each directory of internal/play is.
type playLists struct {
	subjects, logic map[string][]string
	seams           []string
}

// playSubjectProblems returns what is wrong with the directory name of internal/play. imports are those of its non-test files,
// relative to the module, exists says whether it has a Go file, and below are the Go files of the directories under it. A
// subject imports of play only playSubjectImports and what its row names: never play, never another subject. It has no
// subpackages, which the checks on publishing, hints, writes and conditions would not read. The row of a logic package names
// no subject and not seam.
func playSubjectProblems(name string, exists bool, imports []playImport, below []string, l playLists) []string {
	row, subject := l.subjects[name]
	switch {
	case subject && !exists:
		return []string{fmt.Sprintf("playSubjects lists play/%s, which is no package of internal/play: remove the row", name)}
	case subject:
		return append(subjectImportProblems(name, row, imports, l.subjects), subjectFileProblems(name, below)...)
	case slices.Contains(l.seams, name):
		return nil
	}
	return logicRowProblems(name, l.logic[name], l.subjects)
}

// subjectImportProblems returns the imports of the subject name that the rule refuses.
func subjectImportProblems(name string, row []string, imports []playImport, subjects map[string][]string) []string {
	var problems []string
	for _, imp := range imports {
		if imp.path == "internal/play" {
			problems = append(problems, fmt.Sprintf("%s imports play itself: a subject takes what it needs from play/seam", imp.file))
			continue
		}
		sub, ok := strings.CutPrefix(imp.path, "internal/play/")
		if !ok {
			continue
		}
		top, _, _ := strings.Cut(sub, "/")
		_, other := subjects[top]
		switch {
		case other && top != name:
			problems = append(problems, fmt.Sprintf("%s imports play/%s: a subject never imports another subject", imp.file, sub))
		case !slices.Contains(playSubjectImports, sub) && !slices.Contains(row, sub):
			problems = append(problems, fmt.Sprintf("%s imports play/%s, which the row of play/%s in playSubjects does not list", imp.file, sub, name))
		}
	}
	return problems
}

// subjectFileProblems returns a problem for each of the Go files below the subject name.
func subjectFileProblems(name string, below []string) []string {
	var problems []string
	for _, file := range below {
		problems = append(problems, fmt.Sprintf("%s is below play/%s: a subject has no subpackages", file, name))
	}
	return problems
}

// goFilesBelow returns the Go files of the directories under dir, not those directly in it, without what the go tool ignores.
func goFilesBelow(t *testing.T, root fs.FS, dir string) []string {
	t.Helper()
	var files []string
	err := fs.WalkDir(root, dir, func(p string, d fs.DirEntry, err error) error {
		switch {
		case err != nil:
			return err
		case d.IsDir() && p != dir && skipDirName(d.Name()):
			return fs.SkipDir
		case !d.IsDir() && path.Dir(p) != dir && path.Ext(p) == ".go":
			files = append(files, p)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk %s: %v", dir, err)
	}
	return files
}

// logicRowProblems returns what the row of the logic package name lists and may not.
func logicRowProblems(name string, row []string, subjects map[string][]string) []string {
	var problems []string
	for _, dep := range row {
		if _, subject := subjects[dep]; subject || dep == "seam" {
			problems = append(problems, fmt.Sprintf("the row of play/%s in playSubpackages lists play/%s: logic stays below the seam and the subjects", name, dep))
		}
	}
	return problems
}

// TestPlaySubjectsStayApart applies playSubjectProblems to every directory of internal/play and every row of playSubjects.
func TestPlaySubjectsStayApart(t *testing.T) {
	root := os.DirFS(backendRoot)
	module := modulePath(t, root)
	lists := playLists{subjects: playSubjects, logic: playSubpackages, seams: playSeamPackages}
	found := playPackageDirs(t, root)
	names := slices.Concat(found, slices.Collect(maps.Keys(playSubjects)))
	slices.Sort(names)
	for _, name := range slices.Compact(names) {
		var imports []playImport
		var below []string
		exists := slices.Contains(found, name)
		if exists {
			imports = playSubpackageImports(t, root, "internal/play/"+name)
			below = goFilesBelow(t, root, "internal/play/"+name)
		}
		for i := range imports {
			imports[i].path = strings.TrimPrefix(imports[i].path, module+"/")
		}
		for _, p := range playSubjectProblems(name, exists, imports, below, lists) {
			t.Error(p)
		}
	}
}

// playPackageDirs returns the names of the directories of internal/play that hold a Go file, without what the go tool ignores.
func playPackageDirs(t *testing.T, root fs.FS) []string {
	t.Helper()
	entries, err := fs.ReadDir(root, "internal/play")
	if err != nil {
		t.Fatalf("read internal/play: %v", err)
	}
	var names []string
	for _, e := range entries {
		if goFiles, _ := fs.Glob(root, "internal/play/"+e.Name()+"/*.go"); e.IsDir() && !skipDirName(e.Name()) && len(goFiles) > 0 {
			names = append(names, e.Name())
		}
	}
	if len(names) == 0 {
		t.Fatal("found no subpackage of play: is backendRoot right?")
	}
	return names
}

func TestPlaySubjectRule(t *testing.T) {
	t.Parallel()
	lists := playLists{
		subjects: map[string][]string{"talk": {"voice"}, "rolls": {"talk"}},
		logic:    map[string][]string{"words": {}, "bad": {"seam", "talk"}},
		seams:    []string{"link", "seam"},
	}
	imports := func(paths ...string) []playImport {
		var out []playImport
		for _, p := range paths {
			out = append(out, playImport{file: "a.go", path: p})
		}
		return out
	}
	cases := []struct {
		name, dir string
		exists    bool
		imports   []playImport
		below     []string
		want      int
	}{
		{"clean subject", "talk", true, imports("internal/play/seam", "internal/play/playdb", "internal/play/link", "internal/play/live",
			"internal/play/voice", "internal/platform/db", "github.com/jackc/pgx/v5", "connectrpc.com/connect"), nil, 0},
		{"its own subpackage", "talk", true, imports("internal/play/talk/part"), nil, 1},
		{"a Go file below a subject", "talk", true, nil, []string{"internal/play/talk/part/a.go"}, 1},
		{"play itself", "talk", true, imports("internal/play"), nil, 1},
		{"another subject, even when the row names it", "rolls", true, imports("internal/play/talk"), nil, 1},
		{"a play package not in the row", "rolls", true, imports("internal/play/voice"), nil, 1},
		{"a row with no package", "talk", false, nil, nil, 1},
		{"a logic row that names the seam and a subject", "bad", true, imports(), nil, 2},
		{"a clean logic package", "words", true, imports(), nil, 0},
		{"a seam package", "seam", true, imports(), nil, 0},
	}
	for _, c := range cases {
		if got := playSubjectProblems(c.dir, c.exists, c.imports, c.below, lists); len(got) != c.want {
			t.Errorf("%s: got %q, want %d problem(s)", c.name, got, c.want)
		}
	}
}

func TestPlayDirs(t *testing.T) {
	t.Parallel()
	got := playDirs(map[string][]string{"talk": nil, "rolls": nil})
	want := []string{"internal/play", "internal/play/rolls", "internal/play/talk", "internal/play/seam"}
	if !slices.Equal(got, want) {
		t.Errorf("playDirs = %q, want %q", got, want)
	}
}

func TestPlayDirsSkipWhatGoIgnores(t *testing.T) {
	t.Parallel()
	file := &fstest.MapFile{Data: []byte("package x")}
	root := fstest.MapFS{
		"internal/play/talk/a.go":            file,
		"internal/play/talk/part/b.go":       file,
		"internal/play/talk/testdata/c.go":   file,
		"internal/play/talk/_old/d.go":       file,
		"internal/play/talk/.cache/e.go":     file,
		"internal/play/testdata/f.go":        file,
		"internal/play/_old/g.go":            file,
		"internal/play/.cache/h.go":          file,
		"internal/play/talk/part/readme.txt": file,
	}
	if got, want := playPackageDirs(t, root), []string{"talk"}; !slices.Equal(got, want) {
		t.Errorf("playPackageDirs = %q, want %q", got, want)
	}
	if got, want := goFilesBelow(t, root, "internal/play/talk"), []string{"internal/play/talk/part/b.go"}; !slices.Equal(got, want) {
		t.Errorf("goFilesBelow = %q, want %q", got, want)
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
