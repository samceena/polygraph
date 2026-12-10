# Polygraph
Polygraph is a kubernetes network policy analysis tool. It helps find gaps, enforce rules in CI and report findings in the cluster.

## Purpose
By default, every Pod in Kubernetes can communicate with every other Pod. NetworkPolicies can restrict this, but they're easy to get wrong, and the Kubernetes cluster can accept this without any warning.

## Known Limitations:
- Raw Helm chart templates (files containing `{{ }}`) are skipped and not analyzed. Run `helm template` first and point Polygraph at the rendered YAML.
