package cli

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/config"
	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/llm"
	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/load"
	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/propose"
	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/scan"
)

// runPropose groups the module's findings into proposed features (spec 6.4,
// 7.3). With a configured model and no --no-llm it asks the model, falling
// back to the heuristic after three invalid replies; otherwise the heuristic.
func runPropose(fs *flag.FlagSet, args []string) int {
	dir := fs.Lookup("dir").Value.String()
	jsonOut := fs.Lookup("json").Value.String() == "true"
	noLLM := fs.Lookup("no-llm").Value.String() == "true"

	baseURL, model := "", ""
	if !noLLM {
		configured, err := modelConfigured(dir)
		if err != nil {
			return failf(ExitFail, "%v", err)
		}
		if configured {
			b, m, err := llmTarget(dir)
			if err != nil {
				return failf(ExitFail, "%v", err)
			}
			if b == "" {
				return failf(ExitFail, "no base URL for the model; set base_url in [llm] or FLAGWIRE_LLM_BASE_URL")
			}
			if m == "" {
				return failf(ExitFail, "no model name; set model in [llm] or FLAGWIRE_LLM_MODEL")
			}
			baseURL, model = b, m
		}
	}

	mod, err := load.Load(dir)
	if err != nil {
		return failf(ExitFail, "%v", err)
	}
	if mod.IllTyped > 0 {
		fmt.Fprintf(os.Stderr, "flagwire: warning: %d packages did not type-check; some findings may be missing\n", mod.IllTyped)
	}
	doc, err := scan.BuildDoc(dir, mod)
	if err != nil {
		return failf(ExitFail, "%v", err)
	}

	out := scan.ProposalsDoc{}
	if baseURL != "" {
		feats, ok, err := propose.Ask(baseURL, model, os.Getenv("FLAGWIRE_LLM_API_KEY"), doc)
		if err != nil {
			return failf(ExitFail, "cannot reach the model at %s: %v; run with --no-llm to use the heuristic", llm.PrintableURL(baseURL), err)
		}
		if ok {
			out = scan.ProposalsDoc{Schema: "flagwire.proposals/v1", Source: "llm", Model: model, Features: feats}
		} else {
			warnf("the model's proposals were invalid 3 times; using the heuristic")
			out = scan.ProposeHeuristic(doc)
		}
	} else {
		out = scan.ProposeHeuristic(doc)
	}

	data, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		return failf(ExitFail, "encode proposals: %v", err)
	}
	data = append(data, '\n')
	if err := writeProposalsJSON(dir, data); err != nil {
		return failf(ExitFail, "%v", err)
	}

	if jsonOut {
		os.Stdout.Write(data)
	} else {
		for _, f := range out.Features {
			fmt.Printf("%s  %s\n", f.Key, f.Description)
		}
	}
	return ExitOK
}

// modelConfigured reports whether a model is configured (spec 5.1): an
// [llm] table in flagwire.toml, or FLAGWIRE_LLM_BASE_URL set. It returns
// the Load error for a bad flagwire.toml, printed as is by the caller.
func modelConfigured(dir string) (bool, error) {
	cfg, err := config.Load(dir)
	if err != nil {
		return false, err
	}
	return cfg.ModelConfigured(), nil
}

// llmTarget returns the model's base URL and name, with the
// FLAGWIRE_LLM_BASE_URL and FLAGWIRE_LLM_MODEL environment variables
// overriding the [llm] table (spec 5.1).
func llmTarget(dir string) (baseURL, model string, err error) {
	cfg, err := config.Load(dir)
	if err != nil {
		return "", "", err
	}
	if cfg.LLM != nil {
		baseURL, model = cfg.LLM.BaseURL, cfg.LLM.Model
	}
	if v := os.Getenv("FLAGWIRE_LLM_BASE_URL"); v != "" {
		baseURL = v
	}
	if v := os.Getenv("FLAGWIRE_LLM_MODEL"); v != "" {
		model = v
	}
	return baseURL, model, nil
}

// writeProposalsJSON writes .flagwire/proposals.json with the exact bytes
// printed as JSON, creating .flagwire when it is missing (spec 6.4).
func writeProposalsJSON(dir string, data []byte) error {
	dirPath := filepath.Join(dir, ".flagwire")
	if err := os.MkdirAll(dirPath, 0o755); err != nil {
		return fmt.Errorf("create %s: %w", dirPath, err)
	}
	p := filepath.Join(dirPath, "proposals.json")
	if err := os.WriteFile(p, data, 0o644); err != nil {
		return fmt.Errorf("write %s: %w", p, err)
	}
	return nil
}
