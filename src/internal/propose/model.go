package propose

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/llm"
	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/scan"
)

//go:embed prompts/propose.v1.md
var prompt string

// responseFormat is the strict JSON schema response format (spec 7.3): the
// features array of 6.4, with every property required and nothing extra
// allowed in either object.
const responseFormat = `{"type":"json_schema","json_schema":{"name":"flagwire_proposals","strict":true,"schema":{"type":"object","properties":{"features":{"type":"array","items":{"type":"object","properties":{"key":{"type":"string","pattern":"^[a-z][a-z0-9-]{0,40}$"},"description":{"type":"string"},"candidates":{"type":"array","items":{"type":"string"}},"toggles":{"type":"array","items":{"type":"string"}}},"required":["key","description","candidates","toggles"],"additionalProperties":false}}},"required":["features"],"additionalProperties":false}}}`

// timeout is how long one request to the model may take (spec 7.3: a local
// model thinks before it answers).
var timeout = 5 * time.Minute

// maxRequests is how many times Ask asks the model (spec 7.3).
const maxRequests = 3

// sentDoc builds the document the model sees (spec 7.3): the candidates
// without the anonymous jobs (spec 6.4, rule 2) and only the boolean env
// toggles, with an empty flags list. It leaves doc untouched, so the
// heuristic fallback still sees the full document.
func sentDoc(doc scan.ScanDoc) scan.ScanDoc {
	candidates := make([]scan.Candidate, 0, len(doc.Candidates))
	for _, c := range doc.Candidates {
		if c.Kind != "job" || !c.Anonymous {
			candidates = append(candidates, c)
		}
	}
	toggles := make([]scan.Toggle, 0, len(doc.Toggles))
	for _, t := range doc.Toggles {
		if t.Kind == "env" && t.Boolean {
			toggles = append(toggles, t)
		}
	}
	return scan.ScanDoc{
		Schema:     doc.Schema,
		Module:     doc.Module,
		Toggles:    toggles,
		Candidates: candidates,
		Flags:      []scan.FlagUse{},
	}
}

// Ask asks the model at baseURL for the features of doc (spec 7.3). It
// sends the prompt as a system message and the sent document as the user
// message; when a reply is invalid it asks again with the conversation so
// far, the reply as an assistant message, and the problems each on their own
// line in a new user message, at most maxRequests times. It returns the
// features of the first valid reply, ok false when every reply was invalid,
// and a non-nil err when the model cannot be reached, including a timeout.
func Ask(baseURL, model, apiKey string, doc scan.ScanDoc) (features []scan.Feature, ok bool, err error) {
	sent := sentDoc(doc)
	user, err := json.Marshal(sent)
	if err != nil {
		return nil, false, fmt.Errorf("build the sent document: %w", err)
	}
	messages := []llm.Message{
		{Role: "system", Content: prompt},
		{Role: "user", Content: string(user)},
	}
	for i := 0; i < maxRequests; i++ {
		ctx, cancel := context.WithTimeout(context.Background(), timeout)
		content, err := llm.Chat(ctx, baseURL, apiKey, llm.Request{
			Model:          model,
			Temperature:    0,
			Messages:       messages,
			ResponseFormat: json.RawMessage(responseFormat),
		})
		cancel()
		if errors.Is(err, context.DeadlineExceeded) {
			err = fmt.Errorf("no answer in %s", timeout)
		}
		if err != nil {
			return nil, false, err
		}
		features, problems := Validate(sent, content)
		if len(problems) == 0 {
			return features, true, nil
		}
		messages = append(messages,
			llm.Message{Role: "assistant", Content: content},
			llm.Message{Role: "user", Content: strings.Join(problems, "\n")},
		)
	}
	return nil, false, nil
}
