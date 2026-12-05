// Command kubectl-polygraph analyzes Kubernetes NetworkPolicies
package main

import (
	"os"

	"github.com/samceena/polygraph/internal/cli"
)

func main() {
	if err := cli.Execute(); err != nil {
		os.Exit(2)
	}
}
