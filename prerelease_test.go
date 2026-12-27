package vers

import "testing"

func TestContainsIncludingPrereleases(t *testing.T) {
	r, err := Parse("vers:npm/>=16.0.0|<16.3.3")
	if err != nil {
		t.Fatal(err)
	}
	const canary = "16.3.0-canary.97"
	if !r.ContainsIncludingPrereleases(canary) {
		t.Errorf("expected %s to match by version order", canary)
	}
	if r.Contains(canary) {
		t.Error("Contains should still apply the default prerelease rule")
	}
}

func TestSatisfiesIncludingPrereleases(t *testing.T) {
	for _, tc := range []struct {
		scheme, constraint, version string
		want                        bool
	}{
		{"npm", "<3.0.0", "1.7.0-alpha.2", true},
		{"cargo", ">=1.0.0, <2.0.0", "1.5.0-rc.1", true},
		{"", "vers:npm/>=1.0.0|<2.0.0", "1.5.0-rc.1", true},
		{"npm", "<1.0.0 || >=2.0.0", "2.1.0-rc.1", true},
		{"", "vers:npm/>=1.0.0|<2.0.0|!=1.5.0-rc.1", "1.5.0-rc.1", false},
		{"", "vers:cargo/>=1.0.0|<2.0.0", "1.0.0-rc.1", false},
		{"npm", "<2.0.0", "2.0.0", false},
		{"npm", ">=1.0.0", "1.2.3-alpha..1", false},
		{"cargo", ">=1.0.0", "1.2.3", true},
		{"pypi", "<2.0", "2.0rc1", false},
	} {
		got, err := SatisfiesIncludingPrereleases(tc.version, tc.constraint, tc.scheme)
		if err != nil || got != tc.want {
			t.Errorf("matching %q against %q (%s) = %v, %v, want %v", tc.version, tc.constraint, tc.scheme, got, err, tc.want)
		}
	}
	if ok, err := Satisfies("1.5.0-rc.1", ">=1.0.0, <2.0.0", "cargo"); err != nil || ok {
		t.Errorf("default Cargo matching returned %v, %v", ok, err)
	}
	if ok, err := SatisfiesIncludingPrereleases("1.0.0", "invalid URI", ""); err == nil || ok {
		t.Errorf("invalid constraint returned %v, %v", ok, err)
	}
}
