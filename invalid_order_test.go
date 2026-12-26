package vers

import (
	"slices"
	"testing"
)

var invalidOrderSchemes = []string{
	schemeSemVer, schemeNPM, schemeHex, schemeElixir, schemeCargo, schemeNuGet, schemePyPI, schemeAPK, schemeAlpine,
	schemeDeb, schemeDebian, schemeNginx,
}

// genericSchemes accept or compare more than their rules allow, so a tie between
// two versions is tested against the semver rules.
var genericSchemes = []string{schemePub, "swift"}

func TestInvalidVersionsAreOrdered(t *testing.T) {
	tests := []struct {
		scheme, left, right string
		want                int
	}{
		{schemeNuGet, "main", "master", -1},
		{schemeNuGet, "0", "main", 1},
		{schemeNuGet, "2.0.0", "main", 1},
		{schemeAPK, "main", "master", -1},
		{schemeAlpine, "main", "master", -1},
		{schemeNPM, "1.1.1a-r0", "1.1.1b-r0", -1},
		{schemeHex, "1.0_a", "1.0_b", -1},
		{schemeCargo, "1.0", "1.0_p1", 1},
		{schemePyPI, "1.0", "1.x-dev", 1},
		{schemeDeb, "1.0", "1.0-", 1},
		{schemeDeb, "1.00", "1.0-", 1},
		{schemeDebian, "1.0-", "1.0_", -1},
		{schemeNginx, "1.1.1a-r0", "1.1.1b-r0", -1},
		{schemePub, "1.1.1a-r0", "1.1.1b-r0", -1},
		{"swift", "1.1.1a-r0", "1.1.1b-r0", -1},

		// Digits compare as numbers, so a bound of 1.2.3a10 keeps 1.2.3a9 below it.
		{schemeNuGet, "1.2.3a9", "1.2.3a10", -1},
		{schemeNuGet, "v9", "v10", -1},
		{schemeNuGet, "v9.1", "v9", 1},
		{schemeAPK, "v09", "v9", -1},
		{schemeNPM, "1.0_9", "1.0_10", -1},

		// Both valid: still the same version.
		{schemeNuGet, "1.0", "1.0.0.0", 0},
		{schemeNuGet, "1.0.0-RC1", "1.0.0-rc1", 0},
		{schemeNPM, "1.2", "1.2.0", 0},
		{schemeNPM, "v1.2.3", "1.2.3", 0},
		{schemeCargo, "1.2", "1.2.0", 0},
		{schemePyPI, "1.0", "1.0.0", 0},
		{schemePyPI, "1.0-alpha1", "1.0a1", 0},
		{schemeDeb, "1.0", "1.00", 0},
		{schemeDeb, "0:1.0-1", "1.0-1", 0},
		{schemeNginx, "1.2", "1.2.0", 0},
		{schemePub, "v1.2", "1.2.0", 0},
		{"swift", "v1.2", "1.2.0", 0},
	}
	for _, tt := range tests {
		if got := CompareWithScheme(tt.left, tt.right, tt.scheme); got != tt.want {
			t.Errorf("CompareWithScheme(%q, %q, %s) = %d, want %d", tt.left, tt.right, tt.scheme, got, tt.want)
		}
		if got := CompareWithScheme(tt.right, tt.left, tt.scheme); got != -tt.want {
			t.Errorf("CompareWithScheme(%q, %q, %s) = %d, want %d", tt.right, tt.left, tt.scheme, got, -tt.want)
		}
	}
}

func TestOnlyValidVersionsCompareEqual(t *testing.T) {
	versions := append([]string{"main", "master", "HEAD", "1.1.1a-r0", "1.1.1b-r0", "1.0-", "1.0_", "*"}, orderingVersions...)
	for _, scheme := range append(genericSchemes, invalidOrderSchemes...) {
		rules := scheme
		if slices.Contains(genericSchemes, scheme) {
			rules = schemeSemVer
		}
		for _, a := range versions {
			for _, b := range versions {
				c := CompareWithScheme(a, b, scheme)
				if back := CompareWithScheme(b, a, scheme); c != -back {
					t.Errorf("CompareWithScheme(%q, %q, %s) = %d but reversed it is %d", a, b, scheme, c, back)
				}
				if c == 0 && a != b && (!ValidWithScheme(a, rules) || !ValidWithScheme(b, rules)) {
					t.Errorf("CompareWithScheme(%q, %q, %s) = 0, but one is invalid", a, b, scheme)
				}
			}
		}
	}
}

func TestRangeBoundsTellInvalidVersionsApart(t *testing.T) {
	tests := []struct {
		scheme, constraint, version string
		want                        bool
	}{
		{schemeNuGet, "=master", "main", false},
		{schemeNuGet, "=master", "master", true},
		{schemeNuGet, "!=master", "main", true},
		{schemeNuGet, "<master", "main", true},
		{schemeNuGet, ">=master", "main", false},
		{schemeAPK, ">=master", "main", false},
		{schemeNPM, "<=1.1.1a-r0", "1.1.1b-r0", false},
		{schemeNuGet, "<=1.2.3a10", "1.2.3a9", true},
	}
	for _, tt := range tests {
		constraint, err := ParseConstraintWithScheme(tt.constraint, tt.scheme)
		if err != nil {
			t.Fatalf("ParseConstraintWithScheme(%q, %s): %v", tt.constraint, tt.scheme, err)
		}
		if got := constraint.Satisfies(tt.version); got != tt.want {
			t.Errorf("%s %s satisfied by %q = %v, want %v", tt.scheme, tt.constraint, tt.version, got, tt.want)
		}
	}
}

func TestCmpTextIsATotalOrder(t *testing.T) {
	texts := []string{"", "0", "00", "01", "1", "9", "10", "010", "a", "a1", "a01", "a1b", "a01c", "a10", "a9", "a9b", "ab", "1a", "1.", ".1", "é", "~1"}
	for _, a := range texts {
		for _, b := range texts {
			if (cmpText(a, b) == 0) != (a == b) || cmpText(a, b) != -cmpText(b, a) {
				t.Errorf("cmpText(%q, %q) = %d, reversed %d", a, b, cmpText(a, b), cmpText(b, a))
			}
			for _, c := range texts {
				if cmpText(a, b) < 0 && cmpText(b, c) < 0 && cmpText(a, c) >= 0 {
					t.Errorf("%q < %q < %q, but cmpText(%q, %q) = %d", a, b, c, a, c, cmpText(a, c))
				}
			}
		}
	}
}
