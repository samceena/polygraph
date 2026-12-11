<!-- polygraph-report -->
### Polygraph NetworkPolicy report

**5 findings; 3 high, 1 low, 1 info**

| Severity | Check | Namespace | Resource | Message |
|---|---|---|---|---|
| high | PG001 | shop | `Namespace/shop` | namespace "shop" has 2 workload(s) and no NetworkPolicies |
| high | PG004 | shop | `NetworkPolicy/api` | policy "api": spec.ingress[0] has no "from", so it allows traffic from every source |
| high | PG004 | shop | `NetworkPolicy/api` | policy "api": spec.ingress[1] peer 0 selects every namespace (TCP/80\|443) |
| low | PG003 | shop | `NetworkPolicy/typo` | policy "typo" selects no pods |
| info | PG007 | - | `GlobalNetworkPolicy.projectcalico.org/deny-all` | GlobalNetworkPolicy.projectcalico.org "deny-all" is cluster-wide and not evaluated |

_PG006 is off by default. Enable it with `--enable-checks PG006`._
