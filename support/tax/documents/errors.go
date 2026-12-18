package documents

type InputError struct {
	Message string
	Err     error
}

func (e *InputError) Error() string { return "documents: " + e.Message + ": " + e.Err.Error() }

func (e *InputError) Unwrap() error { return e.Err }

type RefusedError struct{ Err error }

func (e *RefusedError) Error() string { return "documents: refused: " + e.Err.Error() }

func (e *RefusedError) Unwrap() error { return e.Err }
