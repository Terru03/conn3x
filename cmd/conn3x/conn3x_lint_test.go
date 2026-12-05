// Copyright (c) The Conn3x Authors
// SPDX-License-Identifier: MPL-2.0

package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/opentofu/opentofu/internal/conn3x/lint"
	"github.com/opentofu/opentofu/internal/conn3x/version"
)

func TestLintExitCodesAndJSON(t *testing.T) {
	dir := t.TempDir()
	write := func(name, src string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	// Only a warning: exit 0.
	write("main.circuit.hcl", "circuit \"c\" {\n  step \"s\" {\n    command {\n      command = \"app bootstrap\"\n    }\n  }\n}\n")
	var out, errOut bytes.Buffer
	if code := runLint([]string{dir}, false, false, &out, &errOut); code != 0 || !strings.Contains(out.String(), "C3X101 command-guard") {
		t.Fatalf("exit %d, out %q, err %q", code, out.String(), errOut.String())
	}
	// An error too: exit 1, and -json lists both.
	write("variables.tf", "variable \"a\" {\n  default = \"0.0.0.0\"\n}\n")
	out.Reset()
	if code := runLint([]string{dir}, true, false, &out, &errOut); code != 1 {
		t.Fatalf("exit %d, out %q", code, out.String())
	}
	var findings []struct {
		Rule struct{ ID string }
		Line int
	}
	if err := json.Unmarshal(out.Bytes(), &findings); err != nil || len(findings) != 2 {
		t.Fatalf("json %q: %v", out.String(), err)
	}
	// Nothing found: an empty JSON array, and exit 0.
	clean := t.TempDir()
	out.Reset()
	if code := runLint([]string{clean}, true, false, &out, &errOut); code != 0 || strings.TrimSpace(out.String()) != "[]" {
		t.Fatalf("exit %d, out %q", code, out.String())
	}
	// No directory is the current one.
	t.Chdir(clean)
	out.Reset()
	if code := runLint(nil, true, false, &out, &errOut); code != 0 || strings.TrimSpace(out.String()) != "[]" {
		t.Fatalf("no dir: exit %d, out %q", code, out.String())
	}
	// A directory that isn't there is an error.
	if code := runLint([]string{filepath.Join(clean, "missing")}, false, false, &out, &errOut); code != 1 || !strings.HasPrefix(errOut.String(), "Error: ") {
		t.Fatalf("missing dir: exit %d, err %q", code, errOut.String())
	}
}

func TestLintSARIF(t *testing.T) {
	dir, clean := t.TempDir(), t.TempDir()
	path := filepath.Join(dir, "subdir", "web #1.circuit.hcl")
	if err := os.Mkdir(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	src := `circuit "web" {
  step "download" {
    download {
      url = "https://example.com/app.tar.gz"
      path = "/tmp/app.tar.gz"
    }
  }
}
`
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	var out, errOut, textOut bytes.Buffer
	if code := runLint([]string{dir}, false, false, &textOut, &errOut); code != 1 {
		t.Fatalf("text exit %d: %s", code, errOut.String())
	}
	if code := runLint([]string{dir, clean}, false, true, &out, &errOut); code != 1 || errOut.Len() != 0 {
		t.Fatalf("SARIF exit %d: %s", code, errOut.String())
	}
	var log sarifLog
	if err := json.Unmarshal(out.Bytes(), &log); err != nil {
		t.Fatalf("SARIF decode: %v", err)
	}
	if log.Version != "2.1.0" || len(log.Runs) != 2 || len(log.Runs[0].Results) != 1 || log.Runs[1].Results == nil || len(log.Runs[1].Results) != 0 {
		t.Fatalf("unexpected SARIF log: %s", out.String())
	}
	run := log.Runs[0]
	driver := run.Tool.Driver
	if driver.Name != "conn3x lint" || driver.Version != version.Version || len(driver.Rules) != len(lint.Rules) {
		t.Fatalf("unexpected driver: %+v", driver)
	}
	for _, rule := range driver.Rules {
		want, ok := lint.Rules[rule.ID]
		if !ok || rule.Name != want.Name || rule.ShortDescription.Text == "" || rule.DefaultConfiguration.Level != want.Severity {
			t.Fatalf("unexpected rule: %+v", rule)
		}
	}
	result := run.Results[0]
	if result.RuleID != "C3X001" || result.Level != lint.Error || len(result.Locations) != 1 || result.Message.Text == "" {
		t.Fatalf("unexpected result: %+v", result)
	}
	loc := result.Locations[0].PhysicalLocation
	if loc.ArtifactLocation.URI != "subdir/web%20%231.circuit.hcl" || run.OriginalURIBaseIDs[loc.ArtifactLocation.URIBaseID].URI == "" {
		t.Fatalf("unexpected artifact location: %+v", loc.ArtifactLocation)
	}
	wantText := fmt.Sprintf("%s:%d:%d: C3X001 ", path, loc.Region.StartLine, loc.Region.StartColumn)
	if !strings.HasPrefix(textOut.String(), wantText) {
		t.Fatalf("expected text location %q in %q", wantText, textOut.String())
	}
	out.Reset()
	if code := runLint([]string{clean}, false, true, &out, &errOut); code != 0 {
		t.Fatalf("clean exit %d: %s", code, errOut.String())
	}
	out.Reset()
	if code := runLint(nil, true, true, &out, &errOut); code != 1 || out.Len() != 0 || !strings.Contains(errOut.String(), "cannot be used together") {
		t.Fatalf("combined flags exit %d, out %q, err %q", code, out.String(), errOut.String())
	}
}
