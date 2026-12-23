package db

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/PuraFome/meuRPG/backend/internal/platform/logging"
)

// tracer records on the request's log fields what the request asks of the database: the statements sent and the time
// spent waiting, a connection from the pool included. It reads no statement and no argument.
//
// It is no pgx.CopyFromTracer: pgx does not end the trace of a copy that fails at the description of its statement,
// and nothing in the app copies.
type tracer struct{}

var (
	_ pgx.QueryTracer       = tracer{}
	_ pgx.BatchTracer       = tracer{}
	_ pgxpool.AcquireTracer = tracer{}
)

type endKey struct{}

// startWait is ctx carrying the end of the wait that begins, or ctx itself when the wait counts nowhere.
func startWait(ctx context.Context, queries int) context.Context {
	end := logging.StartDBWait(ctx, queries)
	if end == nil {
		return ctx
	}
	return context.WithValue(ctx, endKey{}, end)
}

func endWait(ctx context.Context) {
	if end, ok := ctx.Value(endKey{}).(func()); ok {
		end()
	}
}

// TraceQueryStart implements pgx.QueryTracer. BEGIN, COMMIT and ROLLBACK come through here too.
func (tracer) TraceQueryStart(ctx context.Context, _ *pgx.Conn, _ pgx.TraceQueryStartData) context.Context {
	return startWait(ctx, 1)
}

// TraceQueryEnd implements pgx.QueryTracer.
func (tracer) TraceQueryEnd(ctx context.Context, _ *pgx.Conn, _ pgx.TraceQueryEndData) { endWait(ctx) }

// TraceBatchStart implements pgx.BatchTracer.
func (tracer) TraceBatchStart(ctx context.Context, _ *pgx.Conn, data pgx.TraceBatchStartData) context.Context {
	return startWait(ctx, data.Batch.Len())
}

// TraceBatchQuery implements pgx.BatchTracer: the statements were counted at the start.
func (tracer) TraceBatchQuery(context.Context, *pgx.Conn, pgx.TraceBatchQueryData) {}

// TraceBatchEnd implements pgx.BatchTracer.
func (tracer) TraceBatchEnd(ctx context.Context, _ *pgx.Conn, _ pgx.TraceBatchEndData) { endWait(ctx) }

// TraceAcquireStart implements pgxpool.AcquireTracer.
func (tracer) TraceAcquireStart(ctx context.Context, _ *pgxpool.Pool, _ pgxpool.TraceAcquireStartData) context.Context {
	return startWait(ctx, 0)
}

// TraceAcquireEnd implements pgxpool.AcquireTracer.
func (tracer) TraceAcquireEnd(ctx context.Context, _ *pgxpool.Pool, _ pgxpool.TraceAcquireEndData) {
	endWait(ctx)
}
