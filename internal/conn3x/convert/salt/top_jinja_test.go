// Copyright (c) The Conn3x Authors
// SPDX-License-Identifier: MPL-2.0

package salt

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestConvertTopReportsJinjaForReview(t *testing.T) {
	const top = "base:\n  '*':\n    - common\n"
	const common = "package-a:\n  pkg.installed: []\n"
	for _, tc := range []struct{ name, src string }{
		{"Jinja top", "{% if 1 %}base: {}{% endif %}"},
		{"Jinja renderer", "#!jinja|yaml\n{% if grains['os'] == 'Debian' %}\n" + top + "{% endif %}\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := writeTree(t, map[string]string{"top.sls": tc.src, "common.sls": common})
			res, err := ConvertTop(dir, "", "")
			if err != nil {
				t.Fatal(err)
			}
			if res.Converted != 0 || len(res.Review) != 1 || res.Review[0].File != "top.sls" ||
				!strings.Contains(res.Review[0].Reason, "Jinja") || !strings.Contains(string(res.HCL), "TODO(convert)") {
				t.Fatalf("converted %d, review %+v, HCL:\n%s", res.Converted, res.Review, res.HCL)
			}
		})
	}
	t.Run("Jinja roster", func(t *testing.T) {
		dir := writeTree(t, map[string]string{
			"top.sls":    top,
			"roster":     "web: '{{ inventory_host }}'\n",
			"common.sls": common,
		})
		roster := filepath.Join(dir, "roster")
		res, err := ConvertTop(dir, roster, "")
		if err != nil {
			t.Fatal(err)
		}
		if res.Converted != 1 || len(res.Review) != 1 || res.Review[0].File != roster ||
			!strings.Contains(res.Review[0].Reason, "Jinja") || !strings.Contains(string(res.HCL), "var.ssh_user") ||
			strings.Contains(string(res.HCL), "inventory_host") {
			t.Fatalf("converted %d, review %+v, HCL:\n%s", res.Converted, res.Review, res.HCL)
		}
		pillar := filepath.Join(dir, "pillar")
		res, err = ConvertTop(dir, roster, pillar)
		if err != nil {
			t.Fatal(err)
		}
		if len(res.Review) != 2 || res.Review[1].File != pillar || !strings.Contains(res.Review[1].Reason, "needs a roster") {
			t.Fatalf("missing pillar review: %+v", res.Review)
		}
	})
}
