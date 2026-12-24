package rpcerr

import (
	"errors"

	"connectrpc.com/connect"
)

// finalRefusalError marks the cause of a refusal no later try can pass. It adds nothing to the message and unwraps to the cause.
type finalRefusalError struct{ error }

// Unwrap is the cause the mark is on.
func (f finalRefusalError) Unwrap() error { return f.error }

// Final marks a refusal as one no later try can pass: what waits for it is dropped. The mark goes inside the *connect.Error, since
// FromDB hands on that error and leaves behind whatever wraps it. The wire reads as without it. An error that holds no
// *connect.Error is returned as it came.
func Final(refusal error) error {
	ce, ok := errors.AsType[*connect.Error](refusal)
	if !ok {
		return refusal
	}
	marked := connect.NewError(ce.Code(), finalRefusalError{ce.Unwrap()})
	for _, detail := range ce.Details() {
		marked.AddDetail(detail)
	}
	for key, values := range ce.Meta() {
		marked.Meta()[key] = values
	}
	return marked
}

// IsFinal says the refusal is marked by Final.
func IsFinal(err error) bool {
	_, final := errors.AsType[finalRefusalError](err)
	return final
}

// Refusal says an error is the caller's to fix, not a failure of the server: package play drops a held action only on
// these, and anything else is retried with its transaction.
func Refusal(err error) bool {
	switch connect.CodeOf(err) {
	case connect.CodeInvalidArgument, connect.CodeFailedPrecondition, connect.CodeNotFound, connect.CodePermissionDenied, connect.CodeOutOfRange, connect.CodeAlreadyExists:
		return true
	}
	return IsFinal(err)
}

// FinalIf is Final of a refusal of the caller's when once says what waits for it gets no other try; any other error comes
// back as it is.
func FinalIf(once bool, err error) error {
	if once && Refusal(err) {
		return Final(err)
	}
	return err
}
