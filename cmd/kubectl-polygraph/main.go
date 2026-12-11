// Command kubectl-polygraph analyzes Kubernetes NetworkPolicies
package main

import (
	"os"

	"github.com/samceena/polygraph/internal/cli"
)

func main() {
	os.Exit(cli.Execute())
}
