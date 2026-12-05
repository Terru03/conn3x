// Copyright (c) The Conn3x Authors
// SPDX-License-Identifier: MPL-2.0

package main

import (
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/opentofu/opentofu/internal/command"
	"github.com/opentofu/opentofu/internal/conn3x/lint"
	"github.com/opentofu/opentofu/internal/conn3x/termsafe"
)

func lintCommand() command.Command {
	var dirs []string
	var asJSON, asSARIF bool
	cmd := command.Command{
		Name:  "lint",
		Short: "Check circuits for what the circuit grader marks down",
		Long: `Reads the .hcl, .tf and .sh files in each directory (the current one by default), leaving out examples/ and test/ unless the circuit's own code calls a module there, and reports one line per finding:

  main.circuit.hcl:12:7: C3X001 download-checksum: download step has no sha256, ...

Rules:
` + lintRuleHelp() + `
C3X001 to C3X004 are the circuit grader's checks of a circuit's own code, with the same patterns, so a circuit that lints clean passes them.

A circuit you add with a module block is code you run: its ssh block and its data sources connect when you plan. C3X102 reads the modules your configuration calls, the ones conn3x init fetched included, and reports connection settings they give themselves instead of taking from you. Read a shared circuit before you use it, and pin its ref to a commit, since a tag can be moved.

To keep a finding you've looked at, say why on its line or the line above:

  # conn3x-lint:ignore C3X003 the caller sets listen_address; this is the documented default

Exits 1 when any finding is an error, and 0 otherwise.`,
		GroupID: command.OtherCommandGroup.ID,
	}
	cmd.CommandLine.VariadicArg(&dirs, "DIR")
	cmd.CommandLine.BoolVar(&asJSON, "json", false, "Print the findings as a JSON array.")
	cmd.CommandLine.BoolVar(&asSARIF, "sarif", false, "Print the findings as a SARIF 2.1.0 log.")
	cmd.UsageOverride.Usage = "conn3x [global options] lint [-json | -sarif] [DIR ...]"
	cmd.Run = func(command.Meta) int {
		return runLint(dirs, asJSON, asSARIF, stdout, os.Stderr)
	}
	return cmd
}

func lintRuleHelp() string {
	var help strings.Builder
	for _, id := range slices.Sorted(maps.Keys(lint.Rules)) {
		rule := lint.Rules[id]
		suffix := ""
		if rule.Severity == lint.Warning {
			suffix = " (a warning)"
		}
		fmt.Fprintf(&help, "  %s %-18s %s%s\n", id, rule.Name, rule.Description, suffix)
	}
	return help.String()
}

func runLint(dirs []string, asJSON, asSARIF bool, stdout, stderr io.Writer) int {
	if asJSON && asSARIF {
		fmt.Fprintln(stderr, "Error: -json and -sarif cannot be used together")
		return 1
	}
	if len(dirs) == 0 {
		dirs = []string{"."}
	}
	all := []lint.Finding{}
	var runs []sarifRun
	for _, d := range dirs {
		if asSARIF {
			abs, err := filepath.Abs(d)
			if err != nil {
				fmt.Fprintf(stderr, "Error: %s\n", termsafe.Escape(err.Error()))
				return 1
			}
			d = abs
		}
		found, err := lint.Dir(d)
		if err != nil {
			fmt.Fprintf(stderr, "Error: %s\n", termsafe.Escape(err.Error()))
			return 1
		}
		all = append(all, found...)
		if asSARIF {
			runs = append(runs, newSARIFRun(d, found))
		}
	}
	if asJSON || asSARIF {
		var report any = all
		if asSARIF {
			report = sarifLog{
				Schema:  "https://docs.oasis-open.org/sarif/sarif/v2.1.0/errata01/os/schemas/sarif-schema-2.1.0.json",
				Version: "2.1.0",
				Runs:    runs,
			}
		}
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(report); err != nil {
			fmt.Fprintf(stderr, "Error: %s\n", err)
			return 1
		}
	} else {
		for _, f := range all {
			// A finding quotes the circuit's own text.
			fmt.Fprintln(stdout, termsafe.Escape(f.String()))
		}
	}
	if lint.Failed(all) {
		return 1
	}
	return 0
}
