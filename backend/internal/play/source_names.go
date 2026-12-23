package play

import (
	"context"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"

	"github.com/PuraFome/meuRPG/backend/internal/play/sourcenames"
)

// The names of the features of the rolls an answer carries (play/sourcenames says which fields are filled).

// nameSources fills the names of the keys a response carries, with the names the campaign's content gives.
func (s *Service) nameSources(ctx context.Context, campaignID string, res proto.Message) {
	if campaignID == "" || !sourcenames.CanName(res.ProtoReflect().Descriptor()) {
		return
	}
	var found []sourcenames.Found
	sourcenames.Collect(res.ProtoReflect(), &found)
	fieldOf := func(m protoreflect.Message, n protoreflect.Name) protoreflect.FieldDescriptor {
		return m.Descriptor().Fields().ByName(n)
	}
	var namer func(string) string
	for _, f := range found {
		for _, p := range f.Pairs {
			key := f.Msg.Get(fieldOf(f.Msg, p.Key)).String()
			if key == "" {
				continue
			}
			if namer == nil {
				// Read once, and only for an answer that holds a key. The handler's own content read is inside its closed
				// transaction and not handed on, so this asks the live source, which keeps the built content and reads at most
				// the campaign's revision.
				var err error
				if namer, err = s.roster.SourceNames(ctx, nil, campaignID); err != nil {
					s.logger.WarnContext(ctx, "play: cannot read the content names of the rolls", "error", err)
					return
				}
			}
			f.Msg.Set(fieldOf(f.Msg, p.Name), protoreflect.ValueOfString(namer(key)))
		}
	}
}

// sourceNameInterceptor names the features of the rolls an answer carries.
func sourceNameInterceptor(s *Service) connect.UnaryInterceptorFunc {
	return func(next connect.UnaryFunc) connect.UnaryFunc {
		return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
			res, err := next(ctx, req)
			if err != nil || res == nil {
				return res, err
			}
			if msg, ok := res.Any().(proto.Message); ok {
				s.nameSources(ctx, campaignOf(req.Any()), msg)
			}
			return res, err
		}
	}
}
