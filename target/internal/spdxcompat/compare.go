package spdxcompat

// rangeGroups is the complete spdx-ranges@2.0.0 profile, retaining equivalent
// ranks and the two distinct MPL branches. F005 owns this algorithm-derived
// table, not F004's parser/data assets. See policydata/NOTICE.txt.
func rangeGroups() [][][]string {
	return [][][]string{
		{{"AFL-1.1"}, {"AFL-1.2"}, {"AFL-2.0"}, {"AFL-2.1"}, {"AFL-3.0"}},
		{{"AGPL-1.0"}, {"AGPL-3.0", "AGPL-3.0-only"}},
		{{"Apache-1.0"}, {"Apache-1.1"}, {"Apache-2.0"}},
		{{"APSL-1.0"}, {"APSL-1.1"}, {"APSL-1.2"}, {"APSL-2.0"}},
		{{"Artistic-1.0"}, {"Artistic-2.0"}}, {{"BitTorrent-1.0"}, {"BitTorrent-1.1"}},
		{{"CC-BY-1.0"}, {"CC-BY-2.0"}, {"CC-BY-2.5"}, {"CC-BY-3.0"}, {"CC-BY-4.0"}},
		{{"CC-BY-NC-1.0"}, {"CC-BY-NC-2.0"}, {"CC-BY-NC-2.5"}, {"CC-BY-NC-3.0"}, {"CC-BY-NC-4.0"}},
		{{"CC-BY-NC-ND-1.0"}, {"CC-BY-NC-ND-2.0"}, {"CC-BY-NC-ND-2.5"}, {"CC-BY-NC-ND-3.0"}, {"CC-BY-NC-ND-4.0"}},
		{{"CC-BY-NC-SA-1.0"}, {"CC-BY-NC-SA-2.0"}, {"CC-BY-NC-SA-2.5"}, {"CC-BY-NC-SA-3.0"}, {"CC-BY-NC-SA-4.0"}},
		{{"CC-BY-ND-1.0"}, {"CC-BY-ND-2.0"}, {"CC-BY-ND-2.5"}, {"CC-BY-ND-3.0"}, {"CC-BY-ND-4.0"}},
		{{"CC-BY-SA-1.0"}, {"CC-BY-SA-2.0"}, {"CC-BY-SA-2.5"}, {"CC-BY-SA-3.0"}, {"CC-BY-SA-4.0"}},
		{{"CDDL-1.0"}, {"CDDL-1.1"}}, {{"CECILL-1.0"}, {"CECILL-1.1"}, {"CECILL-2.0"}},
		{{"ECL-1.0"}, {"ECL-2.0"}}, {{"EFL-1.0"}, {"EFL-2.0"}}, {{"EUPL-1.0"}, {"EUPL-1.1"}},
		{{"GFDL-1.1", "GFDL-1.1-only"}, {"GFDL-1.2", "GFDL-1.2-only"}, {"GFDL-1.1-or-later", "GFDL-1.2-or-later", "GFDL-1.3", "GFDL-1.3-only", "GFDL-1.3-or-later"}},
		{{"GPL-1.0", "GPL-1.0-only"}, {"GPL-2.0", "GPL-2.0-only"}, {"GPL-1.0-or-later", "GPL-2.0-or-later", "GPL-3.0", "GPL-3.0-only", "GPL-3.0-or-later"}},
		{{"LGPL-2.0", "LGPL-2.0-only"}, {"LGPL-2.1", "LGPL-2.1-only"}, {"LGPL-2.0-or-later", "LGPL-2.1-or-later", "LGPL-3.0", "LGPL-3.0-only", "LGPL-3.0-or-later"}},
		{{"LPL-1.0"}, {"LPL-1.02"}}, {{"LPPL-1.0"}, {"LPPL-1.1"}, {"LPPL-1.2"}, {"LPPL-1.3a"}, {"LPPL-1.3c"}},
		{{"MPL-1.0"}, {"MPL-1.1"}, {"MPL-2.0"}}, {{"MPL-1.0"}, {"MPL-1.1"}, {"MPL-2.0-no-copyleft-exception"}},
		{{"NPL-1.0"}, {"NPL-1.1"}}, {{"OFL-1.0"}, {"OFL-1.1"}},
		{{"OLDAP-1.1"}, {"OLDAP-1.2"}, {"OLDAP-1.3"}, {"OLDAP-1.4"}, {"OLDAP-2.0"}, {"OLDAP-2.0.1"}, {"OLDAP-2.1"}, {"OLDAP-2.2"}, {"OLDAP-2.2.1"}, {"OLDAP-2.2.2"}, {"OLDAP-2.3"}, {"OLDAP-2.4"}, {"OLDAP-2.5"}, {"OLDAP-2.6"}, {"OLDAP-2.7"}, {"OLDAP-2.8"}},
		{{"OSL-1.0"}, {"OSL-1.1"}, {"OSL-2.0"}, {"OSL-2.1"}, {"OSL-3.0"}}, {{"PHP-3.0"}, {"PHP-3.01"}},
		{{"RPL-1.1"}, {"RPL-1.5"}}, {{"SGI-B-1.0"}, {"SGI-B-1.1"}, {"SGI-B-2.0"}},
		{{"YPL-1.0"}, {"YPL-1.1"}}, {{"ZPL-1.1"}, {"ZPL-2.0"}, {"ZPL-2.1"}}, {{"Zimbra-1.3"}, {"Zimbra-1.4"}}, {{"bzip2-1.0.5"}, {"bzip2-1.0.6"}},
	}
}
func rank(group [][]string, id string) int {
	for i, aliases := range group {
		for _, x := range aliases {
			if x == id {
				return i
			}
		}
	}
	return -1
}

// Compare implements spdx-compare's rank relation. Unrelated identifiers are
// false even for equality (e.g. MIT,MIT); compounds reject terminally.
func (e *Engine) Compare(a, b, relation string) (bool, error) {
	x, err := e.Parse(a)
	if err != nil {
		return false, err
	}
	if x.Op != "" {
		return false, invalid(a + " is not a simple license identifier")
	}
	y, err := e.Parse(b)
	if err != nil {
		return false, err
	}
	if y.Op != "" {
		return false, invalid(b + " is not a simple license identifier")
	}
	for _, g := range rangeGroups() {
		i, j := rank(g, x.License), rank(g, y.License)
		if i < 0 || j < 0 {
			continue
		}
		if relation == "gt" && i > j || relation == "lt" && i < j || relation == "eq" && i == j {
			return true, nil
		}
	}
	return false, nil
}
