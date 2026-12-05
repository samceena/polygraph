package analyzer

// The purpose of this interface is to inspect or check inputs and return findings based on what was checked, it'll check against predefined rules.
type Check interface {
	ID() string
	Title() string
	Severity() Severity
	Description() string
	DefaultEnabled() bool
	Run(in Input) []Finding
}

func AllChecks() []Check {
	return []Check{
		noPoliciesCheck{},
		missingIngressDefaultDenyCheck{},
		policySelectsNoPodsCheck{},
		allowAllRuleCheck{},
		egressToInternetCheck{},
		missingEgressDefaultDenyCheck{},
		policyNotEvaluatedCheck{},
	}
}

func newFinding(c Check) Finding {
	return Finding{
		CheckID:  c.ID(),
		Title:    c.Title(),
		Severity: c.Severity(),
	}
}
