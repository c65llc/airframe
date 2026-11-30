// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// Command airframe is the Airframe design-system CLI.
package main

import (
	"os"

	"github.com/c65llc/airframe/internal/cli"
	"github.com/c65llc/airframe/internal/extends"
	"github.com/c65llc/airframe/internal/project"
)

func main() {
	// The CLI has git: a project that extends a base fetches it, here and
	// in the MCP server it starts.
	project.DefaultBase = extends.Source{}
	os.Exit(cli.Main(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}
