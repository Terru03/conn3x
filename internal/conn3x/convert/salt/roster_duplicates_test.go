// Copyright (c) The Conn3x Authors
// SPDX-License-Identifier: MPL-2.0

package salt

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestRosterRejectsDuplicateMinionIDs(t *testing.T) {
	dir := writeTree(t, map[string]string{
		"top.sls":    "base:\n  '*':\n    - common\n",
		"roster":     "web: first.example\nweb: second.example\n",
		"common.sls": "package-a:\n  pkg.installed: []\n",
	})
	res, err := ConvertTop(dir, filepath.Join(dir, "roster"), "")
	if err == nil || !strings.Contains(err.Error(), `duplicate minion ID "web"`) ||
		!strings.Contains(err.Error(), "line 2") || !strings.Contains(err.Error(), "line 1") {
		t.Fatalf("wrong duplicate-ID error: %v", err)
	}
	if len(res.HCL) != 0 {
		t.Fatalf("duplicate IDs generated a circuit:\n%s", res.HCL)
	}
}
