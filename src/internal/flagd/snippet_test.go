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

// TestK8sSnippet checks the Kubernetes snippet against the golden file,
// taking the script's own input whole: the flagd file as it is, final
// newline included, and --app glas (spec 7.8, PLAN S18).
func TestK8sSnippet(t *testing.T) {
	content, err := os.ReadFile(goldenDeployRoot + "/k8s-flags.flagd.json")
	if err != nil {
		t.Fatalf("read golden k8s-flags.flagd.json: %v", err)
	}
	got := K8sSnippet("glas", DefaultFlagdImage, content)
	want, err := os.ReadFile(goldenDeployRoot + "/k8s-glas.yaml")
	if err != nil {
		t.Fatalf("read golden k8s-glas.yaml: %v", err)
	}
	if got != string(want) {
		t.Errorf("K8sSnippet mismatch:\ngot:\n%s\nwant:\n%s", got, string(want))
	}
}
