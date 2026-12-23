package db

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/PuraFome/meuRPG/backend/internal/platform/logging"
)

// The cost the tracer adds to each statement, with a request to count it and without one.
func BenchmarkTracer(b *testing.B) {
	batch := &pgx.Batch{}
	for range 10 {
		batch.Queue("SELECT 1")
	}
	query := func(ctx context.Context) {
		var tr tracer
		tr.TraceQueryEnd(tr.TraceQueryStart(ctx, nil, pgx.TraceQueryStartData{}), nil, pgx.TraceQueryEndData{})
	}
	for _, bm := range []struct {
		name    string
		request bool
		run     func(context.Context)
	}{
		{"query in a request", true, query},
		{"query outside a request", false, query},
		{"batch of 10", true, func(ctx context.Context) {
			var tr tracer
			tr.TraceBatchEnd(tr.TraceBatchStart(ctx, nil, pgx.TraceBatchStartData{Batch: batch}), nil, pgx.TraceBatchEndData{})
		}},
	} {
		b.Run(bm.name, func(b *testing.B) {
			ctx := context.Background()
			if bm.request {
				ctx = logging.WithRequest(ctx, "id", "")
			}
			b.ReportAllocs()
			for b.Loop() {
				bm.run(ctx)
			}
		})
	}
}
