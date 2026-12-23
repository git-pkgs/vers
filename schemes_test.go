package vers

import (
	"math/rand"
	"regexp"
	"slices"
	"strings"
	"testing"
	"testing/quick"
)

func TestSemverScannerMatchesRegex(t *testing.T) {
	t.Parallel()

	tests := []string{
		"", "v", "1", "v1", "V1", "1.", "1.2", "1.2.3", "1.2.3.4", "1.2.3.-rc1", "1.2.3.+build",
		"1-rc.1", "1-", "1+build", "1+", "1-pre+build", "1-pre+build+more",
		"1-alpha.", "1-alpha..1", "1-\n", "1-\n+build", "1+build\n", "١.2.3",
	}
	for _, input := range tests {
		_, got := parseSemverValue(input)
		want := SemanticVersionRegex.MatchString(input)
		if got != want {
			t.Errorf("parseSemverValue(%q) valid = %v, want %v", input, got, want)
		}
	}

	err := quick.Check(func(input string) bool {
		_, got := parseSemverValue(input)
		return got == SemanticVersionRegex.MatchString(input)
	}, &quick.Config{
		MaxCount: 10000,
		Rand:     rand.New(rand.NewSource(1)), //nolint:gosec
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestCompareSemverEmptyPrereleaseIdentifiers(t *testing.T) {
	t.Parallel()

	tests := []struct {
		a, b string
		want int
	}{
		{a: "1-alpha.", b: "1-alpha", want: 1},
		{a: "1-alpha..1", b: "1-alpha.0.1", want: 1},
		{a: "1-.", b: "1-..", want: -1},
	}
	for _, tt := range tests {
		if got := compareSemver(tt.a, tt.b); got != tt.want {
			t.Errorf("compareSemver(%q, %q) = %d, want %d", tt.a, tt.b, got, tt.want)
		}
	}
}

func TestGemScannerMatchesRegexp(t *testing.T) {
	t.Parallel()

	segmentRegexp := regexp.MustCompile(`[0-9]+|[A-Za-z]+`)
	reference := func(input string) []gemSegment {
		input = strings.ReplaceAll(strings.TrimSpace(input), "-", ".pre.")
		raw := segmentRegexp.FindAllString(input, -1)
		segments := make([]gemSegment, 0, len(raw))
		for _, part := range raw {
			segments = append(segments, gemSegment{value: part, num: isDigits(part)})
		}
		return segments
	}

	err := quick.Check(func(input string) bool {
		return slices.Equal(parseGemRawSegments(input), reference(input))
	}, &quick.Config{
		MaxCount: 10000,
		Rand:     rand.New(rand.NewSource(2)), //nolint:gosec
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestSemverSchemeComparison(t *testing.T) {
	tests := []struct {
		a, b string
		want int
	}{
		{"1.0.0-2", "1.0.0-0a", -1},
		{"1.0.0-999999999999999999999999", "1.0.0-1000000000000000000000000", -1},
		{"999999999999999999999999.0.0", "888888888888888888888888.0.0", 1},
		{"1.0.0+one", "1.0.0+two", 0},
	}
	for _, scheme := range []string{"semver", "npm", "hex", "elixir"} {
		for _, tt := range tests {
			if got := CompareWithScheme(tt.a, tt.b, scheme); got != tt.want {
				t.Errorf("CompareWithScheme(%q, %q, %q) = %d, want %d", tt.a, tt.b, scheme, got, tt.want)
			}
		}
	}
	if got := Compare("999999999999999999999999.0.0", "888888888888888888888888.0.0"); got != 1 {
		t.Errorf("Compare() with arbitrary-width SemVer components = %d, want 1", got)
	}
}

func TestEcosystemSemverDifferences(t *testing.T) {
	tests := []struct {
		scheme, a, b string
		want         int
	}{
		{scheme: schemeNPM, a: "  v1.2.3+one", b: "1.2.3+two", want: 0},
		{scheme: schemeCargo, a: "1.2.3+23", b: "1.2.3+42", want: -1},
		{scheme: schemeCargo, a: "1.2.3", b: "1.2.3+0", want: -1},
		{scheme: schemeCargo, a: "1.2.3+0", b: "1.2.3+00", want: -1},
		{scheme: schemeGo, a: "bad", b: "v1-pre", want: 0},
		{scheme: schemeGo, a: "bad", b: "v1.0.0-alpha", want: -1},
		{scheme: schemeGo, a: "v1", b: "v1.0.0", want: 0},
		{scheme: schemeGo, a: "1.9.9", b: "2.0.0", want: -1},
		{scheme: schemeGolang, a: "v1.2.3+one", b: "v1.2.3+two", want: 0},
	}
	for _, test := range tests {
		if got := CompareWithScheme(test.a, test.b, test.scheme); got != test.want {
			t.Errorf("CompareWithScheme(%q, %q, %q) = %d, want %d", test.a, test.b, test.scheme, got, test.want)
		}
	}
}

func TestDatetimeSchemeComparison(t *testing.T) {
	tests := []struct {
		a, b string
		want int
	}{
		{a: "2024-01-01T00:00:00Z", b: "2023-12-31T19:00:00-05:00", want: 0},
		{a: "2024-01-01T00:00:00+02:00", b: "2023-12-31T23:00:00Z", want: -1},
		{a: "2024-01-01T00:00:00.090Z", b: "2024-01-01T00:00:00.123Z", want: -1},
	}
	for _, tt := range tests {
		if got := CompareWithScheme(tt.a, tt.b, schemeDatetime); got != tt.want {
			t.Errorf("CompareWithScheme(%q, %q, datetime) = %d, want %d", tt.a, tt.b, got, tt.want)
		}
	}
}

func TestGemSchemeComparison(t *testing.T) {
	tests := []struct {
		a, b string
		want int
	}{
		{"1.0.0", "1.0.0.1", -1},
		{"1.0.beta1", "1.0", -1},
		{"1.0.a10", "1.0.a2", 1},
		{"1.0-1", "1.0.pre.1", 0},
		{"1.0", "1.0.0", 0},
		{"", "0", 0},
	}
	for _, scheme := range []string{"gem", "rubygems"} {
		for _, tt := range tests {
			if got := CompareWithScheme(tt.a, tt.b, scheme); got != tt.want {
				t.Errorf("CompareWithScheme(%q, %q, %q) = %d, want %d", tt.a, tt.b, scheme, got, tt.want)
			}
		}
	}
}

func TestDebianSchemeComparison(t *testing.T) {
	tests := []struct {
		a, b string
		want int
	}{
		{"1.0~rc1", "1.0", -1},
		{"1:1.0", "2.0", 1},
		{"1.0", "1.0-0", 0},
		{"1.0-1", "1.0-2", -1},
		{"1.0~~", "1.0~", -1},
		{"1.0+a", "1.0~a", 1},
		{"0.0.0", "0:0.0.0", 0},
		{"0:0.0.0-foo", "0.0.0-foo", 0},
		{"1.2.3-1~deb7u1", "1.2.3-1", -1},
		{"2.7.4+reloaded2-13ubuntu1", "2.7.4+reloaded2-13+deb9u1", -1},
	}
	for _, scheme := range []string{"deb", "debian"} {
		for _, tt := range tests {
			if got := CompareWithScheme(tt.a, tt.b, scheme); got != tt.want {
				t.Errorf("CompareWithScheme(%q, %q, %q) = %d, want %d", tt.a, tt.b, scheme, got, tt.want)
			}
		}
	}
}

func TestRPMSchemeComparison(t *testing.T) {
	tests := []struct {
		a, b string
		want int
	}{
		{"1.0~rc1", "1.0", -1},
		{"1:1.0", "2.0", 1},
		{"1.0", "1.0-1", -1},
		{"2.0^20250611", "2.0", 1},
		{"2.0^20250611", "2.0.1", -1},
		{"1.xyz", "1.0", -1},
		{"2.0.1a", "2.0.1", 1},
		{"1.0p10", "1.0p2", 1},
		{"1.01", "1.1", 0},
		{"1.0", "1_0", 0},
		{"1.0", "1.0+", 0},
		{"2.0", "2.0.1", -1},
		{"5.5p1", "5.5p2", -1},
		{"5.5p1", "5.5p10", -1},
		{"10xyz", "10.1xyz", -1},
		{"xyz10", "xyz10.1", -1},
		{"xyz.4", "8", -1},
		{"6.0.rc1", "6.0", 1},
		{"10b2", "10a1", 1},
		{"1.0a", "1.0aa", -1},
		{"10.0001", "10.0039", -1},
		{"20101121", "20101122", -1},
		{"a+", "a_", 0},
		{"+", "_", 0},
		{"1.0~rc1", "1.0~rc2", -1},
		{"1.0~rc1~git123", "1.0~rc1", -1},
		{"1.0^", "1.0", 1},
		{"1.0^git1", "1.0^git2", -1},
		{"1.0^git1", "1.01", -1},
		{"1.0^20160101", "1.0.1", -1},
		{"1.0^20160102", "1.0^20160101^git1", 1},
		{"1.0~rc1^git1", "1.0~rc1", 1},
		{"1.0^git1~pre", "1.0^git1", -1},
	}
	for _, tt := range tests {
		if got := CompareWithScheme(tt.a, tt.b, "rpm"); got != tt.want {
			t.Errorf("CompareWithScheme(%q, %q, rpm) = %d, want %d", tt.a, tt.b, got, tt.want)
		}
	}
}

func TestExistingSchemeComparatorEdges(t *testing.T) {
	tests := []struct {
		scheme, a, b string
		want         int
	}{
		{"nuget", "1.0.0-2", "1.0.0-0a", -1},
		{"nuget", "1.0.0-999999999999999999999999", "1.0.0-1000000000000000000000000", -1},
		{"nuget", "1.0.0-ALPHA.1", "1.0.0-alpha.2", -1},
		{"nuget", "1.0.0-alpha.", "1.0.0-alpha", 1},
		{"maven", "1.999999999999999999999999", "1.2", 1},
		{"lexicographic", "10", "2", -1},
		{"intdot", "1.0.0.1", "1.0.0", 1},
		{"intdot", "1.2beta", "1.2rc1", 0},
		{"intdot", "1.10alpha", "1.3rc1", 1},
		{"intdot", "1.2", "1.2.0", 0},
		{"gentoo", "01", "1", 0},
	}
	for _, tt := range tests {
		if got := CompareWithScheme(tt.a, tt.b, tt.scheme); got != tt.want {
			t.Errorf("CompareWithScheme(%q, %q, %q) = %d, want %d", tt.a, tt.b, tt.scheme, got, tt.want)
		}
	}
}

func TestSchemeAwareSharedAPIs(t *testing.T) {
	best, err := HighestSatisfying([]string{"1.0.dev1", "1.0a1"}, "vers:pypi/*", "")
	if err != nil {
		t.Fatal(err)
	}
	if best != "1.0a1" {
		t.Errorf("HighestSatisfying pypi VERS = %q, want 1.0a1", best)
	}

	r, err := Parse("vers:pypi/>=1.0.dev1|<1.0a1")
	if err != nil {
		t.Fatal(err)
	}
	if got := r.String(); got == "empty" {
		t.Errorf("Range.String() = %q for a non-empty pypi range", got)
	}
	if got := ToVersString(r, "pypi"); got != "vers:pypi/>=1.0.dev1|<1.0a1" {
		t.Errorf("ToVersString() = %q, want scheme-sorted constraints", got)
	}

	c, err := ParseConstraintWithScheme("<1.0a1", "pypi")
	if err != nil {
		t.Fatal(err)
	}
	if !c.Satisfies("1.0.dev1") {
		t.Error("scheme-aware constraint should order dev before alpha")
	}
	genericConstraint, err := ParseConstraint("<1.0a1")
	if err != nil {
		t.Fatal(err)
	}
	if !genericConstraint.SatisfiesWithScheme("1.0.dev1", schemePyPI) {
		t.Error("SatisfiesWithScheme should override generic constraint ordering")
	}

	interval := NewInterval("1.0.dev1", "1.0a1", true, false)
	if interval.IsEmptyWithScheme("pypi") || !interval.ContainsWithScheme("1.0.dev2", "pypi") {
		t.Error("scheme-aware interval methods should use PEP 440 ordering")
	}
}

func TestGoVersionPrefixIsOptional(t *testing.T) {
	// Ascending; both forms of each version take its place in the order.
	ordered := []string{
		"0.0.0-20200101000000-abcdef123456", "1.0.0", "1.2.3-rc.1", "1.2.3", "1.2.4+incompatible", "1.10", "2", "99.0.0",
	}
	for i, a := range ordered {
		for j, b := range ordered {
			for _, pair := range [][2]string{{a, b}, {"v" + a, b}, {a, "v" + b}, {"v" + a, "v" + b}} {
				if got, want := CompareWithScheme(pair[0], pair[1], "golang"), cmpInt(i, j); got != want {
					t.Errorf("CompareWithScheme(%q, %q, golang) = %d, want %d", pair[0], pair[1], got, want)
				}
			}
		}
	}

	for _, tt := range []struct {
		a, b string
		want int
	}{
		{"1.21rc1", "1.21.5", -1},
		{"1.21rc1", "1.20.0", 1},
		{"vv1.2.3", "1.0.0", -1},
		{"v", "0.0.0", -1},
	} {
		if got := CompareWithScheme(tt.a, tt.b, "golang"); got != tt.want {
			t.Errorf("CompareWithScheme(%q, %q, golang) = %d, want %d", tt.a, tt.b, got, tt.want)
		}
	}
}

func TestGoRangeContainsBothPrefixForms(t *testing.T) {
	for _, uri := range []string{
		"vers:golang/>=10.11.0-rc1|<10.11.12", "vers:golang/>=v10.11.0-rc1|<v10.11.12",
	} {
		r, err := Parse(uri)
		if err != nil {
			t.Fatal(err)
		}
		for version, want := range map[string]bool{"10.10.9": false, "10.11.0": true, "10.11.12": false} {
			for _, v := range []string{version, "v" + version} {
				if got := r.Contains(v); got != want {
					t.Errorf("%s Contains(%q) = %v, want %v", uri, v, got, want)
				}
			}
		}
		if got, want := ToVersString(r, "golang"), strings.Replace(uri, "golang", "go", 1); got != want {
			t.Errorf("ToVersString() = %q, want %q", got, want)
		}
	}
}

func TestSemverComparisonTrimsWhitespace(t *testing.T) {
	for _, scheme := range []string{"semver", "hex", "cargo", "npm"} {
		if got := CompareWithScheme(" 1.0.0 ", "1.0.0", scheme); got != 0 {
			t.Errorf("CompareWithScheme(%q, %q, %q) = %d, want 0", " 1.0.0 ", "1.0.0", scheme, got)
		}
		if got := CompareWithScheme(" 1.0.0-alpha ", "1.0.0", scheme); got >= 0 {
			t.Errorf("CompareWithScheme(%q, %q, %q) = %d, want < 0", " 1.0.0-alpha ", "1.0.0", scheme, got)
		}
	}

	r, err := Parse("vers:semver/>=1.0.0|<2.0.0")
	if err != nil {
		t.Fatal(err)
	}
	if !r.Contains(" 1.5.0 ") {
		t.Error("semver range should contain a version with surrounding whitespace")
	}
}

func TestCheckedRangeAlgebraRejectsMixedSchemes(t *testing.T) {
	pypi, _ := Parse("vers:pypi/>=1.0")
	maven, _ := Parse("vers:maven/<2.0")
	if _, err := pypi.UnionChecked(maven); err == nil {
		t.Error("UnionChecked should reject different schemes")
	}
	if _, err := pypi.IntersectChecked(maven); err == nil {
		t.Error("IntersectChecked should reject different schemes")
	}

	generic := NewRange([]Interval{GreaterThanInterval("1.0.dev1", true)})
	typedBase, _ := Parse("vers:pypi/*")
	typed, err := generic.IntersectChecked(typedBase)
	if err != nil {
		t.Fatal(err)
	}
	if typed.Scheme != "pypi" || !typed.Contains("1.0a1") {
		t.Error("checked range algebra should inherit the non-empty scheme")
	}
}

func TestSchemeAwareValidationAndNormalization(t *testing.T) {
	tests := []struct {
		scheme, input, normalized string
	}{
		{"pypi", "01!02.0RC1", "1!2.0rc1"},
		{"gem", "1.0.beta1", "1.0.beta1"},
		{"deb", "1:2.3.4-1", "1:2.3.4-1"},
		{"rpm", "1.0~rc1", "1.0~rc1"},
		{"npm", "1.2", "1.2.0"},
		{"go", "v1.2", "v1.2.0"},
	}
	for _, tt := range tests {
		if !ValidWithScheme(tt.input, tt.scheme) {
			t.Errorf("ValidWithScheme(%q, %q) = false", tt.input, tt.scheme)
			continue
		}
		got, err := NormalizeWithScheme(tt.input, tt.scheme)
		if err != nil {
			t.Errorf("NormalizeWithScheme(%q, %q) error = %v", tt.input, tt.scheme, err)
			continue
		}
		if got != tt.normalized {
			t.Errorf("NormalizeWithScheme(%q, %q) = %q, want %q", tt.input, tt.scheme, got, tt.normalized)
		}
		if CompareWithScheme(got, tt.input, tt.scheme) != 0 {
			t.Errorf("normalized %q is not equivalent to %q under %s", got, tt.input, tt.scheme)
		}
	}
	if ValidWithScheme("x:1.0", "deb") {
		t.Error("ValidWithScheme accepted a non-numeric Debian epoch")
	}
	if _, err := NormalizeWithScheme("x:1.0", "deb"); err == nil {
		t.Error("NormalizeWithScheme accepted an invalid Debian version")
	}
	if IsStableWithScheme("1.2.3.4", "npm") || IsPrereleaseWithScheme("1.2.3.4", "npm") {
		t.Error("scheme-aware classification accepted an invalid npm version")
	}

	classifications := []struct {
		scheme, version string
		prerelease      bool
	}{
		{scheme: "pypi", version: "1.0.post1"},
		{scheme: "pypi", version: "1.0.dev1", prerelease: true},
		{scheme: "deb", version: "1.0-1"},
		{scheme: "deb", version: "1.0~rc1-1", prerelease: true},
		{scheme: "rpm", version: "1.0-1"},
		{scheme: "rpm", version: "1.0~rc1-1", prerelease: true},
		{scheme: "nuget", version: "1.2.3.4"},
		{scheme: "nuget", version: "1.2.3-alpha", prerelease: true},
		{scheme: "composer", version: "1.0-p1"},
		{scheme: "composer", version: "dev-main", prerelease: true},
		{scheme: "maven", version: "1.0-sp1"},
		{scheme: "maven", version: "1.0-rc1", prerelease: true},
		{scheme: "openssl", version: "1.1.1a"},
		{scheme: "openssl", version: "3.0.0-alpha1", prerelease: true},
		{scheme: "gentoo", version: "1.0_p1"},
		{scheme: "gentoo", version: "1.0_rc1", prerelease: true},
		{scheme: "conan", version: "1.0+build1"},
		{scheme: "conan", version: "1.0-alpha", prerelease: true},
	}
	for _, tt := range classifications {
		if got := IsPrereleaseWithScheme(tt.version, tt.scheme); got != tt.prerelease {
			t.Errorf("IsPrereleaseWithScheme(%q, %q) = %v, want %v", tt.version, tt.scheme, got, tt.prerelease)
		}
		if got := IsStableWithScheme(tt.version, tt.scheme); got == tt.prerelease {
			t.Errorf("IsStableWithScheme(%q, %q) = %v, want %v", tt.version, tt.scheme, got, !tt.prerelease)
		}
	}
}

func TestNativeRangeSchemeEdges(t *testing.T) {
	tests := []struct {
		scheme, constraint, version string
		want                        bool
	}{
		{"cargo", "1.2.3", "1.9.0", true},
		{"cargo", "1.2.3", "2.0.0", false},
		{"gem", "~> 1.0.beta1", "1.9", true},
		{"gem", "~> 1.0.beta1", "2.0", false},
		{"gem", "~> 1.0.0.beta1", "1.0.9", true},
		{"gem", "~> 1.0.0.beta1", "1.1", false},
		{"gem", "~> 1.0, < 1.5", "1.4", true},
		{"gem", "~> 1.0, < 1.5", "1.6", false},
		{"cargo", ">=1.2.3, <2.0.0", "1.5.0", true},
		{"nginx", "0.8.40+", "0.8.50", true},
		{"nginx", "0.8.40+", "0.9.0", false},
	}
	for _, tt := range tests {
		got, err := Satisfies(tt.version, tt.constraint, tt.scheme)
		if err != nil {
			t.Errorf("Satisfies(%q, %q, %q) error = %v", tt.version, tt.constraint, tt.scheme, err)
			continue
		}
		if got != tt.want {
			t.Errorf("Satisfies(%q, %q, %q) = %v, want %v", tt.version, tt.constraint, tt.scheme, got, tt.want)
		}
	}
}

func TestOpenSSLLegacyPatchOrdering(t *testing.T) {
	tests := []struct {
		a, b string
		want int
	}{
		{"1.0.0", "1.0.0a", -1},
		{"1.0.0-beta1", "1.0.0", -1},
		{"1.0.0z", "3.0.0", -1},
		{"3.0.0-rc1", "3.0.0", -1},
	}
	for _, tt := range tests {
		if got := CompareWithScheme(tt.a, tt.b, "openssl"); got != tt.want {
			t.Errorf("CompareWithScheme(%q, %q, openssl) = %d, want %d", tt.a, tt.b, got, tt.want)
		}
	}
}
