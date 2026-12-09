// Package loader builds the analyzer.Input from YAML files or a live Cluster.
package loader

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/samceena/polygraph/pkg/analyzer"
)

// writeFile creates dir/name with content (making parent dirs) and returns its path.
func writeFile(t *testing.T, dir, name, content string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

const coreKindsYAML = `apiVersion: v1
kind: Namespace
metadata:
  name: shop
---
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: deny
  namespace: shop
spec:
  podSelector: {}
---
apiVersion: apps/v1
kind: Deployment
metadata:
  name: api
  namespace: shop
spec:
  selector:
    matchLabels: {app: api}
  template:
    metadata:
      labels: {app: api}
---
apiVersion: v1
kind: Pod
metadata:
  name: debug
  labels: {app: debug}
---
apiVersion: apps/v1
kind: StatefulSet
metadata:
  name: db
spec:
  template:
    metadata:
      labels: {app: db}
---
apiVersion: apps/v1
kind: DaemonSet
metadata:
  name: agent
spec:
  template:
    metadata:
      labels: {app: agent}
---
apiVersion: apps/v1
kind: ReplicaSet
metadata:
  name: web-rs
spec:
  template:
    metadata:
      labels: {app: web-rs}
---
apiVersion: batch/v1
kind: Job
metadata:
  name: migrate
spec:
  template:
    metadata:
      labels: {app: migrate}
---
apiVersion: batch/v1
kind: CronJob
metadata:
  name: report
spec:
  jobTemplate:
    metadata:
      labels: {tier: job-level}
    spec:
      template:
        metadata:
          labels: {app: report}
`

func TestLoadFilesCoreKinds(t *testing.T) {
	path := writeFile(t, t.TempDir(), "app.yaml", coreKindsYAML)

	in, err := LoadFiles([]string{path})
	if err != nil {
		t.Fatal(err)
	}

	if in.Mode != analyzer.ModeFiles {
		t.Errorf("Mode = %v, want ModeFiles", in.Mode)
	}
	if len(in.Namespaces) != 1 || in.Namespaces[0].Name != "shop" {
		t.Errorf("Namespaces = %+v, want one named shop", in.Namespaces)
	}
	if len(in.NetworkPolicies) != 1 || in.NetworkPolicies[0].Name != "deny" {
		t.Errorf("NetworkPolicies = %+v, want one named deny", in.NetworkPolicies)
	}

	// Look workloads up by kind so the assertions don't depend on document order.
	byKind := map[string]analyzer.Workload{}
	for _, w := range in.Workloads {
		byKind[w.Kind] = w
	}

	tests := []struct {
		kind, name, namespace, app string
	}{
		{"Deployment", "api", "shop", "api"},
		// Workloads without metadata.namespace must get "default".
		{"Pod", "debug", "default", "debug"},
		{"StatefulSet", "db", "default", "db"},
		{"DaemonSet", "agent", "default", "agent"},
		{"ReplicaSet", "web-rs", "default", "web-rs"},
		{"Job", "migrate", "default", "migrate"},
		// CronJob pod labels live in spec.jobTemplate.spec.template, not on the Job template.
		{"CronJob", "report", "default", "report"},
	}
	if len(in.Workloads) != len(tests) {
		t.Fatalf("got %d workloads, want %d: %+v", len(in.Workloads), len(tests), in.Workloads)
	}
	for _, tt := range tests {
		t.Run(tt.kind, func(t *testing.T) {
			w, ok := byKind[tt.kind]
			if !ok {
				t.Fatalf("no %s workload loaded", tt.kind)
			}
			if w.Name != tt.name || w.Namespace != tt.namespace || w.PodLabels["app"] != tt.app {
				t.Errorf("got %+v, want name=%s namespace=%s app=%s", w, tt.name, tt.namespace, tt.app)
			}
		})
	}

	if _, ok := byKind["CronJob"].PodLabels["tier"]; ok {
		t.Errorf("CronJob PodLabels = %v: took the Job template labels, want the pod template labels",
			byKind["CronJob"].PodLabels)
	}
}

const nonCoreYAML = `apiVersion: projectcalico.org/v3
kind: NetworkPolicy
metadata:
  name: allow-web
---
apiVersion: projectcalico.org/v3
kind: GlobalNetworkPolicy
metadata:
  name: deny-metadata
  namespace: shop
---
apiVersion: v1
kind: ConfigMap
metadata:
  name: settings
`

func TestLoadFilesUnevaluatedPolicies(t *testing.T) {
	path := writeFile(t, t.TempDir(), "calico.yaml", nonCoreYAML)
	in, err := LoadFiles([]string{path})
	if err != nil {
		t.Fatal(err)
	}
	if len(in.NetworkPolicies) != 0 {
		t.Errorf("Calico NetworkPolicy must not be decoded as a core one: %+v", in.NetworkPolicies)
	}
	if len(in.UnevaluatedPolicies) != 2 {
		t.Fatalf("got %d unevaluated policies, want 2: %+v", len(in.UnevaluatedPolicies), in.UnevaluatedPolicies)
	}

	np, gnp := in.UnevaluatedPolicies[0], in.UnevaluatedPolicies[1]
	if np.Kind != "NetworkPolicy" || np.Namespace != "default" {
		t.Errorf("Calico NetworkPolicy = %+v, want namespace \"default\"", np)
	}
	if gnp.Kind != "GlobalNetworkPolicy" || gnp.Namespace != "" {
		t.Errorf("GlobalNetworkPolicy = %+v, want empty namespace (cluster-scoped)", gnp)
	}
}

func TestLoadFilesWalksDirectories(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "a/one.yaml", "apiVersion: v1\nkind: Namespace\nmetadata:\n  name: one\n")
	writeFile(t, dir, "a/b/two.yml", "apiVersion: v1\nkind: Namespace\nmetadata:\n name: two\n")
	writeFile(t, dir, "a/README.md", "this: is: not: yaml")

	in, err := LoadFiles([]string{dir})
	if err != nil {
		t.Fatal(err)
	}
	if len(in.Namespaces) != 2 {
		t.Errorf("got %d namespaces, want 2 (README.md must be skipped): %+v", len(in.Namespaces), in.Namespaces)
	}
}

func TestLoadFilesErrors(t *testing.T) {
	t.Run("missing path", func(t *testing.T) {
		if _, err := LoadFiles([]string{filepath.Join(t.TempDir(), "nope")}); err ==
			nil {
			t.Fatal("want an error for a path that does not exist")
		}
	})

	t.Run("malformed known kind names file and document", func(t *testing.T) {
		content := "apiVersion: v1\nkind: Namespace\nmetadata:\n name: ok\n---\napiVersion: v1\nkind: Namespace\nmetadata:\n name: [not, a, string]\n"
		path := writeFile(t, t.TempDir(), "bad.yaml", content)

		_, err := LoadFiles([]string{path})
		if err == nil {
			t.Fatal("want an error for a malformed Namespace")
		}
		for _, want := range []string{"bad.yaml", "decoding Namespace"} {
			if !strings.Contains(err.Error(), want) {
				t.Errorf("error %q should contain %q", err, want)
			}
		}
	})
}

func TestSplitDocuments(t *testing.T) {
	content := `# leading comment
---
apiVersion: v1
kind: Namespace
--- # second document

# a note
kind: Pod
---
---
`

	docs := splitDocuments([]byte(content))
	if len(docs) != 2 {
		t.Fatalf("got %d documents, want 2 (empty ones are skipped): %+v", len(docs), docs)
	}
	if docs[0].line != 3 || docs[1].line != 8 {
		t.Errorf("start lines = %d, %d; want 3, 8", docs[0].line, docs[1].line)
	}
	if !strings.Contains(string(docs[1].data), "kind: Pod") {
		t.Errorf("second document = %q, want it to contain kind: Pod", docs[1].data)
	}
}

func TestLoadFilesSourceLocations(t *testing.T) {
	path := writeFile(t, t.TempDir(), "app.yaml", coreKindsYAML)

	in, err := LoadFiles([]string{path})
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name     string
		got      analyzer.SourceLocation
		wantLine int
	}{
		{"Namespace shop", in.NamespaceSources["shop"], 1},
		{"NetworkPolicy shop/deny", in.PolicySources["shop/deny"], 6},
		{"Deployment api", in.Workloads[0].Source, 14},
		{"Pod debug", in.Workloads[1].Source, 26},
	}
	for _, tt := range tests {
		if tt.got.File != path || tt.got.Line != tt.wantLine {
			t.Errorf("%s: source = %+v, want %s:%d", tt.name, tt.got, path, tt.wantLine)
		}
	}
}

const listYAML = `apiVersion: v1
kind: Namespace
metadata:
  name: shop
---
apiVersion: v1
kind: List
items:
- apiVersion: apps/v1
  kind: Deployment
  metadata:
    name: api
    namespace: shop
  spec:
    template:
      metadata:
        labels: {app: api}
- apiVersion: networking.k8s.io/v1
  kind: NetworkPolicy
  metadata:
    name: deny
    namespace: shop
  spec:
    podSelector: {}
- apiVersion: v1
  kind: List
  items:
  - apiVersion: v1
    kind: Pod
    metadata:
      name: debug
      namespace: shop
      labels: {app: debug}
`

func TestLoadFilesList(t *testing.T) {
	path := writeFile(t, t.TempDir(), "snapshot.yaml", listYAML)

	in, err := LoadFiles([]string{path})
	if err != nil {
		t.Fatal(err)
	}

	const listLine = 6 // the line where "apiVersion: v1 / kind: List" starts

	if len(in.Namespaces) != 1 || in.Namespaces[0].Name != "shop" {
		t.Errorf("Namespaces = %+v, want one named shop", in.Namespaces)
	}

	if len(in.NetworkPolicies) != 1 || in.NetworkPolicies[0].Name != "deny" {
		t.Fatalf("NetworkPolicies = %+v, want one named deny from the List", in.NetworkPolicies)
	}
	if got := in.PolicySources["shop/deny"]; got.Line != listLine {
		t.Errorf("NetworkPolicy source = %+v, want line %d (the List's line)", got, listLine)
	}

	if len(in.Workloads) != 2 {
		t.Fatalf("got %d workloads, want 2 (Deployment + Pod from the nested List): %+v",
			len(in.Workloads), in.Workloads)
	}
	byKind := map[string]analyzer.Workload{}
	for _, w := range in.Workloads {
		byKind[w.Kind] = w
	}
	if d := byKind["Deployment"]; d.Name != "api" || d.PodLabels["app"] != "api" || d.Source.Line != listLine {
		t.Errorf("Deployment = %+v, want api with app=api on line %d", d, listLine)
	}
	if p := byKind["Pod"]; p.Name != "debug" || p.Source.Line != listLine {
		t.Errorf("Pod from nested List = %+v, want debug on line %d", p, listLine)
	}
}

func TestLoadFilesListBadItem(t *testing.T) {
	content := "apiVersion: v1\nkind: List\nitems:\n- apiVersion: apps/v1\n  kind:  Deployment\n  metadata:\n    name: [not, a, string]\n"
	path := writeFile(t, t.TempDir(), "bad.yaml", content)

	_, err := LoadFiles([]string{path})
	if err == nil || !strings.Contains(err.Error(), "list item 0") {
		t.Fatalf("err = %v, want an error naming list item 0", err)
	}
}
