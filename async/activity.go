package async

// Activity describes the state of an async Value or Request.
// It is a bitfield: zero means empty, and Pending and Loaded
// can be combined.
type Activity uint8

const (
	// Pending indicates that background work is in progress.
	Pending Activity = 1 << iota
	// Loaded indicates that a value has been delivered.
	Loaded
)
