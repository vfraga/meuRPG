package sight

// Book keeps what was read about each subject, read once and only when asked. Err is the first failed read, after which
// nothing more is read and the answers are zero.
type Book[S, V any] struct {
	read func(S) (V, error)
	kept map[string]V
	Err  error
}

// NewBook is a Book that reads with read.
func NewBook[S, V any](read func(S) (V, error)) *Book[S, V] {
	return &Book[S, V]{read: read, kept: map[string]V{}}
}

// Of is what the book has of the subject under the key.
func (b *Book[S, V]) Of(key string, subject S) V {
	v, ok := b.kept[key]
	if !ok && b.Err == nil {
		v, b.Err = b.read(subject)
		b.kept[key] = v
	}
	return v
}
