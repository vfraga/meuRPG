package wire_test

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/PuraFome/meuRPG/backend/cmd/tableload/internal/wire"
	"github.com/PuraFome/meuRPG/backend/internal/platform/safego"
)

type fake struct {
	status int
	header http.Header
}

func (f fake) RoundTrip(*http.Request) (*http.Response, error) {
	return &http.Response{StatusCode: f.status, Header: f.header, Body: io.NopCloser(strings.NewReader("x"))}, nil
}

func request(t *testing.T, path, contentType string) *http.Request {
	t.Helper()
	r, err := http.NewRequestWithContext(t.Context(), http.MethodPost, "http://api.test"+path, nil)
	if err != nil {
		t.Fatal(err)
	}
	r.Header.Set("Content-Type", contentType)
	return r
}

func send(t *testing.T, rt http.RoundTripper, r *http.Request) *http.Response {
	t.Helper()
	resp, err := rt.RoundTrip(r)
	if err != nil {
		t.Error(err)
		return nil
	}
	return resp
}

func TestProcedure(t *testing.T) {
	for path, want := range map[string]string{
		"/meurpg.play.v1.PlayService/GetLiveSession": "PlayService/GetLiveSession",
		"/images/5f0c":                "/images/{id}",
		"/images/maps/5f0c/tiles/1/2": "/images/maps/{map}/tiles",
		"/uploads/images":             "/uploads/images",
		"/auth/login":                 "/auth/login",
	} {
		if got := wire.Procedure(path); got != want {
			t.Errorf("Procedure(%q) = %q, want %q", path, got, want)
		}
	}
}

func TestSlotsHoldUntilTheBodyIsClosed(t *testing.T) {
	tr := wire.NewTransport(fake{status: 200, header: http.Header{"X-Request-Id": {"abc"}}}, 1)
	first := send(t, tr, request(t, "/a.v1.S/M", "application/connect+json"))
	done := make(chan struct{})
	safego.Go(nil, "second request", func() {
		defer close(done)
		if resp := send(t, tr, request(t, "/a.v1.S/N", "application/json")); resp != nil {
			_ = resp.Body.Close()
		}
	}, func() {})
	select {
	case <-done:
		t.Fatal("the second request got a slot while the first body was open")
	case <-time.After(30 * time.Millisecond):
	}
	_ = first.Body.Close()
	_ = first.Body.Close() // closing twice frees one slot
	<-done

	s := tr.Stats()
	if s.Slots != 1 || s.PeakSlots != 1 || s.Waited != 1 || s.TotalWait <= 0 || s.MaxWait <= 0 || s.PeakStreams != 1 {
		t.Errorf("stats = %+v", s)
	}
	calls := tr.Calls()
	if len(calls) != 2 || calls[0].Procedure != "S/M" || !calls[0].Stream || calls[0].RequestID != "abc" || calls[0].Outcome != "ok" {
		t.Errorf("calls = %+v", calls)
	}
}

func TestTheTimeAtTheLimitIsCounted(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		tr := wire.NewTransport(fake{status: 200, header: http.Header{}}, 1)
		for range 2 {
			resp := send(t, tr, request(t, "/a.v1.S/M", "application/json"))
			time.Sleep(time.Second)
			_ = resp.Body.Close()
			time.Sleep(time.Second)
		}
		if got := tr.Stats().AtLimit; got != 2*time.Second {
			t.Errorf("all slots taken for %s", got)
		}
	})
}

func TestOutcomeOfARefusal(t *testing.T) {
	tr := wire.NewTransport(fake{status: 429, header: http.Header{}}, 2)
	resp := send(t, tr, request(t, "/uploads/images", "multipart/form-data"))
	_ = resp.Body.Close()
	if got := tr.Calls()[0].Outcome; got != "http 429" {
		t.Errorf("outcome = %q", got)
	}
}

type broken struct{}

func (broken) RoundTrip(*http.Request) (*http.Response, error) { return nil, io.ErrUnexpectedEOF }

func TestATransportErrorFreesTheSlot(t *testing.T) {
	tr := wire.NewTransport(broken{}, 1)
	for range 2 { // the second would block forever on a held slot
		resp, err := tr.RoundTrip(request(t, "/a.v1.S/M", "application/json"))
		if err == nil {
			_ = resp.Body.Close()
			t.Fatal("no error")
		}
	}
	if calls := tr.Calls(); len(calls) != 2 || calls[0].Outcome != "transport error" {
		t.Errorf("calls = %+v", calls)
	}
}

func TestACanceledWaitIsCounted(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		tr := wire.NewTransport(fake{status: 200, header: http.Header{}}, 1)
		first := send(t, tr, request(t, "/a.v1.S/M", "application/connect+json"))
		ctx, cancel := context.WithTimeout(t.Context(), time.Second)
		defer cancel()
		resp, err := tr.RoundTrip(request(t, "/a.v1.S/N", "application/json").WithContext(ctx))
		if err == nil {
			_ = resp.Body.Close()
			t.Fatal("got a slot")
		}
		s := tr.Stats()
		if s.Abandoned != 1 || s.Waited != 1 || s.MaxWait != time.Second || s.TotalWait != time.Second {
			t.Errorf("stats = %+v", s)
		}
		_ = first.Body.Close()
	})
}

func TestTheStreamCountGoesDown(t *testing.T) {
	tr := wire.NewTransport(fake{status: 200, header: http.Header{}}, 4)
	for range 2 {
		resp := send(t, tr, request(t, "/a.v1.S/Watch", "application/connect+json"))
		_ = resp.Body.Close()
	}
	other := send(t, tr, request(t, "/a.v1.S/M", "application/json"))
	_ = other.Body.Close()
	if s := tr.Stats(); s.PeakStreams != 1 || s.PeakSlotStreams != 1 {
		t.Errorf("stats = %+v", s)
	}
}
