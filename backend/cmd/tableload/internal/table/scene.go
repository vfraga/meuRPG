package table

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"io"
	"mime/multipart"
	"net/http"

	"connectrpc.com/connect"
	"github.com/google/uuid"

	"github.com/PuraFome/meuRPG/backend/cmd/tableload/internal/plan"
	mapsv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/maps/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

const (
	squarePx    = 40
	opacity     = 0xff
	basisPoints = 10000
	mapName     = "Mesa de carga"
)

func opaque(r, g, b uint8) color.RGBA { return color.RGBA{R: r, G: g, B: b, A: opacity} }

// picture draws the map: the floor and the plan's walls.
func picture(walls []plan.Square) ([]byte, error) {
	img := image.NewRGBA(image.Rect(0, 0, plan.Columns*squarePx, plan.Rows*squarePx))
	draw.Draw(img, img.Bounds(), image.NewUniform(opaque(0xa8, 0x97, 0x7a)), image.Point{}, draw.Src)
	wall := image.NewUniform(opaque(0x2e, 0x2a, 0x26))
	for _, w := range walls {
		square := image.Rect(w.Col*squarePx, w.Row*squarePx, (w.Col+1)*squarePx, (w.Row+1)*squarePx)
		draw.Draw(img, square, wall, image.Point{}, draw.Src)
	}
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

// upload sends the picture to the gallery and returns the image's id.
func (t *Table) upload(ctx context.Context, data []byte) (string, error) {
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	// The campaign comes before the file: the server reads them in order.
	err := form.WriteField("campaign_id", t.CampaignID)
	file, ferr := form.CreateFormFile("file", "mesa.png")
	if ferr == nil {
		_, ferr = file.Write(data)
	}
	if failed := errors.Join(err, ferr, form.Close()); failed != nil {
		return "", failed
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, t.Master.base+"/uploads/images", &body)
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", form.FormDataContentType())
	resp, err := t.Master.HTTP.Do(req)
	if err != nil {
		return "", err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusCreated {
		text, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("upload: status %d: %s", resp.StatusCode, text)
	}
	var uploaded struct {
		ID string `json:"id"`
	}
	err = json.NewDecoder(resp.Body).Decode(&uploaded)
	return uploaded.ID, err
}

// buildMap uploads the picture and makes of it a map with a grid, the walls,
// every token and the fog on.
func (t *Table) buildMap(ctx context.Context) error {
	data, err := picture(t.Plan.Walls)
	if err != nil {
		return err
	}
	if t.ImageID, err = t.upload(ctx, data); err != nil {
		return err
	}
	maps := t.Master.Maps()
	created, err := maps.CreateMap(ctx, connect.NewRequest(&mapsv1.CreateMapRequest{
		CampaignId: t.CampaignID, Name: mapName, ImageId: t.ImageID, IdempotencyKey: uuid.NewString(),
	}))
	if err != nil {
		return err
	}
	t.MapID = created.Msg.GetMap().GetId()
	if _, err := maps.SetMapRevealed(ctx, connect.NewRequest(&mapsv1.SetMapRevealedRequest{CampaignId: t.CampaignID, MapId: t.MapID, Revealed: true})); err != nil {
		return err
	}
	if _, err := maps.SetMapGrid(ctx, connect.NewRequest(&mapsv1.SetMapGridRequest{CampaignId: t.CampaignID, MapId: t.MapID, Columns: plan.Columns})); err != nil {
		return err
	}
	if err := t.paintWalls(ctx); err != nil {
		return err
	}
	if err := t.placeTokens(ctx); err != nil {
		return err
	}
	fog, light := true, mapsv1.LightLevel_LIGHT_LEVEL_BRIGHT
	_, err = maps.SetMapFog(ctx, connect.NewRequest(&mapsv1.SetMapFogRequest{CampaignId: t.CampaignID, MapId: t.MapID, FogEnabled: &fog, BaseLight: &light}))
	return err
}

func (t *Table) paintWalls(ctx context.Context) error {
	squares := make([]*mapsv1.MapSquare, 0, len(t.Plan.Walls))
	for _, w := range t.Plan.Walls {
		squares = append(squares, &mapsv1.MapSquare{Col: narrow(w.Col), Row: narrow(w.Row)})
	}
	_, err := t.Master.Maps().PaintMapCells(ctx, connect.NewRequest(&mapsv1.PaintMapCellsRequest{
		CampaignId: t.CampaignID, MapId: t.MapID, Layer: mapsv1.MapLayer_MAP_LAYER_WALL, Value: 1, Squares: squares,
	}))
	return err
}

// narrow converts a number of the plan, which is from 0 to basisPoints.
func narrow(n int) int32 {
	if n < 0 || n > basisPoints {
		return 0
	}
	return int32(n)
}

// middle is the middle of the i-th of n squares, in basis points of the image.
func middle(i, n int) int32 { return narrow(((2*i+1)*basisPoints + n) / (2 * n)) }

// placeTokens puts each character and NPC on its square, the NPCs in sight.
func (t *Table) placeTokens(ctx context.Context) error {
	for i, id := range t.CharacterIDs {
		if err := t.place(ctx, id, t.Plan.PlayerStarts[i]); err != nil {
			return err
		}
	}
	for i, id := range t.NPCIDs {
		if err := t.place(ctx, id, t.Plan.NPCStarts[i]); err != nil {
			return err
		}
		// The master places an NPC hidden.
		if _, err := t.Master.Maps().SetMapTokenHidden(ctx, connect.NewRequest(&mapsv1.SetMapTokenHiddenRequest{
			CampaignId: t.CampaignID, MapId: t.MapID, CharacterId: id,
		})); err != nil {
			return err
		}
	}
	return nil
}

func (t *Table) place(ctx context.Context, characterID string, at plan.Square) error {
	_, err := t.Master.Maps().PlaceMapToken(ctx, connect.NewRequest(&mapsv1.PlaceMapTokenRequest{
		CampaignId: t.CampaignID, MapId: t.MapID, CharacterId: characterID,
		XBp: middle(at.Col, plan.Columns), YBp: middle(at.Row, plan.Rows),
	}))
	return err
}

// session opens the game session and shows the map.
func (t *Table) session(ctx context.Context) error {
	started, err := t.Master.Play().StartGameSession(ctx, connect.NewRequest(&playv1.StartGameSessionRequest{
		CampaignId: t.CampaignID, IdempotencyKey: uuid.NewString(),
	}))
	if err != nil {
		return err
	}
	t.SessionID = started.Msg.GetGameSession().GetId()
	_, err = t.Master.Play().SetCurrentMap(ctx, connect.NewRequest(&playv1.SetCurrentMapRequest{CampaignId: t.CampaignID, MapId: t.MapID}))
	return err
}
