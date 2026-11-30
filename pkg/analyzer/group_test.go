package analyzer

import (
	"slices"
	"testing"

	corev1 "k8s.io/api/core/v1"
	networkingv1 "k8s.io/api/networking/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func ns(name string) corev1.Namespace {
	return corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: name}}
}

func policy(namespace, name string) networkingv1.NetworkPolicy {
	return networkingv1.NetworkPolicy{ObjectMeta: metav1.ObjectMeta{Namespace: namespace, Name: name}}
}

func TestGroupByNamespace(t *testing.T) {
	in := Input{
		Namespaces: []corev1.Namespace{
			ns("shop"), ns("empty"),
		},
		NetworkPolicies: []networkingv1.NetworkPolicy{policy("shop", "deny-all")},
		Workloads:       []Workload{{Kind: "Deployment", Name: "api", Namespace: "shop"}},
	}
	views := groupByNamespace(in)
	shop, ok := views["shop"]
	if !ok {
		t.Fatal("expected a view for namespace shop")
	}
	if len(shop.Policies) != 1 || len(shop.Workloads) != 1 {
		t.Errorf("shop got %d policies, %d workloads, want 1, 1", len(shop.Policies), len(shop.Workloads))
	}
	empty, ok := views["empty"]
	if !ok {
		t.Fatalf("expected a view for namespace empty, even with nothing in it")
	}
	if len(empty.Policies) != 0 || len(empty.Workloads) != 0 {
		t.Errorf("empty: expected no policies or workloads")
	}
	if len(views) != 2 {
		t.Errorf("got %d views, want 2 (shop, empty)", len(views))
	}
}

func TestGroupByNamespaceUnknownNamespace(t *testing.T) {
	in := Input{
		Workloads: []Workload{{Kind: "Deployment", Name: "api", Namespace: "orphan"}},
	}
	views := groupByNamespace(in)
	v, ok := views["orphan"]
	if !ok {
		t.Fatalf("expected a view for namespace orphan")
	}
	if len(v.Workloads) != 1 {
		t.Errorf("orphan: got %d workloads, want 1", len(v.Workloads))
	}
}

func TestSortedNamespaceNames(t *testing.T) {
	views := map[string]*namespaceGroupView{"c": {}, "a": {}, "b": {}}
	got := sortedNamespaceNames(views)
	want := []string{"a", "b", "c"}
	if !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}
