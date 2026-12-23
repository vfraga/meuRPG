// Package page does the reads of one tab with its person's clients, and keeps
// what the browser would: the combat's revision, the current map and the files
// it has downloaded.
package page

import (
	"context"
	"fmt"
	"io"
	"maps"
	"net/http"
	"sync"

	"connectrpc.com/connect"

	"github.com/PuraFome/meuRPG/backend/cmd/tableload/internal/table"
	"github.com/PuraFome/meuRPG/backend/cmd/tableload/internal/tabs"
	campaignsv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/campaigns/v1"
	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	mapsv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/maps/v1"
	notesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/notes/v1"
	"github.com/PuraFome/meuRPG/backend/gen/meurpg/notes/v1/notesv1connect"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1/playv1connect"
	"github.com/PuraFome/meuRPG/backend/internal/platform/safego"
)

// Page is one tab's reads and its browser cache.
type Page struct {
	person      *table.Person
	base        string
	campaignID  string
	characterID string // the player's own
	party       []string

	mu      sync.Mutex
	copy    tabs.Copy
	logSeq  int64
	logGen  int             // how many times the log's position was put back to the start
	fetched map[string]bool // the files in the browser's cache, by URL
}

// New returns the page of a person's tab; characterID is empty for the master.
func New(person *table.Person, baseURL, campaignID, characterID string, party []string) *Page {
	return &Page{person: person, base: baseURL, campaignID: campaignID, characterID: characterID, party: party, fetched: map[string]bool{}}
}

// Copy implements tabs.Page.
func (p *Page) Copy() tabs.Copy {
	p.mu.Lock()
	defer p.mu.Unlock()
	c := p.copy
	c.Combatants, c.Tokens = maps.Clone(c.Combatants), maps.Clone(c.Tokens)
	return c
}

// Advance implements tabs.Page.
func (p *Page) Advance(revision int32, current string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.copy.Revision, p.copy.Current = revision, current
}

// FullLog implements tabs.Page.
func (p *Page) FullLog() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.restartLog()
}

// restartLog puts the log's position back to the start; p.mu is held.
func (p *Page) restartLog() {
	p.logSeq = 0
	p.logGen++
}

// SetMap sets the session's current map, as reading it does.
func (p *Page) SetMap(id string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.copy.MapID = id
}

// Watch opens the session's stream.
func (p *Page) Watch(ctx context.Context) (tabs.Stream, error) {
	stream, err := p.person.Play().WatchGameSession(ctx, connect.NewRequest(&playv1.WatchGameSessionRequest{CampaignId: p.campaignID}))
	if err != nil {
		return nil, err
	}
	return stream, nil
}

// Do implements tabs.Page. A failed read is in the report; the copy stays.
func (p *Page) Do(ctx context.Context, what tabs.Read, id string) bool {
	if what == tabs.Encounter {
		return encounter(ctx, p)
	}
	if read, ok := readers[what]; ok {
		read(ctx, p, id)
	}
	return false
}

// call sends one request and returns the answer, or nil.
func call[Q, A any](ctx context.Context, f func(context.Context, *connect.Request[Q]) (*connect.Response[A], error), q *Q) *A {
	res, err := f(ctx, connect.NewRequest(q))
	if err != nil {
		return nil
	}
	return res.Msg
}

// download gets a file the browser would keep: one it has is not fetched again.
func (p *Page) download(ctx context.Context, url string) {
	p.mu.Lock()
	have := p.fetched[url]
	p.fetched[url] = true
	p.mu.Unlock()
	if have || url == "" {
		return
	}
	if err := p.get(ctx, url); err != nil {
		p.mu.Lock()
		defer p.mu.Unlock()
		delete(p.fetched, url)
	}
}

func (p *Page) get(ctx context.Context, path string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, p.base+path, nil)
	if err != nil {
		return err
	}
	resp, err := p.person.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("GET %s: status %d", path, resp.StatusCode)
	}
	_, err = io.Copy(io.Discard, resp.Body)
	return err
}

func (p *Page) play() playv1connect.PlayServiceClient { return p.person.Play() }

func (p *Page) notes() notesv1connect.NotesServiceClient {
	return notesv1connect.NewNotesServiceClient(p.person.HTTP, p.base, connect.WithProtoJSON())
}

type reader func(context.Context, *Page, string)

var readers = map[tabs.Read]reader{
	tabs.Campaign: func(ctx context.Context, p *Page, _ string) {
		call(ctx, p.person.Campaigns().GetCampaign, &campaignsv1.GetCampaignRequest{CampaignId: p.campaignID})
	},
	tabs.OpenSessions: func(ctx context.Context, p *Page, _ string) {
		call(ctx, p.play().ListOpenGameSessions, &playv1.ListOpenGameSessionsRequest{})
	},
	tabs.LiveSession: liveSession,
	tabs.LeftImages: func(ctx context.Context, p *Page, _ string) {
		call(ctx, p.play().ListLeftImages, &playv1.ListLeftImagesRequest{CampaignId: p.campaignID})
	},
	tabs.Log: combatLog,
	tabs.Scene: func(ctx context.Context, p *Page, _ string) {
		call(ctx, p.play().GetOpenScene, &playv1.GetOpenSceneRequest{CampaignId: p.campaignID})
	},
	tabs.Puzzles: puzzles,
	tabs.Puzzle:  puzzle,
	tabs.Notes: func(ctx context.Context, p *Page, _ string) {
		call(ctx, p.notes().ListNotes, &notesv1.ListNotesRequest{CampaignId: p.campaignID})
		call(ctx, p.notes().ListNoteScenes, &notesv1.ListNoteScenesRequest{CampaignId: p.campaignID})
	},
	tabs.Conversation: func(ctx context.Context, p *Page, _ string) {
		call(ctx, p.play().ListSessionMessages, &playv1.ListSessionMessagesRequest{CampaignId: p.campaignID})
	},
	tabs.Favor: func(ctx context.Context, p *Page, _ string) {
		c := playv1connect.NewFavorServiceClient(p.person.HTTP, p.base, connect.WithProtoJSON())
		call(ctx, c.GetFavor, &playv1.GetFavorRequest{CampaignId: p.campaignID})
	},
	tabs.Traps: func(ctx context.Context, p *Page, _ string) {
		call(ctx, p.play().ListTrapActivity, &playv1.ListTrapActivityRequest{CampaignId: p.campaignID})
		if p.characterID == "" {
			call(ctx, p.play().ListTrapDamages, &playv1.ListTrapDamagesRequest{CampaignId: p.campaignID})
		}
	},
	tabs.TrapDamages: func(ctx context.Context, p *Page, _ string) {
		if p.characterID == "" {
			call(ctx, p.play().ListTrapDamages, &playv1.ListTrapDamagesRequest{CampaignId: p.campaignID})
		}
	},
	tabs.Map:         currentMap,
	tabs.Vision:      vision,
	tabs.Dark:        dark,
	tabs.Counts:      counts,
	tabs.TurnOptions: turnOptions,
	tabs.Contest:     contests,
	tabs.Effects:     effects,
	tabs.Surprise:    surprise,
	tabs.Gear: func(ctx context.Context, p *Page, _ string) {
		p.sheet(ctx, p.characterID)
	},
	tabs.Open:   onOpen,
	tabs.Active: onActive,
	tabs.Image:  func(ctx context.Context, p *Page, url string) { p.download(ctx, url) },
	tabs.Maps: func(ctx context.Context, p *Page, _ string) {
		call(ctx, p.person.Maps().ListMaps, &mapsv1.ListMapsRequest{CampaignId: p.campaignID})
	},
	tabs.TableScreen: func(ctx context.Context, p *Page, _ string) {
		c := playv1connect.NewTableScreenServiceClient(p.person.HTTP, p.base, connect.WithProtoJSON())
		call(ctx, c.GetTableScreen, &playv1.GetTableScreenRequest{CampaignId: p.campaignID})
	},
	tabs.PartyInfo: func(ctx context.Context, p *Page, _ string) {
		call(ctx, p.person.Characters().ListCharacters, &charactersv1.ListCharactersRequest{CampaignId: p.campaignID})
	},
	tabs.Sheet: func(ctx context.Context, p *Page, _ string) {
		p.sheet(ctx, p.characterID)
		casts(ctx, p, "")
	},
	tabs.Casts: casts,
	tabs.HeldRolls: func(ctx context.Context, p *Page, _ string) {
		c := playv1connect.NewResourceServiceClient(p.person.HTTP, p.base, connect.WithProtoJSON())
		call(ctx, c.ListHeldRolls, &playv1.ListHeldRollsRequest{CampaignId: p.campaignID})
	},
	tabs.GroupCheck: func(ctx context.Context, p *Page, _ string) {
		c := playv1connect.NewContestServiceClient(p.person.HTTP, p.base, connect.WithProtoJSON())
		call(ctx, c.GetGroupCheck, &playv1.GetGroupCheckRequest{CampaignId: p.campaignID})
	},
	tabs.FreeRolls: func(ctx context.Context, p *Page, _ string) {
		call(ctx, p.play().ListFreeRolls, &playv1.ListFreeRollsRequest{CampaignId: p.campaignID})
	},
	tabs.Revivify: func(ctx context.Context, p *Page, _ string) {
		c := playv1connect.NewRevivifyServiceClient(p.person.HTTP, p.base, connect.WithProtoJSON())
		call(ctx, c.ListRevivifyRequests, &playv1.ListRevivifyRequestsRequest{CampaignId: p.campaignID})
	},
}

func casts(ctx context.Context, p *Page, _ string) {
	if p.characterID == "" {
		return
	}
	c := playv1connect.NewCastingServiceClient(p.person.HTTP, p.base, connect.WithProtoJSON())
	call(ctx, c.ListSpellCasts, &playv1.ListSpellCastsRequest{CampaignId: p.campaignID, CharacterId: p.characterID})
}

func puzzles(ctx context.Context, p *Page, _ string) {
	c := playv1connect.NewPuzzleServiceClient(p.person.HTTP, p.base, connect.WithProtoJSON())
	if p.characterID == "" {
		call(ctx, c.ListSessionPuzzles, &playv1.ListSessionPuzzlesRequest{CampaignId: p.campaignID})
		return
	}
	call(ctx, c.ListShownPuzzles, &playv1.ListShownPuzzlesRequest{CampaignId: p.campaignID})
}

func puzzle(ctx context.Context, p *Page, id string) {
	c := playv1connect.NewPuzzleServiceClient(p.person.HTTP, p.base, connect.WithProtoJSON())
	if p.characterID == "" {
		call(ctx, c.GetMasterPuzzleRun, &playv1.GetMasterPuzzleRunRequest{CampaignId: p.campaignID, PuzzleId: id})
		return
	}
	call(ctx, c.GetPuzzleRun, &playv1.GetPuzzleRunRequest{CampaignId: p.campaignID, PuzzleId: id})
}

func liveSession(ctx context.Context, p *Page, _ string) {
	res := call(ctx, p.play().GetLiveSession, &playv1.GetLiveSessionRequest{CampaignId: p.campaignID})
	if res == nil {
		return
	}
	p.mu.Lock()
	p.copy.MapID = res.GetCurrentMapId()
	p.mu.Unlock()
	p.download(ctx, res.GetShownImage().GetUrl())
}

func (p *Page) combat() playv1connect.CombatServiceClient {
	return playv1connect.NewCombatServiceClient(p.person.HTTP, p.base, connect.WithProtoJSON())
}

// encounter reads the combat; an answer older than the copy is dropped, as
// the page drops it. It says whether the answer was applied.
func encounter(ctx context.Context, p *Page) bool {
	res := call(ctx, p.combat().GetEncounter, &playv1.GetEncounterRequest{CampaignId: p.campaignID})
	if res == nil {
		return false
	}
	e := res.GetEncounter()
	if e.GetStatus() == playv1.EncounterStatus_ENCOUNTER_STATUS_ENDED {
		e = nil
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if e.GetId() == p.copy.EncounterID && e.GetRevision() < p.copy.Revision {
		return false
	}
	if e.GetId() != p.copy.EncounterID {
		p.restartLog()
	}
	p.copy.EncounterID, p.copy.Revision = e.GetId(), e.GetRevision()
	p.copy.Theatre = e.GetMode() == playv1.EncounterMode_ENCOUNTER_MODE_THEATRE
	p.copy.Setup = e.GetStatus() == playv1.EncounterStatus_ENCOUNTER_STATUS_SETUP
	p.copy.Active = e.GetStatus() == playv1.EncounterStatus_ENCOUNTER_STATUS_ACTIVE
	p.copy.Current, p.copy.Own = e.GetCurrentCombatantId(), ""
	p.copy.Combatants = map[string]bool{}
	for _, c := range e.GetCombatants() {
		p.copy.Combatants[c.GetId()] = true
		if p.characterID != "" && c.GetCharacterId() == p.characterID {
			p.copy.Own = c.GetId()
		}
	}
	return true
}

// combatLog reads the log of an open combat, from where the copy stops.
func combatLog(ctx context.Context, p *Page, _ string) {
	p.mu.Lock()
	id, since, setup, gen := p.copy.EncounterID, p.logSeq, p.copy.Setup, p.logGen
	p.mu.Unlock()
	if id == "" || setup {
		return
	}
	res := call(ctx, p.combat().ListCombatLog, &playv1.ListCombatLogRequest{CampaignId: p.campaignID, EncounterId: id, SinceSeq: since})
	if res == nil {
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if gen == p.logGen { // else the whole log is still to be read
		p.logSeq = max(p.logSeq, res.GetLastSeq())
	}
}

// currentMap reads a map (the current one when id is empty) and its picture.
func currentMap(ctx context.Context, p *Page, id string) {
	if id == "" {
		id = p.Copy().MapID
	}
	if id == "" {
		return
	}
	res := call(ctx, p.person.Maps().GetMap, &mapsv1.GetMapRequest{CampaignId: p.campaignID, MapId: id})
	if res == nil {
		return
	}
	tokens := map[string]bool{}
	for _, t := range res.GetTokens() {
		tokens[t.GetCharacterId()] = true
	}
	p.mu.Lock()
	p.copy.MapID, p.copy.Tokens = id, tokens
	p.mu.Unlock()
	if !res.GetMap().GetFogEnabled() || p.characterID == "" {
		p.download(ctx, res.GetMap().GetImage().GetUrl())
	}
}

// vision is what fog-view.ts reads of a fog map: the vision and the layers,
// for the signed-in person, and for a player the tiles they do not have.
func vision(ctx context.Context, p *Page, _ string) {
	id := p.Copy().MapID
	if id == "" {
		return
	}
	var res *mapsv1.GetMapVisionResponse
	together(
		func() {
			res = call(ctx, p.person.Maps().GetMapVision, &mapsv1.GetMapVisionRequest{CampaignId: p.campaignID, MapId: id})
		},
		func() {
			call(ctx, p.person.Maps().GetMapLayers, &mapsv1.GetMapLayersRequest{CampaignId: p.campaignID, MapId: id})
		},
	)
	if p.characterID == "" || res.GetTilesPath() == "" {
		return
	}
	var downloads []func()
	for _, t := range res.GetTiles() {
		url := fmt.Sprintf("%s%d/%d?r=%d", res.GetTilesPath(), t.GetTx(), t.GetTy(), t.GetRevision())
		downloads = append(downloads, func() { p.download(ctx, url) })
	}
	together(downloads...)
}

// dark is dark-watch.ts's read: who sees nothing where they stand.
func dark(ctx context.Context, p *Page, _ string) {
	if id := p.Copy().MapID; id != "" {
		call(ctx, p.person.Maps().ListCharactersInTheDark, &mapsv1.ListCharactersInTheDarkRequest{CampaignId: p.campaignID, MapId: id})
	}
}

// counts is view-as.ts's: the vision of each character, read as the master.
func counts(ctx context.Context, p *Page, _ string) {
	id := p.Copy().MapID
	if id == "" {
		return
	}
	var all []func()
	for _, character := range p.party {
		all = append(all, func() {
			call(ctx, p.person.Maps().GetMapVision, &mapsv1.GetMapVisionRequest{CampaignId: p.campaignID, MapId: id, AsCharacterId: character})
		})
	}
	together(all...)
}

// together runs each at once and returns when all are done.
func together(each ...func()) {
	var wg sync.WaitGroup
	for _, f := range each {
		wg.Add(1)
		safego.Go(nil, "page read", func() { defer wg.Done(); f() }, func() {})
	}
	wg.Wait()
}
