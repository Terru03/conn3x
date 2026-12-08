// Copyright (c) The Conn3x Authors
// SPDX-License-Identifier: MPL-2.0

package salt

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestRosterNotesInheritedLoginDefaults(t *testing.T) {
	dir := writeTree(t, map[string]string{
		"top.sls": "base:\n  '*':\n    - common\n",
		"roster": "explicit:\n  host: explicit.example\n  user: deploy\n  port: 2222\n  priv: /keys/deploy\n" +
			"implicit: implicit.example\n",
		"common.sls": "package-a:\n  pkg.installed: []\n",
	})
	roster := filepath.Join(dir, "roster")
	res, err := ConvertTop(dir, roster, "")
	if err != nil {
		t.Fatal(err)
	}
	var missing int
	for _, note := range res.Notes {
		if strings.Contains(note.Reason, "roster_defaults") {
			missing++
			if note.Task != "minion implicit" || !strings.Contains(note.Reason, "user, port and priv") {
				t.Errorf("unexpected defaults note: %+v", note)
			}
		}
	}
	if missing != 1 {
		t.Fatalf("got %d defaults notes: %+v", missing, res.Notes)
	}
}
