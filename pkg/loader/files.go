// Package loader builds the analyzer.Input from YAML files or a live Cluster.
package loader

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	networkingv1 "k8s.io/api/networking/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"
	utilyaml "k8s.io/apimachinery/pkg/util/yaml"
	"sigs.k8s.io/yaml"

	"github.com/samceena/polygraph/pkg/analyzer"
)

func isYAML(path string) bool {
	ext := filepath.Ext(path)
	return ext == ".yaml" || ext == ".yml"
}

// LoadFiles reads every .yaml/.yml file under the defined paths including files and directories recursively, and returns the objects Polygraph understands as an Input.
func LoadFiles(paths []string) (analyzer.Input, error) {
	in := analyzer.Input{Mode: analyzer.ModeFiles}
	for _, root := range paths {
		err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() || !isYAML(path) {
				return nil
			}
			return loadFile(path, &in)
		})
		if err != nil {
			return analyzer.Input{}, err
		}
	}
	return in, nil
}

func loadFile(path string, in *analyzer.Input) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()

	r := utilyaml.NewYAMLReader(bufio.NewReader(f))
	for doc := 1; ; doc++ {
		data, err := r.Read()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("%s: document %d: %w", path, doc, err)
		}
		if err := addObject(data, in); err != nil {
			return fmt.Errorf("%s: document %d: %w", path, doc, err)
		}
	}
}

var unevaluatedKinds = map[schema.GroupKind]bool{
	{Group: "projectcalico.org", Kind: "GlobalNetworkPolicy"}:     true,
	{Group: "projectcalico.org", Kind: "NetworkPolicy"}:           false,
	{Group: "crd.projectcalico.org", Kind: "GlobalNetworkPolicy"}: true,
	{Group: "crd.projectcalico.org", Kind: "NetworkPolicy"}:       false,
}

func addObject(data []byte, in *analyzer.Input) error {
	var tm metav1.TypeMeta
	if err := yaml.Unmarshal(data, &tm); err != nil {
		return err
	}

	switch tm.APIVersion + "/" + tm.Kind {
	case "v1/Namespace":
		var ns corev1.Namespace
		if err := yaml.Unmarshal(data, &ns); err != nil {
			return fmt.Errorf("decoding Namespace: %w", err)
		}
		in.Namespaces = append(in.Namespaces, ns)
	case "networking.k8s.io/v1/NetworkPolicy":
		var p networkingv1.NetworkPolicy
		if err := yaml.Unmarshal(data, &p); err != nil {
			return fmt.Errorf("decoding NetworkPolicy: %w", err)
		}
		defaultNamespace(&p.ObjectMeta)
		in.NetworkPolicies = append(in.NetworkPolicies, p)
	case "apps/v1/Deployment":
		var d appsv1.Deployment
		if err := yaml.Unmarshal(data, &d); err != nil {
			return fmt.Errorf("decoding Deployment: %w", err)
		}
		defaultNamespace(&d.ObjectMeta)
		in.Workloads = append(in.Workloads, analyzer.Workload{
			Kind:      "Deployment",
			Name:      d.Name,
			Namespace: d.Namespace,
			PodLabels: d.Spec.Template.Labels,
		})
	case "v1/Pod":
		var p corev1.Pod
		if err := yaml.Unmarshal(data, &p); err != nil {
			return fmt.Errorf("decoding Pod: %w", err)
		}
		defaultNamespace(&p.ObjectMeta)
		in.Workloads = append(in.Workloads, analyzer.Workload{
			Kind:      "Pod",
			Name:      p.Name,
			Namespace: p.Namespace,
			PodLabels: p.Labels,
		})
	default:
		gk := schema.FromAPIVersionAndKind(tm.APIVersion, tm.Kind).GroupKind()
		clusterScoped, ok := unevaluatedKinds[gk]
		if !ok {
			slog.Debug("skipping document", "apiVersion", tm.APIVersion, "kind", tm.Kind)
			return nil
		}
		var obj metav1.PartialObjectMetadata
		if err := yaml.Unmarshal(data, &obj); err != nil {
			return fmt.Errorf("decoding %s: %w", gk, err)
		}
		if clusterScoped {
			obj.Namespace = ""
		} else {
			defaultNamespace(&obj.ObjectMeta)
		}
		in.UnevaluatedPolicies = append(in.UnevaluatedPolicies, analyzer.UnevaluatedPolicy{
			APIVersion: tm.APIVersion,
			Kind:       tm.Kind,
			Name:       obj.Name,
			Namespace:  obj.Namespace,
		})
	}
	return nil
}

func defaultNamespace(m *metav1.ObjectMeta) {
	if m.Namespace == "" {
		m.Namespace = "default"
	}
}
