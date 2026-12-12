package main

import (
	"os"

	"github.com/cicd-toolkit/spli/cmd"
)

// Set at build time with -ldflags "-X main.version=... -X main.commit=...".
var (
	version = "0.0.0"
	commit  = "localdev"
)

func main() {
	os.Exit(cmd.Execute(version, commit))
}
