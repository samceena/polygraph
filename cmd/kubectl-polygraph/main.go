// Command kubectl-polygraph analyzes Kubernetes NetworkPolicies
package main

import (
	"os"

	"github.com/samceena/nerion/internal/cli"
)

func main() {
	os.Exit(cli.Execute())
}
