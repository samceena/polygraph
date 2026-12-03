package analyzer

import "fmt"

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
