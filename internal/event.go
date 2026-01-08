package internal

const (
	ActionExpected = "expected"
	ActionExecuted = "executed"
)

type Event struct {
	Action string `json:"action"`
	Tag    string `json:"tag"`
	Query  string `json:"query"`
	Test   string `json:"test,omitempty"`
}
