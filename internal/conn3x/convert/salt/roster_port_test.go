// Copyright (c) The Conn3x Authors
// SPDX-License-Identifier: MPL-2.0

package salt

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestRosterPortRange(t *testing.T) {
	for _, tc := range []struct{ input, want string }{
		{"1", "1"},
		{"65535", "65535"},
		{"\"022\"", "22"},
		{"0", ""},
		{"65536", ""},
		{"1000000000000000000000", ""},
	} {
		t.Run(tc.input, func(t *testing.T) {
			dir := writeTree(t, map[string]string{
				"top.sls": "base:\n  '*':\n    - common\n",
				"roster":  "web:\n  host: web.example\n  port: " + tc.input + "\n",
			})
			top, err := readTop(dir, filepath.Join(dir, "roster"), "")
			if err != nil {
				t.Fatal(err)
			}
			m := top.minions[0]
			if m.port != tc.want {
				t.Errorf("port = %q, want %q", m.port, tc.want)
			}
			if tc.want == "" && (len(m.review) != 1 || !strings.Contains(m.review[0], "1 through 65535")) {
				t.Errorf("invalid port lacked range review: %v", m.review)
			}
			if tc.want != "" && len(m.review) != 0 {
				t.Errorf("valid port sent to review: %v", m.review)
			}
		})
	}
}
