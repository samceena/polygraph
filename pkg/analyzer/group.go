package analyzer

import (
	"sort"

	networkingv1 "k8s.io/api/networking/v1"
)

type namespaceGroupView struct {
	Name      string
	Policies  []networkingv1.NetworkPolicy
	Workloads []Workload
}

func groupByNamespace(in Input) map[string]*namespaceGroupView {
	views := map[string]*namespaceGroupView{}

	get := func(name string) *namespaceGroupView {
		v, ok := views[name]
		if !ok {
			v = &namespaceGroupView{Name: name}
			views[name] = v
		}
		return v
	}

	for _, ns := range in.Namespaces {
		get(ns.Name)
	}
	for _, p := range in.NetworkPolicies {
		v := get(p.Namespace)
		v.Policies = append(v.Policies, p)
	}
	for _, w := range in.Workloads {
		v := get(w.Namespace)
		v.Workloads = append(v.Workloads, w)
	}
	return views
}

func sortedNamespaceNames(views map[string]*namespaceGroupView) []string {
	names := make([]string, 0, len(views))
	for name := range views {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}
