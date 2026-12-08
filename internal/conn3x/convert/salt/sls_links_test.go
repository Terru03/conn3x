// Copyright (c) The Conn3x Authors
// SPDX-License-Identifier: MPL-2.0

package salt

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSLSLinksStayInTree(t *testing.T) {
	dir := t.TempDir()
	state := "demo:\n  pkg.installed: []\n"
	real := filepath.Join(dir, "shared.sls")
	if err := os.WriteFile(real, []byte(state), 0600); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ name, target string }{
		{"relative", "shared.sls"},
		{"absolute", real},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := os.Symlink(tc.target, filepath.Join(dir, tc.name+".sls")); err != nil {
				t.Skipf("symlink unavailable: %v", err)
			}
			res, err := Convert(dir, tc.name)
			if err != nil {
				t.Fatal(err)
			}
			if res.Converted != 1 || len(res.Review) != 0 || !strings.Contains(string(res.HCL), `"demo"`) {
				t.Fatalf("converted %d, review %v\n%s", res.Converted, res.Review, res.HCL)
			}
		})
	}
	t.Run("outside tree", func(t *testing.T) {
		external := filepath.Join(t.TempDir(), "other.sls")
		if err := os.WriteFile(external, []byte(state), 0600); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(external, filepath.Join(dir, "external.sls")); err != nil {
			t.Skipf("symlink unavailable: %v", err)
		}
		if _, b, err := find(dir, "external"); b != nil || err == nil || !strings.Contains(err.Error(), "outside the Salt tree") {
			t.Fatalf("outside path did not get a boundary error: %v", err)
		}
	})
}

func TestPillarFollowsInternalSLSLink(t *testing.T) {
	dir := writeTree(t, map[string]string{
		"top.sls":    "base:\n  '*':\n    - linked\n",
		"shared.sls": "sample: linked-value\n",
	})
	if err := os.Symlink("shared.sls", filepath.Join(dir, "linked.sls")); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}
	tp := &top{minions: []*minion{{id: "web1"}}}
	if err := tp.readPillar(dir); err != nil {
		t.Fatal(err)
	}
	if got := tp.pillar.of["web1"]; got == nil || got.data["sample"] != "linked-value" {
		t.Fatalf("pillar: %+v", got)
	}
}
