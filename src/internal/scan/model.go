package scan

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
	Kind    string   `json:"kind"` // "env" or "flag"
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

// Candidate is one route registration found in the module (spec 6.3.2).
type Candidate struct {
	ID      string `json:"id"`      // "route:" + pattern, with #2, #3 for duplicates
	Kind    string `json:"kind"`    // "route"
	Pattern string `json:"pattern"` // e.g. "GET /admin/orders" or "/healthz"
	Method  string `json:"method"`  // "" for a pattern without one
	Path    string `json:"path"`
	Handler string `json:"handler"` // handler argument as go/types.ExprString
	Via     string `json:"via"`     // "ServeMux.HandleFunc", "http.Handle", "registrar", "route-table"
	File    string `json:"file"`    // module-relative path
	Line    int    `json:"line"`    // 1-based line of the call, or of a table entry's opening brace
	Fn      string `json:"func"`    // "<pkg>.<Func>" or "<pkg>.<RecvType>.<Method>"

	// Not serialized: byte offsets of the handler expression in the file,
	// and whether the handler is a function (GateFunc) rather than a
	// http.Handler (Gate). Used by internal/rewrite (S7b).
	HandlerOff int  `json:"-"`
	HandlerEnd int  `json:"-"`
	TakesFunc  bool `json:"-"`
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
