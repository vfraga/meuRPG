package table

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"connectrpc.com/connect"

	"github.com/PuraFome/meuRPG/backend/cmd/tableload/internal/plan"
	mapsv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/maps/v1"
	"github.com/PuraFome/meuRPG/backend/gen/meurpg/maps/v1/mapsv1connect"
)

type maps struct {
	mapsv1connect.UnimplementedMapServiceHandler
	fog *mapsv1.SetMapFogRequest
}

func (*maps) CreateMap(context.Context, *connect.Request[mapsv1.CreateMapRequest]) (*connect.Response[mapsv1.CreateMapResponse], error) {
	return connect.NewResponse(&mapsv1.CreateMapResponse{Map: &mapsv1.Map{Id: "m"}}), nil
}

func (*maps) SetMapRevealed(context.Context, *connect.Request[mapsv1.SetMapRevealedRequest]) (*connect.Response[mapsv1.SetMapRevealedResponse], error) {
	return connect.NewResponse(&mapsv1.SetMapRevealedResponse{}), nil
}

func (*maps) SetMapGrid(context.Context, *connect.Request[mapsv1.SetMapGridRequest]) (*connect.Response[mapsv1.SetMapGridResponse], error) {
	return connect.NewResponse(&mapsv1.SetMapGridResponse{}), nil
}

func (*maps) PaintMapCells(context.Context, *connect.Request[mapsv1.PaintMapCellsRequest]) (*connect.Response[mapsv1.PaintMapCellsResponse], error) {
	return connect.NewResponse(&mapsv1.PaintMapCellsResponse{}), nil
}

func (m *maps) SetMapFog(_ context.Context, r *connect.Request[mapsv1.SetMapFogRequest]) (*connect.Response[mapsv1.SetMapFogResponse], error) {
	m.fog = r.Msg
	return connect.NewResponse(&mapsv1.SetMapFogResponse{}), nil
}

func TestTheFogMapIsBrightSoTheWholePartySees(t *testing.T) {
	served := &maps{}
	mux := http.NewServeMux()
	mux.Handle(mapsv1connect.NewMapServiceHandler(served))
	mux.HandleFunc("/uploads/images", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"id":"i"}`))
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	table := &Table{CampaignID: "c", Plan: plan.Plan{}, Master: NewPerson("Mestre", srv.URL, srv.Client())}
	if err := table.buildMap(t.Context()); err != nil {
		t.Fatal(err)
	}
	if !served.fog.GetFogEnabled() || served.fog.GetBaseLight() != mapsv1.LightLevel_LIGHT_LEVEL_BRIGHT {
		t.Errorf("fog = %v", served.fog)
	}
}
