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
	} {
		t.Run(input, func(t *testing.T) {
			if r, err := ParseNative(input, schemeNPM); err != nil || r == nil || r.IsEmpty() {
				t.Errorf("ParseNative(%q, npm) = %v, %v, want a non-empty range", input, r, err)
			}
		})
	}
}
