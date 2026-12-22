package flagd

import (
	"fmt"
	"path/filepath"
	"strings"
)

// DefaultFlagdImage is the --image default for deploy snippet (spec 7.8).
const DefaultFlagdImage = "ghcr.io/open-feature/flagd:v0.18.2"

// composeTemplate is the Compose snippet with one %s per parameter, in
// the order the snippet uses them: the file, the image, the file again in
// the volume, and the app (spec 7.8, tests/golden/deploy/compose-app.yaml).
const composeTemplate = `# flagd serves the flags in %s over OFREP.
# Merge this into your Compose file. flagwire toggle edits the file in place,
# and flagd picks the change up without a restart.
services:
  flagd:
    image: %s
    command: ["start", "--uri", "file:/etc/flagd/flags.flagd.json"]
    volumes:
      - %s:/etc/flagd/flags.flagd.json:ro
  %s:
    environment:
      FLAGWIRE_PROVIDER: ofrep
      FLAGWIRE_OFREP_URL: http://flagd:8016
    depends_on:
      - flagd
`

// ComposeSnippet renders the Compose deploy snippet (spec 7.8): a flagd
// service that mounts the flagd file and the app pointed at flagd. The
// exact text is the golden tests/golden/deploy/compose-app.yaml.
func ComposeSnippet(app, image, file string) string {
	vol := "./" + file
	if filepath.IsAbs(file) {
		vol = file
	}
	return fmt.Sprintf(composeTemplate, file, image, vol, app)
}

// k8sHeadTemplate is the Kubernetes snippet above the flagd file's
// content, with one %s per occurrence of the app name (spec 7.8,
// tests/golden/deploy/k8s-glas.yaml).
const k8sHeadTemplate = `# flagd runs as a sidecar of the app and serves flags.flagd.json over OFREP.
# flagwire toggle KEY on|off --k8s-configmap %s-flags updates the ConfigMap;
# flagd picks the change up without a restart.
apiVersion: v1
kind: ConfigMap
metadata:
  name: %s-flags
data:
  flags.flagd.json: |
`

// k8sTailTemplate is the Kubernetes snippet below the flagd file's
// content, with one %s per parameter: the image, then the app name.
const k8sTailTemplate = `---
# Add to the app's Deployment, under spec.template.spec:
containers:
  - name: flagd
    image: %s
    args: ["start", "--uri", "file:/etc/flagd/flags.flagd.json"]
    ports:
      - name: ofrep
        containerPort: 8016
    volumeMounts:
      - name: flags
        mountPath: /etc/flagd
        readOnly: true
volumes:
  - name: flags
    configMap:
      name: %s-flags
# And in the app's container:
env:
  - name: FLAGWIRE_PROVIDER
    value: ofrep
  - name: FLAGWIRE_OFREP_URL
    value: http://localhost:8016
`

// K8sSnippet renders the Kubernetes deploy snippet (spec 7.8): a
// ConfigMap named <app>-flags holding the flagd file's content, a flagd
// sidecar for the app's Deployment, and the app's env. Each line of the
// content is indented four spaces; the file's final newline does not
// become a line of four spaces.
func K8sSnippet(app, image string, content []byte) string {
	var b strings.Builder
	b.WriteString(fmt.Sprintf(k8sHeadTemplate, app, app))
	for _, line := range contentLines(content) {
		b.WriteString("    " + line + "\n")
	}
	b.WriteString(fmt.Sprintf(k8sTailTemplate, image, app))
	return b.String()
}

// contentLines splits the flagd file's content into its lines, dropping
// the empty piece a final newline leaves so it is not indented on its
// own (spec 7.8).
func contentLines(content []byte) []string {
	lines := strings.Split(string(content), "\n")
	if len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	return lines
}
