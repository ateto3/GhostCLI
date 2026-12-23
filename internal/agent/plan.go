package agent

type AttackStep struct {
	Action        string         `json:"action"` // "repeat" o "fuzz"
	Modifications *RequestMod    `json:"modifications,omitempty"`
	Payloads      []string       `json:"payloads,omitempty"`
	Positions     []FuzzPosition `json:"positions,omitempty"`
}

type RequestMod struct {
	Method  string            `json:"method,omitempty"`
	Headers map[string]string `json:"headers,omitempty"`
	Body    string            `json:"body,omitempty"`
}

type FuzzPosition struct {
	Type string `json:"type"` // "param", "header", "body"
	Name string `json:"name,omitempty"`
}

type AttackPlan struct {
	Steps []AttackStep `json:"steps"`
}
