package neptune

// WriteResult is returned by endpoints whose success is conveyed by the
// envelope alone, typically with a nil obj and a human readable message.
type WriteResult struct {
	Success bool
	Msg     string
	// Obj is the raw obj payload when the endpoint returns one.
	Obj []byte
}

// OK reports whether the server accepted the request.
func (r *WriteResult) OK() bool { return r != nil && r.Success }
