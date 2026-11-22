package main

// Represents an external input to the automation. Replaying the same inputs from the same state should result in the
// same outcome.
type Input struct {
	Timestamp int64
	Key       string
	Value     any
}

type State struct {
	Values map[string]any
}
