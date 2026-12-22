package flagd

import (
	"os"
	"testing"
)

const goldenDeployRoot = "../../../tests/golden/deploy"

// TestComposeSnippet checks the Compose snippet against the golden file,
// taking the script's own input whole: the defaults (spec 7.8, PLAN S18).
func TestComposeSnippet(t *testing.T) {
	got := ComposeSnippet("app", DefaultFlagdImage, "flags.flagd.json")
	want, err := os.ReadFile(goldenDeployRoot + "/compose-app.yaml")
	if err != nil {
		t.Fatalf("read golden compose-app.yaml: %v", err)
	}
	if got != string(want) {
		t.Errorf("ComposeSnippet mismatch:\ngot:\n%s\nwant:\n%s", got, string(want))
	}
}
