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
		{"npm", ">=1.0.0", "=1.2.3", false},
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

func TestNativePrereleaseBounds(t *testing.T) {
	for _, tc := range []struct {
		scheme, constraint, version string
		want                        bool
	}{
		{"npm", "^1.2.3", "1.2.3-alpha", false},
		{"npm", "^1.2.3", "1.9.0-rc.1", true},
		{"npm", "^1.2.3", "2.0.0-alpha", false},
		{"npm", "1.x", "1.0.0-alpha", true},
		{"npm", "1.x", "2.0.0-alpha", false},
		{"npm", "1.x", "1.0.0-0", true},
		{"npm", "1.x", "2.0.0-0", false},
		{"npm", "1.2.x", "1.2.0-beta", true},
		{"npm", "^0.2.3", "0.3.0-rc", false},
		{"npm", "^1.2", "1.2.0-rc", true},
		{"npm", "^1.2.x", "1.9.0-alpha", true},
		{"npm", "^1.2.x", "2.0.0-alpha", false},
		{"npm", "~1.2.3", "1.2.3-alpha", false},
		{"npm", "~1.2.3", "1.3.0-0", false},
		{"npm", "1.2 - 2.3", "2.4.0-alpha", false},
		{"npm", "1.2 - 2.3", "1.2.0-alpha", true},
		{"npm", "1 - 2", "3.0.0-alpha", false},
		{"npm", "1.2.3 - 2", "3.0.0-alpha", false},
		{"npm", "1.2.3 - 2.3.4", "1.2.3-alpha", true},
		{"npm", "1.2.3 - 2.3.4", "2.3.4", true},
		{"npm", "1.2.3 - 2.3.4", "2.3.5-0", false},
		{"npm", "1.2.3-rc.1 - 2.3.4-beta", "1.2.3-alpha", false},
		{"npm", "1.2.3-rc.1 - 2.3.4-beta", "2.3.4-beta", true},
		{"npm", "1.2.3-rc.1 - 2.3.4-beta", "2.3.4-rc.1", false},
		{"npm", "1.x || ^3.0.0", "2.0.0-alpha", false},
		{"npm", "1.x || ^3.0.0", "1.0.0-alpha", true},
		{"npm", "1.x <1.0.0", "1.0.0-alpha", true},
		{"npm", "1.x >=2.0.0-alpha", "2.0.0-alpha", false},
		{"npm", ">=1.0.0 <2.0.0", "2.0.0-alpha", true},
		{"npm", ">=1.0.0 <2.0.0", "1.0.0-alpha", false},
		{"cargo", "~1.2", "1.3.0-alpha", false},
		{"cargo", "~1.2", "1.2.0-alpha", true},
		{"cargo", "~1.2, >=1.2.0", "1.2.0-alpha", false},
		{"cargo", "1.2.3", "2.0.0-alpha", false},
	} {
		r, err := ParseNative(tc.constraint, tc.scheme)
		if err != nil {
			t.Fatal(err)
		}
		if got := r.ContainsIncludingPrereleases(tc.version); got != tc.want {
			t.Errorf("%s %q includes %s = %v, want %v", tc.scheme, tc.constraint, tc.version, got, tc.want)
		}
		if got, err := SatisfiesIncludingPrereleases(tc.version, tc.constraint, tc.scheme); err != nil || got != tc.want {
			t.Errorf("SatisfiesIncludingPrereleases(%q, %q, %q) = %v, %v, want %v", tc.version, tc.constraint, tc.scheme, got, err, tc.want)
		}
	}
}

func TestExcludePrerelease(t *testing.T) {
	for _, constraint := range []string{"<3.0.0", "1.x"} {
		r, err := ParseNative(constraint, "npm")
		if err != nil {
			t.Fatal(err)
		}
		const version = "1.7.0-alpha.2"
		without := r.Exclude(version)
		if without.ContainsIncludingPrereleases(version) || !r.ContainsIncludingPrereleases(version) {
			t.Errorf("Exclude(%q) should only exclude it from the new range %q", version, constraint)
		}
		if constraint == "1.x" && without.ContainsIncludingPrereleases("2.0.0-alpha") {
			t.Error("Exclude lost the x-range upper bound")
		}
	}
}

func TestCombinePrereleaseBounds(t *testing.T) {
	parse := func(constraint string) *Range {
		t.Helper()
		r, err := ParseNative(constraint, "npm")
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	one := parse("1.x")
	before := ToVersString(one, "npm")
	const alpha = "1.0.0-alpha"
	if one.Contains(alpha) || !one.ContainsIncludingPrereleases(alpha) {
		t.Fatal("the x-range floor should only admit prereleases in the opt-in mode")
	}
	if got := one.Intersect(parse("<1.0.0")); !got.ContainsIncludingPrereleases(alpha) || got.Contains(alpha) {
		t.Error("intersection lost a prerelease-only interval")
	}
	without := one.Exclude(alpha)
	if without.ContainsIncludingPrereleases(alpha) || !without.Union(one).ContainsIncludingPrereleases(alpha) {
		t.Error("the other operand should supply the excluded prerelease")
	}
	if one.Union(parse("3.x")).ContainsIncludingPrereleases("2.0.0-alpha") {
		t.Error("union lost the x-range ceiling")
	}
	if one.Contains(alpha) || ToVersString(one, "npm") != before {
		t.Error("opt-in checks changed the original range")
	}
}

func TestXRangeCeilingExcludesPrereleasesOfTheNextMajor(t *testing.T) {
	for _, tc := range []struct {
		constraint, version string
		want                bool
	}{
		{"1.x >=2.0.0-alpha", "2.0.0-alpha", false},
		{">=2.0.0-alpha 1.x", "2.0.0-alpha", false},
		{"1.2.x >=1.3.0-alpha", "1.3.0-alpha", false},
		{"1.x >=1.5.0-alpha", "1.5.0-alpha", true},
		{"1.x >=1.5.0-alpha", "1.5.0", true},
		{"^1.2.0 >=2.0.0-alpha", "2.0.0-alpha", false},
		{"~1.2.0 >=1.3.0-alpha", "1.3.0-alpha", false},
		{"~1.x >=2.0.0-alpha", "2.0.0-beta", false},
		{"^1.x >=1.5.0-alpha", "1.5.0-alpha", true},
		{">=1.x <=2.0.0-alpha", "2.0.0-alpha", true},
		{">=1.2.x >=1.3.0-alpha", "1.3.0-alpha", true},
		{"1.x || >=3.0.0-alpha", "3.0.0-alpha", true},
		{"1.x || >=3.0.0-alpha", "2.0.0-alpha", false},
		{"<1.2 >=1.2.0-alpha", "1.2.0-alpha", false},
	} {
		r, err := ParseNative(tc.constraint, "npm")
		if err != nil {
			t.Fatal(err)
		}
		if got := r.Contains(tc.version); got != tc.want {
			t.Errorf("npm %q contains %s = %v, want %v", tc.constraint, tc.version, got, tc.want)
		}
	}
}

func TestNpmOrAlternativesKeepTheirOwnPrereleaseBounds(t *testing.T) {
	for _, tc := range []struct {
		constraint, version string
		want                bool
	}{
		{"1.x || >=2.0.0-alpha", "2.0.0-alpha", true},
		{"1.x || 2.0.0-alpha", "2.0.0-alpha", true},
		{">=1.0.0 <2.0.0 || >=2.0.0-alpha", "2.0.0-alpha", true},
		{"1.x || ^2.0.0-alpha", "2.0.0-beta", true},
		{"1.0.0 || >=2.0.0-alpha", "2.0.0-alpha", true},
		{"1.x || >=2.0.0", "2.0.0-alpha", false},
		{"1.x || >=3.0.0-alpha", "2.0.0-alpha", false},
		{"1.x || >=2.0.0-alpha", "3.0.0-alpha", false},
		{"1.x || >=2.0.0-alpha", "1.5.0", true},
	} {
		r, err := ParseNative(tc.constraint, "npm")
		if err != nil {
			t.Fatal(err)
		}
		if got := r.Contains(tc.version); got != tc.want {
			t.Errorf("npm %q contains %s = %v, want %v", tc.constraint, tc.version, got, tc.want)
		}
	}
}

func TestNpmOrAlternativesSurviveUnionAndIntersect(t *testing.T) {
	parse := func(s string) *Range {
		r, err := ParseNative(s, "npm")
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	r := parse("1.x || >=2.0.0-alpha")

	for _, tc := range []struct {
		name  string
		combo *Range
		want  bool
	}{
		{"parsed", r, true},
		{"intersect with >=1.0.0", r.Intersect(parse(">=1.0.0")), true},
		{"intersect with <3.0.0", r.Intersect(parse("<3.0.0")), true},
		{"union with 5.x", r.Union(parse("5.x")), true},
		{"union on the right", parse("5.x").Union(r), true},
		{"intersect that excludes it", r.Intersect(parse(">=3.0.0")), false},
	} {
		if got := tc.combo.Contains("2.0.0-alpha"); got != tc.want {
			t.Errorf("%s: Contains(2.0.0-alpha) = %v, want %v", tc.name, got, tc.want)
		}
	}

	// The operands must not change.
	if !r.Contains("2.0.0-alpha") || len(r.alternatives) != 2 {
		t.Error("combining ranges changed the original")
	}
}

func TestCargoCeilingExcludesPrereleasesOfTheNextMajor(t *testing.T) {
	for _, tc := range []struct {
		constraint, version string
		want                bool
	}{
		{"^1, >=2.0.0-alpha", "2.0.0-alpha", false},
		{"1.*, >=2.0.0-alpha", "2.0.0-alpha", false},
		{"~1.2, >=1.3.0-alpha", "1.3.0-alpha", false},
		{"^1, >=1.5.0-alpha", "1.5.0-alpha", true},
	} {
		r, err := ParseNative(tc.constraint, "cargo")
		if err != nil {
			t.Fatal(err)
		}
		if got := r.Contains(tc.version); got != tc.want {
			t.Errorf("cargo %q contains %s = %v, want %v", tc.constraint, tc.version, got, tc.want)
		}
	}
}
