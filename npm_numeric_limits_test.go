package vers

import "testing"

func TestNpmRejectsUnsafeIntegerComponents(t *testing.T) {
	// node-semver 7.8.6 rejects a major, minor or patch component above
	// Number.MAX_SAFE_INTEGER, including partial versions and range bounds.
	for _, input := range []string{
		"9007199254740992.0.0",
		">=9007199254740992.0.0",
		"^9007199254740992.0.0",
		"1.2.3 - 99999999999999999999.0.0",
		"99999999999999999 - 2",
		"~1.9007199254740992.3",
		"<=1.2.9007199254740992",
		"1.9007199254740992.x",
		"v9007199254740992.0.0",
		"1.0.0 || >=9007199254740992.0.0",
		">=1.0.0 <9007199254740992.0.0",
		"^9007199254740991.0.0",
		"~1.9007199254740991.0",
		"9007199254740991.x",
		"9007199254740991",
		"1.9007199254740991",
		"1.9007199254740991.x",
		">9007199254740991",
		">1.9007199254740991",
		"<=9007199254740991",
		"<=9007199254740991.x",
		"<=1.9007199254740991",
		"1.2.3 - 9007199254740991",
		"1.2.3 - 1.9007199254740991",
		"^0.0.9007199254740991",
		"^0.9007199254740991.0",
		"~9007199254740991.9007199254740991.9007199254740991",
		"^9007199254740991.0.0 <2.0.0",
		"1.0.0 || ~1.9007199254740991.0",
		"^9007199254740991.x",
		"^0.9007199254740991.x",
	} {
		t.Run(input, func(t *testing.T) {
			if r, err := ParseNative(input, schemeNPM); err == nil {
				t.Errorf("ParseNative(%q, npm) = %v, want an error", input, r)
			}
		})
	}
}

func TestNpmAllowsSafeBoundaryAndLargeSuffixIdentifiers(t *testing.T) {
	for _, input := range []string{
		"9007199254740991.0.0",
		"1.9007199254740991.0",
		"1.2.9007199254740991",
		"1.2.3-9007199254740992",
		"1.2.3+9007199254740992",
		"1.2.3 - 9007199254740991.0.0",
		"^1.9007199254740991.0",
		"~1.2.9007199254740991",
		">=9007199254740991",
		"<9007199254740991",
		"^1.9007199254740991.x",
		">=9007199254740991.x",
		"<1.9007199254740991.x",
		"1.2.3 - 1.2.9007199254740991",
		"~1.2.9007199254740991-beta",
	} {
		t.Run(input, func(t *testing.T) {
			if r, err := ParseNative(input, schemeNPM); err != nil || r == nil || r.IsEmpty() {
				t.Errorf("ParseNative(%q, npm) = %v, %v, want a non-empty range", input, r, err)
			}
		})
	}
}

// The legacy x-range upper bound of a caret wildcard at MAX_SAFE_INTEGER
// would be an unsafe minor component. The caret's next major is a safe and
// equivalent boundary for all valid npm version cores.
func TestNpmSafeBoundaryCaretWildcard(t *testing.T) {
	r, err := ParseNative("^1.9007199254740991.x", schemeNPM)
	if err != nil || r == nil {
		t.Fatalf("ParseNative: %v, %v", r, err)
	}
	if len(r.Intervals) != 1 || r.Intervals[0].Max != "2.0.0" || r.Intervals[0].MaxInclusive {
		t.Fatalf("got %v, want exclusive upper bound 2.0.0", r)
	}
	if len(r.RawConstraints) != 1 || r.RawConstraints[0].Max != "2.0.0" {
		t.Errorf("raw constraints = %v, want safe upper bound 2.0.0", r.RawConstraints)
	}
	for _, tc := range []struct {
		version string
		want    bool
		wantPre bool
	}{
		{"1.9007199254740990.99", false, false},
		{"1.9007199254740991.0", true, true},
		{"1.9007199254740991.1-alpha", false, true},
		{"1.9007199254740991.9007199254740991", true, true},
		{"2.0.0-rc.1", false, false},
		{"2.0.0", false, false},
	} {
		if got := r.Contains(tc.version); got != tc.want {
			t.Errorf("Contains(%q) = %v, want %v", tc.version, got, tc.want)
		}
		if got := r.ContainsIncludingPrereleases(tc.version); got != tc.wantPre {
			t.Errorf("ContainsIncludingPrereleases(%q) = %v, want %v", tc.version, got, tc.wantPre)
		}
	}
}

// Cargo reuses the npm range parser but has a different integer limit. The
// new npm expansion check must not change previously accepted Cargo bounds.
func TestNpmExpansionCheckPreservesCargoBounds(t *testing.T) {
	for _, tc := range []struct{ input, upper string }{
		{"^9007199254740991.0.0", "9007199254740992.0.0"},
		{"~1.9007199254740991.0", "1.9007199254740992.0"},
		{"^1.9007199254740991.x", "1.9007199254740992.0"},
	} {
		r, err := ParseNative(tc.input, schemeCargo)
		if err != nil || r == nil || len(r.Intervals) != 1 || r.Intervals[0].Max != tc.upper {
			t.Errorf("ParseNative(%q, cargo) = %v, %v, want upper bound %s", tc.input, r, err, tc.upper)
		}
	}
}
