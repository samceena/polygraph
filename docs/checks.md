# Polygraph Checks [Draft - work in progress]

Each check has an ID (`PGxxx`) that will never change or get reused. You can use the IDs with `--disable-checks` and `--enable-checks`.

| ID | Title | Severity | Default | Looks at | Flags when / Description |
|---|---|---|---|---|---|
| [PG001](#pg001) | Namespace has no NetworkPolicies | High | On | Namespace | The namespace runs workloads but has zero NetworkPolicies, so every pod accepts all traffic |
| [PG002](#pg002) | Missing ingress default-deny | Medium | On | Namespace | The namespace has policies, but none selects all pods (`podSelector: {}`) for Ingress. |
| [PG003](#pg003) | Policy selects no pods | Low | On | NetworkPolicy | A non-empty `podSelector` matches no workloads in its namespace (likely a label typo) |
| [PG004](#pg004) | Allow-all rule | High | On | NetworkPolicy | A rule allows all sources/destinations: no `from`/`to`, `namespaceSelector: {}` with no pod selector, or ingress from `0.0.0.0/0` |
| [PG005](#pg005) | Egress to the whole internet | Medium | On | NetworkPolicy | An egress rule allows `0.0.0.0/0` or `::/0` with no `except` |
| [PG006](#pg006) | Missing egress default-deny | Low | **Off** (opt-in) | Namespace | The namespace has policies, but none selects all pods for Egress |
| [PG007](#pg007) | Policy not evaluated | Info | On | Any non-core policy | A Calico, Cilium, AdminNetworkPolicy or AWS policy object exists. Polygraph detects it but doesn't evaluate it, so other findings may be wrong |

**Opt-in checks** are off by default because they are noisy for most teams. Turn one on with `--enable-checks PG006`. PG006 is aimed at regulated environments (for example payments), where restricting outbound traffic is required.

**Severity** is Polygraph's judgement of the risk, each section below explains the reasoning and links to references.

---

<!-- Detailed sections (what it means, why it matters, how to fix, example YAML, references) are written on Day 7. -->

## PG001

*Details coming.*

## PG002
This check is based on the documentation [here](https://kubernetes.io/docs/concepts/security/security-checklist/#network-security). 
> "Default network policies within each namespace, selecting all pods, denying everything, are in place."

Also, an example Network Policy implementation is [here](https://kubernetes.io/docs/concepts/services-networking/network-policies/#default-deny-all-ingress-traffic)

## PG003

*Details coming.*

## PG004

*Details coming.*

## PG005

*Details coming.*

## PG006

*Details coming.*

## PG007

*Details coming.*
