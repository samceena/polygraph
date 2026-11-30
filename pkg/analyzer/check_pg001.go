package analyzer

import "fmt"

// noPolicies is PG001, this is when a namespace runs workloads like Pods, cronjobs but has no NetworkPolicy
type noPoliciesCheck struct{}

func (noPoliciesCheck) ID() string           { return "PG001" }
func (noPoliciesCheck) Title() string        { return "Namespace has no NetworkPolicies" }
func (noPoliciesCheck) Severity() Severity   { return SeverityHigh }
func (noPoliciesCheck) DefaultEnabled() bool { return true }
func (noPoliciesCheck) Description() string {
	return "The Pods in a namespace with no NetworkPolicies are non-isolated, meaning they can accept traffic from any Pod in the cluster and send traffic anywhere"
}

func (c noPoliciesCheck) Run(in Input) []Finding {
	views := groupByNamespace(in)
	var findings []Finding
	for _, name := range sortedNamespaceNames(views) {
		v := views[name]
		if len(v.Workloads) == 0 || len(v.Policies) > 0 {
			continue
		}
		f := newFinding(c)
		f.Namespace = name
		f.ResourceKind = "Namespace"
		f.ResourceName = name
		f.Message = fmt.Sprintf("namespace %q has %d workload(s) and no NetworkPolicies", name, len(v.Workloads))
		f.Recommendation = "Add a default-deny ingress policy, then allow only the traffic each workload needs."
		f.Remediation = defaultDenyIngressYAML(name)
		findings = append(findings, f)
	}
	return findings
}

func defaultDenyIngressYAML(ns string) string {
	return fmt.Sprintf(`apiVersion: networking.k8s.io/v1
  kind: NetworkPolicy
  metadata:
    name: default-deny-ingress
    namespace: %s
  spec:
    podSelector: {}
    policyTypes: [Ingress]
	`, ns)
}
