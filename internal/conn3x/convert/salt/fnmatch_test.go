// Copyright (c) The Conn3x Authors
// SPDX-License-Identifier: MPL-2.0

package salt

import "testing"

func TestFnmatchLiteralCharacters(t *testing.T) {
	for _, tc := range []struct {
		pattern, name string
		want          bool
	}{
		{"caf\u00e9*", "caf\u00e9-notes", true},
		{"caf?", "caf\u00e9", true},
		{"note[^ab]", "note^", true},
		{"note[^ab]", "notec", false},
		{"note[]]", "note]", true},
		{"note[!]]", "noteb", true},
		{"note[!]]", "note]", false},
		{"note[]", "note[]", true},
		{"nested/*", "nested/sub/note", true},
	} {
		if got := fnmatch(tc.pattern, tc.name); got != tc.want {
			t.Errorf("fnmatch(%q, %q) = %t, want %t", tc.pattern, tc.name, got, tc.want)
		}
	}
}
