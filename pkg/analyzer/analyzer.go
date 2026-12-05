// Package analyzer is Polygraph's analysis engine.
package analyzer

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
)

// Analyze runs the selected checks against input and will return their sorted findings. Also, it returns an error if opts names an unknown check, or enables and disables the same one.
func Analyze(in Input, opts Options) ([]Finding, error) {
	checks, err := selectChecks(AllChecks(), opts)
	if err != nil {
		return nil, err
	}

	in = excludeNamespaces(in, opts.ExcludeNamespaces)

	var findings []Finding

	for _, c := range checks {
		findings = append(findings, c.Run(in)...)
	}
	addSources(findings, in)
	sortFindings(findings)
	return findings, nil
}

func selectChecks(all []Check, opts Options) ([]Check, error) {
	known := make(map[string]bool, len(all))
	for _, c := range all {
		known[c.ID()] = true
	}
	disabled, err := idSet(opts.DisabledChecks, known)
	if err != nil {
		return nil, fmt.Errorf("disabled checks: %w", err)
	}
	enabled, err := idSet(opts.EnabledChecks, known)
	if err != nil {
		return nil, fmt.Errorf("enabled checks: %w", err)
	}
	for id := range enabled {
		if disabled[id] {
			return nil, fmt.Errorf("check %s is both enabled and disabled", id)
		}
	}

	var run []Check
	for _, c := range all {
		if (c.DefaultEnabled() && !disabled[c.ID()]) || enabled[c.ID()] {
			run = append(run, c)
		}
	}
	return run, nil
}

func idSet(ids []string, known map[string]bool) (map[string]bool, error) {
	set := make(map[string]bool, len(ids))
	for _, id := range ids {
		id = strings.ToUpper(strings.TrimSpace(id))
		if !known[id] {
			return nil, fmt.Errorf("unknown check ID %q", id)
		}
		set[id] = true
	}
	return set, nil
}

func excludeNamespaces(in Input, exclude []string) Input {
	if len(exclude) == 0 {
		return in
	}
	skip := make(map[string]bool, len(exclude))
	for _, name := range exclude {
		skip[name] = true
	}

	out := in
	out.Namespaces = nil
	for _, n := range in.Namespaces {
		if !skip[n.Name] {
			out.Namespaces = append(out.Namespaces, n)
		}
	}
	out.NetworkPolicies = nil
	for _, p := range in.NetworkPolicies {
		if !skip[p.Namespace] {
			out.NetworkPolicies = append(out.NetworkPolicies, p)
		}
	}
	out.Workloads = nil
	for _, w := range in.Workloads {
		if !skip[w.Namespace] {
			out.Workloads = append(out.Workloads, w)
		}
	}

	out.UnevaluatedPolicies = nil

	for _, u := range in.UnevaluatedPolicies {
		if !skip[u.Namespace] {
			out.UnevaluatedPolicies = append(out.UnevaluatedPolicies, u)
		}
	}
	return out
}

func addSources(findings []Finding, in Input) {
	for i := range findings {
		f := &findings[i]
		var loc SourceLocation
		var ok bool
		switch f.ResourceKind {
		case KindNetworkPolicy:
			loc, ok = in.PolicySources[f.Namespace+"/"+f.ResourceName]
		case KindNamespace:
			loc, ok = in.NamespaceSources[f.ResourceName]
		}
		if ok {
			f.SourceFile, f.SourceLine = loc.File, loc.Line
		}

	}
}

func sortFindings(findings []Finding) {
	slices.SortFunc(findings, func(a, b Finding) int {
		return cmp.Or(
			cmp.Compare(b.Severity, a.Severity),
			cmp.Compare(a.Namespace, b.Namespace),
			cmp.Compare(a.ResourceKind, b.ResourceKind),
			cmp.Compare(a.ResourceName, b.ResourceName),
			cmp.Compare(a.CheckID, b.CheckID),
			cmp.Compare(a.Message, b.Message),
		)
	})
}
