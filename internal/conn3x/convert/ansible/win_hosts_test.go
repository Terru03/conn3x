// Copyright (c) The Conn3x Authors
// SPDX-License-Identifier: MPL-2.0

package ansible

import (
	"regexp"
	"strings"
	"testing"
)

const winHostsTask = "ansible.windows.win_hosts: "

func TestWinHostsConverted(t *testing.T) {
	for task, want := range map[string][]string{
		"{state: present, canonical_name: db.lab.test, ip_address: 10.0.0.5}": {
			"windows_line {", `path   = "C:\\Windows\\System32\\drivers\\etc\\hosts"`,
			`line   = "10.0.0.5 db.lab.test"`, `regexp = "(?i)^\\s*[0-9]{1,3}(?:\\.[0-9]{1,3}){3}\\s+db\\.lab\\.test(\\s|$)"`,
			"takes the name and the aliases off any other line",
		},
		"{canonical_name: db.lab.test, ip_address: 10.0.0.5, aliases: [db, db1], action: set}": {
			`line   = "10.0.0.5 db.lab.test db db1"`,
		},
		"{canonical_name: db.lab.test, ip_address: '::1', aliases: db}": {
			`line   = "::1 db.lab.test db"`, `regexp = "(?i)^\\s*[0-9a-f:.]*:[0-9a-f:.]*\\s+db\\.lab\\.test(\\s|$)"`,
		},
		"{state: absent, canonical_name: db.lab.test, ip_address: 10.0.0.5}": {
			`state  = "absent"`, `regexp = "(?i)^\\s*10\\.0\\.0\\.5\\s+db\\.lab\\.test(\\s|$)"`,
		},
		"{state: absent, ip_address: 10.0.0.5}": {
			`state  = "absent"`, `regexp = "(?i)^\\s*10\\.0\\.0\\.5(\\s|$)"`,
		},
		"{state: absent, canonical_name: db.lab.test}": {
			`state  = "absent"`, `regexp = "(?i)^\\s*[^\\s#]\\S*\\s+db\\.lab\\.test(\\s|$)"`,
		},
	} {
		res := convertString(t, "- hosts: windows\n  tasks:\n    - "+winHostsTask+task+"\n")
		if res.Converted != 1 {
			t.Errorf("%s: converted %d, review %+v", task, res.Converted, res.Review)
			continue
		}
		for _, w := range want {
			if !strings.Contains(string(res.HCL), w) {
				t.Errorf("%s: want %s in:\n%s", task, w, res.HCL)
			}
		}
	}
}

func TestWinHostsLeftForAPerson(t *testing.T) {
	for task, reason := range map[string]string{
		"{state: absent}": "empties the hosts file",
		"{canonical_name: db.lab.test, ip_address: 10.0.0.5, action: add}":      "action add",
		"{canonical_name: db.lab.test, ip_address: 10.0.0.5, action: remove}":   "action remove",
		"{canonical_name: db.lab.test, ip_address: 10.0.0.999}":                 "isn't an IP address",
		"{canonical_name: db.lab.test, ip_address: not-an-ip}":                  "isn't an IP address",
		"{canonical_name: db.lab.test}":                                         "has no ip_address",
		"{ip_address: 10.0.0.5}":                                                "has no canonical_name",
		"{canonical_name: 'db lab', ip_address: 10.0.0.5}":                      "one name",
		"{canonical_name: db.lab.test, ip_address: 10.0.0.5, aliases: ['a b']}": "one name",
	} {
		res := convertString(t, "- hosts: windows\n  tasks:\n    - "+winHostsTask+task+"\n")
		if res.Converted != 0 || len(res.Review) != 1 || !strings.Contains(res.Review[0].Reason, reason) {
			t.Errorf("%s: converted %d, review %+v, want reason %q", task, res.Converted, res.Review, reason)
		}
	}
}

// The step's regexp has to pick the lines Ansible's win_hosts treats as the
// entry: same address family, same name in any case, and never a comment.
func TestWinHostsRegexpMatchesLines(t *testing.T) {
	lines := []string{
		"10.0.0.5 db.lab.test",
		"10.0.0.9  DB.LAB.TEST old",
		"\t10.0.0.7\tdb.lab.test",
		"# 10.0.0.5 db.lab.test",
		"#10.0.0.5 db.lab.test",
		"::1 db.lab.test",
		"10.0.0.5 db.lab.testing",
		"10.0.0.5 other.lab.test",
	}
	for _, tc := range []struct {
		ip, name string
		want     []bool
	}{
		{"10.0.0.5", "db.lab.test", []bool{true, true, true, false, false, false, false, false}},
		{"::1", "db.lab.test", []bool{false, false, false, false, false, true, false, false}},
	} {
		re := regexp.MustCompile(winHostsPresentRegexp(tc.ip, tc.name))
		for i, l := range lines {
			if got := re.MatchString(l); got != tc.want[i] {
				t.Errorf("present %s %s: %q matched %v, want %v", tc.ip, tc.name, l, got, tc.want[i])
			}
		}
	}
	// Absent with the name only: any address, but still no comment.
	re := regexp.MustCompile(winHostsAbsentRegexp("", "db.lab.test"))
	for i, want := range []bool{true, true, true, false, false, true, false, false} {
		if got := re.MatchString(lines[i]); got != want {
			t.Errorf("absent by name: %q matched %v, want %v", lines[i], got, want)
		}
	}
	// Absent with the address only.
	re = regexp.MustCompile(winHostsAbsentRegexp("10.0.0.5", ""))
	for i, want := range []bool{true, false, false, false, false, false, true, true} {
		if got := re.MatchString(lines[i]); got != want {
			t.Errorf("absent by ip: %q matched %v, want %v", lines[i], got, want)
		}
	}
}
