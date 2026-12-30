package scan

import "encoding/json"

// ScanDoc is the JSON document printed by `flagwire scan --json` and written
// to .flagwire/scan.json (spec 6.3.4).
type ScanDoc struct {
	Schema     string      `json:"schema"`
	Module     string      `json:"module"`
	Toggles    []Toggle    `json:"toggles"`
	Candidates []Candidate `json:"candidates"`
	Flags      []FlagUse   `json:"flags"`
}

// Toggle is one environment variable or command-line flag toggle found in
// the module (spec 6.3).
type Toggle struct {
	ID      string   `json:"id"`   // "env:NAME" or "flag:name"
	Kind    string   `json:"kind"` // "env" or "cli-flag"
	Name    string   `json:"name"`
	Boolean bool     `json:"boolean"`
	Via     []string `json:"via"`   // how the toggle is read; sorted, unique
	Reads   []Read   `json:"reads"` // sorted by file, then line
}

// Read is one place where a toggle is read.
type Read struct {
	File string `json:"file"` // module-relative path
	Line int    `json:"line"` // 1-based line of the call or declaration
	Fn   string `json:"func"` // "<pkg>.<Func>" (spec 6.3.4)
	Via  string `json:"via"`  // how this read happens, e.g. "os.Getenv"
}

// Candidate is one route registration or job found in the module (spec
// 6.3.2, 7.1). A route's Kind is "route"; a job's is "job".
type Candidate struct {
	ID        string `json:"id"`      // "route:" + pattern, "job:" + target, with #2, #3 for duplicates
	Kind      string `json:"kind"`    // "route" or "job"
	Pattern   string `json:"pattern"` // e.g. "GET /admin/orders" or "/healthz"
	Method    string `json:"method"`  // "" for a pattern without one
	Path      string `json:"path"`
	Handler   string `json:"handler"` // handler argument as go/types.ExprString
	Via       string `json:"via"`     // "ServeMux.HandleFunc", "http.Handle", "registrar", "route-table"
	File      string `json:"file"`    // module-relative path
	Line      int    `json:"line"`    // 1-based line of the call, or of a table entry's opening brace
	Fn        string `json:"func"`    // "<pkg>.<Func>" or "<pkg>.<RecvType>.<Method>"
	Target    string `json:"-"`       // a job's target (spec 7.1); jobs only
	Anonymous bool   `json:"-"`       // a job's anonymous go func (spec 7.1); jobs only

	// Not serialized: byte offsets of the handler expression in the file,
	// and whether the handler is a function (GateFunc) rather than a
	// http.Handler (Gate). Used by internal/rewrite (S7b). For a job they
	// span the whole go statement, which apply wraps in S11b.
	HandlerOff int  `json:"-"`
	HandlerEnd int  `json:"-"`
	TakesFunc  bool `json:"-"`
}

// route is a Candidate without methods; encoding it marshals the 6.3.2
// fields only and does not call Candidate's MarshalJSON.
type route Candidate

// MarshalJSON writes a job as its own struct and a route as the 6.3.2 fields
// (with "method": "" included, and no target or anonymous). type route has
// no methods, so encoding it does not call MarshalJSON again.
func (c Candidate) MarshalJSON() ([]byte, error) {
	if c.Kind == "job" {
		return json.Marshal(struct {
			ID        string `json:"id"`
			Kind      string `json:"kind"`
			Target    string `json:"target"`
			Anonymous bool   `json:"anonymous"`
			File      string `json:"file"`
			Line      int    `json:"line"`
			Fn        string `json:"func"`
		}{c.ID, c.Kind, c.Target, c.Anonymous, c.File, c.Line, c.Fn})
	}
	return json.Marshal(route(c))
}

// FlagUse is one flag in use in the module (spec 6.3.3): the flag's id,
// which SDK manages it, its key, the value's type, and every use of it.
type FlagUse struct {
	ID   string `json:"id"`  // sdk + ":" + key
	SDK  string `json:"sdk"` // "openfeature", "launchdarkly", "unleash", "flagwire"
	Key  string `json:"key"`
	Type string `json:"type"` // "boolean", "string", "int", "float", "object"
	Uses []Use  `json:"uses"` // sorted by file, then line
}

// Use is one place where a flag is used (spec 6.3.4).
type Use struct {
	File string `json:"file"` // module-relative path
	Line int    `json:"line"` // 1-based line of the call
	Fn   string `json:"func"` // "<pkg>.<Func>" or "<pkg>.<RecvType>.<Method>"
}
