package vers

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

func TestParseVersURI(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		version string
		want    bool
		wantErr bool
	}{
		// Basic VERS URI
		{"exact version", "vers:npm/=1.0.0", "1.0.0", true, false},
		{"exact version excludes other", "vers:npm/=1.0.0", "1.0.1", false, false},
		{"greater than", "vers:npm/>=1.0.0", "1.5.0", true, false},
		{"less than", "vers:npm/<2.0.0", "1.9.9", true, false},
		{"combined constraints", "vers:npm/>=1.0.0|<2.0.0", "1.5.0", true, false},
		{"combined excludes below", "vers:npm/>=1.0.0|<2.0.0", "0.9.0", false, false},
		{"combined excludes above", "vers:npm/>=1.0.0|<2.0.0", "2.0.0", false, false},
		{"exclusion", "vers:npm/>=1.0.0|!=1.5.0", "1.5.0", false, false},
		{"exclusion allows other", "vers:npm/>=1.0.0|!=1.5.0", "1.6.0", true, false},

		// Wildcard
		{"wildcard matches all", "vers:npm/*", "999.0.0", true, false},
		{"empty constraints", "vers:npm/", "", false, true},

		// Different schemes
		{"gem scheme", "vers:gem/>=1.0.0", "1.5.0", true, false},
		{"pypi scheme", "vers:pypi/>=1.0.0", "1.5.0", true, false},
		{"maven scheme", "vers:maven/>=1.0.0", "1.5.0", true, false},

		// Error cases
		{"invalid format", "invalid", "", false, true},
		{"missing scheme", "vers:/>=1.0.0", "", false, true},
		{"missing separator", "vers:npm", "", false, true},
		{"newline in constraints", "vers:npm/>=1.0.0\n", "", false, true},
	}

	parser := NewParser()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r, err := parser.Parse(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("Parse(%q) error = %v, wantErr %v", tt.input, err, tt.wantErr)
				return
			}
			if err != nil {
				return
			}
			got := r.Contains(tt.version)
			if got != tt.want {
				t.Errorf("Contains(%q) = %v, want %v", tt.version, got, tt.want)
			}
		})
	}
}

func TestParseRejectsEmptyConstraints(t *testing.T) {
	for _, input := range []string{"vers:npm/", "vers:maven/", "vers:pypi/"} {
		r, err := Parse(input)
		if err == nil || !strings.Contains(err.Error(), "constraints must not be empty") {
			t.Errorf("Parse(%q) = %v, %v; want the empty-constraints error", input, r, err)
		}
		if ok, err := Satisfies("999.0.0", input, ""); ok || err == nil {
			t.Errorf("Satisfies(999.0.0, %q) = %v, %v; want false and an error", input, ok, err)
		}
	}
	// The explicit wildcard is still every version.
	if ok, err := Satisfies("999.0.0", "vers:npm/*", ""); !ok || err != nil {
		t.Errorf("Satisfies(999.0.0, vers:npm/*) = %v, %v; want true", ok, err)
	}
}

func TestParseVersURIStrict(t *testing.T) {
	tests := []struct {
		input   string
		wantErr string
	}{
		{"vers:npm/", "constraints must not be empty"},
		{"vers:npm/=1.0.0", "explicit equality comparator"},
		{"vers:npm/==1.0.0", "explicit equality comparator"},
		{"vers:lexicographic/1%092", "whitespace is not permitted"},
		{"vers:lexicographic/1 2", "whitespace is not permitted"},
		{"vers:np m/1.0.0", "whitespace is not permitted"},
		{"vers:lexicographic/1%202", ""},
		{"vers:npm/1.0.0", ""},
	}
	for _, tt := range tests {
		_, err := defaultParser.parseVersURI(tt.input, true)
		if tt.wantErr == "" {
			if err != nil {
				t.Errorf("parseVersURI(%q, strict) error = %v, want nil", tt.input, err)
			}
		} else if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
			t.Errorf("parseVersURI(%q, strict) error = %v, want substring %q", tt.input, err, tt.wantErr)
		}
	}
}

func TestParseVersURILenientSpace(t *testing.T) {
	r, err := defaultParser.parseVersURI("vers:lexicographic/1 2", false)
	if err != nil {
		t.Fatalf("lenient parse of literal space failed: %v", err)
	}
	if got := ToVersString(r, r.Scheme); got != "vers:lexicographic/1%202" {
		t.Errorf("roundtrip = %q, want vers:lexicographic/1%%202", got)
	}

	// Only the constraints may carry a literal space; a scheme with one has no
	// canonical form to re-emit.
	for _, input := range []string{"vers:np m/1.0.0", "vers: npm/1.0.0"} {
		if _, err := defaultParser.parseVersURI(input, false); err == nil {
			t.Errorf("lenient parse of %q succeeded, want error", input)
		}
	}
}

func TestParseNpmRange(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		version string
		want    bool
	}{
		// Caret ranges
		{"^1.2.3 includes exact", "^1.2.3", "1.2.3", true},
		{"^1.2.3 includes patch", "^1.2.3", "1.2.4", true},
		{"^1.2.3 includes minor", "^1.2.3", "1.9.0", true},
		{"^1.2.3 excludes major", "^1.2.3", "2.0.0", false},
		{"^0.2.3 includes patch", "^0.2.3", "0.2.5", true},
		{"^0.2.3 excludes minor", "^0.2.3", "0.3.0", false},
		{"^0.0.3 excludes patch", "^0.0.3", "0.0.4", false},
		{"^x matches all", "^x", "999.0.0", true},
		{"^0 includes zero major", "^0", "0.9.0", true},
		{"^0 excludes next major", "^0", "1.0.0", false},
		{"^0.0 includes patch", "^0.0", "0.0.9", true},
		{"^0.0 excludes minor", "^0.0", "0.1.0", false},

		// Tilde ranges
		{"~1.2.3 includes patch", "~1.2.3", "1.2.5", true},
		{"~1.2.3 excludes minor", "~1.2.3", "1.3.0", false},
		{"~1.2.0 includes patch", "~1.2.0", "1.2.9", true},
		{"~1.2.0 excludes minor", "~1.2.0", "1.3.0", false},
		{"~1.0.0 includes patch", "~1.0.0", "1.0.9", true},
		{"~1.0.0 excludes minor", "~1.0.0", "1.1.0", false},
		{"~1.0 includes patch", "~1.0", "1.0.9", true},
		{"~1.0 excludes minor", "~1.0", "1.1.0", false},
		{"~1 includes minor", "~1", "1.9.0", true},
		{"~1 excludes major", "~1", "2.0.0", false},
		{"~x matches all", "~x", "999.0.0", true},
		{"~>1 includes minor", "~>1", "1.9.0", true},
		{"~>1 excludes major", "~>1", "2.0.0", false},

		// X-ranges
		{"1.x includes 1.0.0", "1.x", "1.0.0", true},
		{"1.x includes 1.9.9", "1.x", "1.9.9", true},
		{"1.x excludes 2.0.0", "1.x", "2.0.0", false},
		{"1.2.x includes 1.2.0", "1.2.x", "1.2.0", true},
		{"1.2.x excludes 1.3.0", "1.2.x", "1.3.0", false},
		{"2.x.x includes 2.9.0", "2.x.x", "2.9.0", true},
		{"2 includes minor", "2", "2.9.0", true},
		{"2.3 includes patch", "2.3", "2.3.9", true},
		{"less than partial excludes its release line", "<1.2", "1.2.1", false},
		{"less than or equal wildcard includes earlier", "<=0.7.x", "0.6.2", true},

		// Hyphen ranges
		{"1.0.0 - 2.0.0 includes min", "1.0.0 - 2.0.0", "1.0.0", true},
		{"1.0.0 - 2.0.0 includes max", "1.0.0 - 2.0.0", "2.0.0", true},
		{"1.0.0 - 2.0.0 includes middle", "1.0.0 - 2.0.0", "1.5.0", true},
		{"1.0.0 - 2.0.0 excludes below", "1.0.0 - 2.0.0", "0.9.0", false},
		{"partial hyphen includes upper line", "1 - 2", "2.9.0", true},
		{"partial hyphen excludes next major", "1 - 2", "3.0.0", false},

		// OR ranges
		{"|| includes first", "1.0.0 || 2.0.0", "1.0.0", true},
		{"|| includes second", "1.0.0 || 2.0.0", "2.0.0", true},
		{"|| excludes other", "1.0.0 || 2.0.0", "1.5.0", false},

		// AND ranges (space-separated)
		{"AND satisfies both", ">=1.0.0 <2.0.0", "1.5.0", true},
		{"AND fails first", ">=1.0.0 <2.0.0", "0.9.0", false},
		{"AND fails second", ">=1.0.0 <2.0.0", "2.0.0", false},

		// Wildcards
		{"* matches all", "*", "999.0.0", true},
		{"x matches all", "x", "999.0.0", true},
		{"wildcard excludes prerelease", "*", "1.0.0-pre", false},
		{"caret excludes next-major prerelease", "^1.2.3", "2.0.0-alpha", false},
		{"tab-separated operator", "<\t2.0.0", "0.2.9", true},
	}

	parser := NewParser()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r, err := parser.ParseNative(tt.input, "npm")
			if err != nil {
				t.Fatalf("ParseNative(%q, npm) error = %v", tt.input, err)
			}
			got := r.Contains(tt.version)
			if got != tt.want {
				t.Errorf("Contains(%q) = %v, want %v", tt.version, got, tt.want)
			}
		})
	}
}

func TestParseNpmRangeErrors(t *testing.T) {
	for _, constraint := range []string{"1.x.2", "1.2.3.x", "-", "1.0.0 -", "- 1.0.0", "1.0.0 - 2.0.0 - 3.0.0", "1.0.0 || -"} {
		if _, err := ParseNative(constraint, schemeNPM); err == nil {
			t.Errorf("ParseNative(%q, npm) succeeded", constraint)
		}
	}
}

func TestNpmHyphenEndpoints(t *testing.T) {
	for _, input := range []string{
		"=1.2.3 - 2.3.4", "1.2.3 - =2.3.4", "foo - 2.3.4", "1.2.3 - abc",
		"1.2-alpha - 2", "01 - 2", "1 - 2.0.0-01", "1 - V2.x",
		"1 - 2.0.0-alpha..1", "1.2.3 - 2.3.4 || foo - 3",
	} {
		if _, err := ParseNative(input, schemeNPM); err == nil {
			t.Errorf("ParseNative(%q, npm) succeeded", input)
		}
	}
	for _, input := range []string{
		"1.2.3-alpha - 2.3.4-beta", "1.2 - 2.3", "1.x - 2.x", "v1.2.3 - 2.3.4",
		"1.2.3 - v2.3.4", "1.2.3+build.01 - 2.3.4", "1 - 2 || 4 - 5",
	} {
		if r, err := ParseNative(input, schemeNPM); err != nil || r == nil || r.IsEmpty() {
			t.Errorf("ParseNative(%q, npm) = %v, %v, want a non-empty range", input, r, err)
		}
	}
}

func TestParseNpmIntersectionToVers(t *testing.T) {
	tests := []struct {
		input    string
		want     string
		contains []string
		excludes []string
	}{
		{">=5.0.3 >=4.2.1", "vers:npm/>=5.0.3", []string{"5.0.3"}, []string{"4.2.1"}},
		{">=4.2.1 >=5.0.3 <6.0.0 <7.0.0", "vers:npm/>=5.0.3|<6.0.0", []string{"5.5.0"}, []string{"6.0.0"}},
		{">1.0.0 >=1.0.0", "vers:npm/>1.0.0", []string{"1.0.1"}, []string{"1.0.0"}},
		{"<=2.1 >=1.1 >=1.0", "vers:npm/>=1.1.0|<2.2.0", []string{"2.1.9"}, []string{"1.0.5", "2.2.0"}},
		{"<=2.1 <2.2.0", "vers:npm/<2.2.0", []string{"2.1.9"}, []string{"2.2.0"}},
		{"<2.2.0 <=2.1", "vers:npm/<2.2.0", []string{"2.1.9"}, []string{"2.2.0"}},
		{">1.2 <2.0.0", "vers:npm/>=1.3.0|<2.0.0", []string{"1.3.0"}, []string{"1.2.8"}},
		{"1.2 >=1.2.3", "vers:npm/>=1.2.3|<1.3.0", []string{"1.2.5"}, []string{"1.2.0", "9.0.0"}},
		{"<2.x >=1.0.0", "vers:npm/>=1.0.0|<2.0.0", []string{"1.9.0"}, []string{"2.5.0"}},
		{"^1.2.3 >=1.5.0", "vers:npm/>=1.5.0|<2.0.0", []string{"1.5.0"}, []string{"1.4.0", "2.0.0"}},
		{">=1.0.0 <2.0.0 || >=3.0.0 >=3.1.0", "vers:npm/>=1.0.0|<2.0.0|>=3.1.0", []string{"1.5.0", "3.1.0"}, []string{"3.0.0"}},
		{"1.0.0 || >=2.0.0 <1.0.0", "vers:npm/1.0.0", []string{"1.0.0"}, []string{"2.0.0"}},
		{"1.1.2 1.2.2", "vers:npm/<0.0.0-0", nil, []string{"1.1.2", "1.2.2", "999.0.0"}},
		{">=1.0.0 ^1.2.3 <1.1.0", "vers:npm/<0.0.0-0", nil, []string{"1.0.5", "1.2.3"}},
		{">=2.0.0 <1.0.0 || 1.1.2 1.2.2", "vers:npm/<0.0.0-0", nil, []string{"1.1.2", "2.0.0"}},
	}
	for _, tt := range tests {
		r, err := ParseNative(tt.input, schemeNPM)
		if err != nil {
			t.Errorf("ParseNative(%q, npm): %v", tt.input, err)
			continue
		}
		got := ToVersString(r, schemeNPM)
		if got != tt.want {
			t.Errorf("ParseNative(%q, npm) = %q, want %q", tt.input, got, tt.want)
		}
		reparsed, err := Parse(got)
		if err != nil {
			t.Errorf("Parse(%q): %v", got, err)
			continue
		}
		for _, v := range tt.contains {
			if !r.Contains(v) || !reparsed.Contains(v) {
				t.Errorf("%q: Contains(%q) = %v, reparsed %v, want true", tt.input, v, r.Contains(v), reparsed.Contains(v))
			}
		}
		for _, v := range tt.excludes {
			if r.Contains(v) || reparsed.Contains(v) {
				t.Errorf("%q: Contains(%q) = %v, reparsed %v, want false", tt.input, v, r.Contains(v), reparsed.Contains(v))
			}
		}
	}
}

func TestParseNpmUnsatisfiableIntersection(t *testing.T) {
	for _, input := range []string{"1.1.2 1.2.2", ">=2.0.0 <1.0.0", ">=2.0.0 <1.0.0 || 1.1.2 1.2.2"} {
		r, err := ParseNative(input, schemeNPM)
		if err != nil {
			t.Errorf("ParseNative(%q, npm): %v", input, err)
			continue
		}
		if !r.IsEmpty() {
			t.Errorf("ParseNative(%q, npm) is not empty", input)
		}
	}
	if _, err := ParseNative("1.1.2 1.2.2 1.x.2", schemeNPM); err == nil {
		t.Error("malformed comparator after a contradiction parsed without error")
	}
}

func TestIntersectEmptyNpmRangeToVers(t *testing.T) {
	empty, err := ParseNative("1.1.2 1.2.2", schemeNPM)
	if err != nil {
		t.Fatal(err)
	}
	other, err := ParseNative(">=1.0.0", schemeNPM)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range []*Range{empty.Intersect(other), other.Intersect(empty)} {
		got := ToVersString(r, schemeNPM)
		if got != "vers:npm/<0.0.0-0" {
			t.Errorf("ToVersString = %q, want vers:npm/<0.0.0-0", got)
		}
		reparsed, err := Parse(got)
		if err != nil {
			t.Fatalf("Parse(%q): %v", got, err)
		}
		if r.Contains("1.5.0") || reparsed.Contains("1.5.0") {
			t.Errorf("Contains(1.5.0) = %v, reparsed %v, want false", r.Contains("1.5.0"), reparsed.Contains("1.5.0"))
		}
	}
}

func TestParseGemRange(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		version string
		want    bool
	}{
		// Pessimistic operator
		{"~> 1.2.3 includes patch", "~> 1.2.3", "1.2.5", true},
		{"~> 1.2.3 excludes minor", "~> 1.2.3", "1.3.0", false},
		{"~> 1.2 includes minor", "~> 1.2", "1.5.0", true},
		{"~> 1.2 excludes major", "~> 1.2", "2.0.0", false},
		{"~> 1.0.0 excludes next-minor prerelease", "~> 1.0.0", "1.1.pre", false},
		{"~> 1.0 excludes next-major prerelease", "~> 1.0", "2.0.a", false},

		// Standard constraints
		{">= 1.0.0 includes", ">= 1.0.0", "1.5.0", true},
		{">= 1.0.0 excludes below", ">= 1.0.0", "0.9.0", false},
		{"< 2.0.0 includes", "< 2.0.0", "1.9.9", true},
		{"< 2.0.0 excludes", "< 2.0.0", "2.0.0", false},

		// Comma-separated (AND)
		{">= 1.0.0, < 2.0.0 includes", ">= 1.0.0, < 2.0.0", "1.5.0", true},
		{">= 1.0.0, < 2.0.0 excludes below", ">= 1.0.0, < 2.0.0", "0.9.0", false},
		{">= 1.0.0, < 2.0.0 excludes above", ">= 1.0.0, < 2.0.0", "2.0.0", false},
	}

	parser := NewParser()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r, err := parser.ParseNative(tt.input, "gem")
			if err != nil {
				t.Fatalf("ParseNative(%q, gem) error = %v", tt.input, err)
			}
			got := r.Contains(tt.version)
			if got != tt.want {
				t.Errorf("Contains(%q) = %v, want %v", tt.version, got, tt.want)
			}
		})
	}
}

func TestGemCommaRequirementVersString(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"~> 1.2, >= 1.2.5", "vers:gem/>=1.2.5|<2"},
		{"~> 1.2.3, ~> 1.2", "vers:gem/>=1.2.3|<1.3"},
		{"= 1.2.3, >= 1.0", "vers:gem/1.2.3"},
		{">= 1.0, >= 1.5, < 3, < 2", "vers:gem/>=1.5|<2"},
		{"~> 1.2, != 1.2.7", "vers:gem/>=1.2|!=1.2.7|<2"},
		{"~> 1.2, != 1.5", "vers:gem/>=1.2|!=1.5|<2"},
		{">= 1.0, < 2.0", "vers:gem/>=1.0|<2.0"},
		{"> 1.0, <= 2.0", "vers:gem/>1.0|<=2.0"},
	}
	versions := []string{"0.9", "1.0", "1.1", "1.2", "1.2.3", "1.2.5", "1.2.7", "1.2.9", "1.3", "1.5", "1.9", "2.0", "2.5", "3.0", "5.0.0"}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			r, err := ParseNative(tt.input, "gem")
			if err != nil {
				t.Fatal(err)
			}
			got := ToVersString(r, "gem")
			if got != tt.want {
				t.Errorf("ToVersString(%q) = %q, want %q", tt.input, got, tt.want)
			}
			reparsed, err := Parse(got)
			if err != nil {
				t.Fatalf("Parse(%q): %v", got, err)
			}
			for _, v := range versions {
				if reparsed.Contains(v) != r.Contains(v) {
					t.Errorf("%q: Contains(%q) = %v after the round trip, %v before", got, v, reparsed.Contains(v), r.Contains(v))
				}
			}
		})
	}
}

func TestParsePypiRange(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		version string
		want    bool
	}{
		// Compatible release
		{"~=1.4.2 includes patch", "~=1.4.2", "1.4.5", true},
		{"~=1.4.2 excludes minor", "~=1.4.2", "1.5.0", false},

		// Standard constraints
		{">=1.0.0 includes", ">=1.0.0", "1.5.0", true},
		{"<2.0.0 includes", "<2.0.0", "1.9.9", true},
		{"!=1.5.0 excludes", "!=1.5.0", "1.5.0", false},
		{"!=1.5.0 includes other", "!=1.5.0", "1.4.0", true},
		{"==2 ignores candidate local", "==2", "2.0+deadbeef", true},
		{"!=2 excludes candidate local", "!=2", "2.0+deadbeef", false},
		{"==2.* includes prerelease", "==2.*", "2rc1", true},
		{"==2.0.* excludes next minor", "==2.0.*", "2.1", false},
		{"!=2.* excludes matching prerelease", "!=2.*", "2a1", false},
		{">2 excludes same-release post", ">2", "2.0.post1", false},
		{"<2 excludes same-release prerelease", "<2", "2.0rc1", false},

		// Comma-separated
		{">=1.0.0,<2.0.0 includes", ">=1.0.0,<2.0.0", "1.5.0", true},
		{">=1.0.0,<2.0.0 excludes below", ">=1.0.0,<2.0.0", "0.9.0", false},
	}

	parser := NewParser()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r, err := parser.ParseNative(tt.input, "pypi")
			if err != nil {
				t.Fatalf("ParseNative(%q, pypi) error = %v", tt.input, err)
			}
			got := r.Contains(tt.version)
			if got != tt.want {
				t.Errorf("Contains(%q) = %v, want %v", tt.version, got, tt.want)
			}
		})
	}
}

func TestParseMavenRange(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		version string
		want    bool
	}{
		// Bracket notation
		{"[1.0,2.0] includes min", "[1.0,2.0]", "1.0", true},
		{"[1.0,2.0] includes max", "[1.0,2.0]", "2.0", true},
		{"[1.0,2.0] includes middle", "[1.0,2.0]", "1.5", true},
		{"[1.0,2.0) excludes max", "[1.0,2.0)", "2.0", false},
		{"(1.0,2.0] excludes min", "(1.0,2.0]", "1.0", false},

		// Open-ended
		{"[1.0,) includes above", "[1.0,)", "5.0.0", true},
		{"[1.0,) excludes below", "[1.0,)", "0.9.0", false},
		{"(,2.0] includes below", "(,2.0]", "1.0.0", true},
		{"(,2.0] excludes above", "(,2.0]", "2.0.1", false},

		// Exact version
		{"[1.0] exact match", "[1.0]", "1.0", true},
		{"[1.0] excludes other", "[1.0]", "1.1", false},

		// Simple version (minimum)
		{"1.0 includes minimum", "1.0", "1.0", true},
		{"1.0 includes above", "1.0", "2.0.0", true},
		{"1.0 excludes below", "1.0", "0.9.0", false},

		// Union of ranges
		{"union includes second range", "[1.0,2.0],[3.0,4.0]", "3.5", true},
		{"union includes first range", "[1.0,2.0],[3.0,4.0]", "1.5", true},
		{"union excludes gap", "[1.0,2.0],[3.0,4.0]", "2.5", false},
		{"union excludes above", "[1.0,2.0],[3.0,4.0]", "4.1", false},
		{"union with space", "[1.0,2.0], [3.0,4.0]", "3.5", true},
		{"exclusion form below", "(,1.0],[1.2,)", "0.5", true},
		{"exclusion form gap", "(,1.0],[1.2,)", "1.1", false},
		{"exclusion form above", "(,1.0],[1.2,)", "5.0", true},
		{"union of exact versions", "[1.0],[2.0]", "2.0", true},
		{"union of exact versions gap", "[1.0],[2.0]", "1.5", false},
	}

	parser := NewParser()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r, err := parser.ParseNative(tt.input, "maven")
			if err != nil {
				t.Fatalf("ParseNative(%q, maven) error = %v", tt.input, err)
			}
			got := r.Contains(tt.version)
			if got != tt.want {
				t.Errorf("Contains(%q) = %v, want %v", tt.version, got, tt.want)
			}
		})
	}
}

func TestParseMavenRangeUnionVersString(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"[1.0,2.0],[3.0,4.0]", "vers:maven/>=1.0|<=2.0|>=3.0|<=4.0"},
		{"(,1.0],[1.2,)", "vers:maven/<=1.0|>=1.2"},
		{"[1.0,3.0],[2.0,4.0]", "vers:maven/>=1.0|<=4.0"},
		{"[1.0,2.0],[1.5]", "vers:maven/>=1.0|<=2.0"},
		{"[1.0,2.0],[,]", "vers:maven/*"},
	}

	for _, tt := range tests {
		r, err := ParseNative(tt.input, "maven")
		if err != nil {
			t.Fatalf("ParseNative(%q, maven) error = %v", tt.input, err)
		}
		if got := ToVersString(r, "maven"); got != tt.want {
			t.Errorf("ToVersString(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

func TestParseMavenRangeInvalidUnion(t *testing.T) {
	for _, input := range []string{"[1.0,2.0]],[3.0,4.0]", "[1.0,2.0] [3.0,4.0]", "[1.0,2.0],3.0]"} {
		if _, err := ParseNative(input, "maven"); err == nil {
			t.Errorf("ParseNative(%q, maven) error = nil, want an error", input)
		}
	}
}

func TestParseMavenRangeUnionTooManyConstraints(t *testing.T) {
	p := &Parser{MaxConstraints: 2}
	if _, err := p.ParseNative("[1,2],[3,4],[5,6]", "maven"); !errors.Is(err, ErrTooManyConstraints) {
		t.Errorf("error = %v, want ErrTooManyConstraints", err)
	}
}

func TestParseNugetRange(t *testing.T) {
	// NuGet uses the same syntax as Maven
	tests := []struct {
		name    string
		input   string
		version string
		want    bool
	}{
		{"[1.0,2.0] includes middle", "[1.0,2.0]", "1.5", true},
		{"[1.0,2.0) excludes max", "[1.0,2.0)", "2.0", false},
	}

	parser := NewParser()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r, err := parser.ParseNative(tt.input, "nuget")
			if err != nil {
				t.Fatalf("ParseNative(%q, nuget) error = %v", tt.input, err)
			}
			got := r.Contains(tt.version)
			if got != tt.want {
				t.Errorf("Contains(%q) = %v, want %v", tt.version, got, tt.want)
			}
		})
	}
}

func TestParseNugetRangeRejectsUnion(t *testing.T) {
	if _, err := ParseNative("[1.0,2.0],[3.0,4.0]", "nuget"); err == nil {
		t.Error("ParseNative([1.0,2.0],[3.0,4.0], nuget) error = nil, want an error")
	}
}

func TestParseCargoRange(t *testing.T) {
	// Cargo uses npm-like syntax
	tests := []struct {
		name    string
		input   string
		version string
		want    bool
	}{
		{"^1.2.3 includes minor", "^1.2.3", "1.9.0", true},
		{"^1.2.3 excludes major", "^1.2.3", "2.0.0", false},
		{"~1.2.3 includes patch", "~1.2.3", "1.2.9", true},
		{"~1.2.3 excludes minor", "~1.2.3", "1.3.0", false},
		{"exact ignores build metadata", "=0.1.0+meta", "0.1.0+other", true},
		{"partial upper excludes same-release prerelease", ">1.0.0-alpha, <1.0", "1.0.0-beta", false},
	}

	parser := NewParser()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r, err := parser.ParseNative(tt.input, "cargo")
			if err != nil {
				t.Fatalf("ParseNative(%q, cargo) error = %v", tt.input, err)
			}
			got := r.Contains(tt.version)
			if got != tt.want {
				t.Errorf("Contains(%q) = %v, want %v", tt.version, got, tt.want)
			}
		})
	}
}

func TestParseGoRange(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		version string
		want    bool
	}{
		{">=1.0.0 includes", ">=1.0.0", "1.5.0", true},
		{"<2.0.0 includes", "<2.0.0", "1.9.9", true},
		{">=1.0.0,<2.0.0 includes", ">=1.0.0,<2.0.0", "1.5.0", true},
		{">=1.0.0,<2.0.0 excludes below", ">=1.0.0,<2.0.0", "0.9.0", false},
		{">=1.0.0,<2.0.0 excludes above", ">=1.0.0,<2.0.0", "2.0.0", false},
	}

	parser := NewParser()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r, err := parser.ParseNative(tt.input, "go")
			if err != nil {
				t.Fatalf("ParseNative(%q, go) error = %v", tt.input, err)
			}
			got := r.Contains(tt.version)
			if got != tt.want {
				t.Errorf("Contains(%q) = %v, want %v", tt.version, got, tt.want)
			}
		})
	}
}

func TestParseDebianRange(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		version string
		want    bool
	}{
		{">= 1.0 includes", ">= 1.0", "1.5.0", true},
		{">> 1.0 includes", ">> 1.0", "1.5.0", true},
		{">> 1.0 excludes exact", ">> 1.0", "1.0", false},
		{"<< 2.0 includes", "<< 2.0", "1.9.9", true},
		{"<< 2.0 excludes exact", "<< 2.0", "2.0", false},
	}

	parser := NewParser()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r, err := parser.ParseNative(tt.input, "deb")
			if err != nil {
				t.Fatalf("ParseNative(%q, deb) error = %v", tt.input, err)
			}
			got := r.Contains(tt.version)
			if got != tt.want {
				t.Errorf("Contains(%q) = %v, want %v", tt.version, got, tt.want)
			}
		})
	}
}

func TestParseRpmRange(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		version string
		want    bool
	}{
		{">= 1.0 includes", ">= 1.0", "1.5.0", true},
		{"<= 2.0 includes", "<= 2.0", "1.9.9", true},
		{"<= 2.0 includes exact", "<= 2.0", "2.0", true},
		{"< 2.0 excludes exact", "< 2.0", "2.0", false},
	}

	parser := NewParser()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r, err := parser.ParseNative(tt.input, "rpm")
			if err != nil {
				t.Fatalf("ParseNative(%q, rpm) error = %v", tt.input, err)
			}
			got := r.Contains(tt.version)
			if got != tt.want {
				t.Errorf("Contains(%q) = %v, want %v", tt.version, got, tt.want)
			}
		})
	}
}

func TestParseHexRange(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		version string
		want    bool
	}{
		// Pessimistic operator
		{"~> 1.2.3 includes exact", "~> 1.2.3", "1.2.3", true},
		{"~> 1.2.3 includes patch", "~> 1.2.3", "1.2.9", true},
		{"~> 1.2.3 excludes minor", "~> 1.2.3", "1.3.0", false},
		{"~> 1.2.3 excludes below", "~> 1.2.3", "1.2.2", false},
		{"~> 2.0 includes minor", "~> 2.0", "2.9.9", true},
		{"~> 2.0 excludes major", "~> 2.0", "3.0.0", false},
		{"~> 2.1 includes above", "~> 2.1", "2.9.9", true},
		{"~> 2.1 excludes major", "~> 2.1", "3.0.0", false},
		{"~> 2.1 excludes below", "~> 2.1", "2.0.9", false},

		// Exact match with ==
		{"== 1.2.3 matches", "== 1.2.3", "1.2.3", true},
		{"== 1.2.3 excludes above", "== 1.2.3", "1.2.4", false},
		{"== 1.2.3 excludes below", "== 1.2.3", "1.2.2", false},

		// Comparison operators
		{">= 1.0.0 includes exact", ">= 1.0.0", "1.0.0", true},
		{">= 1.0.0 includes above", ">= 1.0.0", "2.0.0", true},
		{">= 1.0.0 excludes below", ">= 1.0.0", "0.9.0", false},
		{"> 1.0.0 excludes exact", "> 1.0.0", "1.0.0", false},
		{"> 1.0.0 includes above", "> 1.0.0", "1.0.1", true},
		{"<= 2.0.0 includes exact", "<= 2.0.0", "2.0.0", true},
		{"<= 2.0.0 excludes above", "<= 2.0.0", "2.0.1", false},
		{"< 2.0.0 excludes exact", "< 2.0.0", "2.0.0", false},
		{"< 2.0.0 includes below", "< 2.0.0", "1.9.9", true},

		// Not equal
		{"!= 1.5.0 includes other", "!= 1.5.0", "1.4.0", true},
		{"!= 1.5.0 includes above", "!= 1.5.0", "1.6.0", true},
		{"!= 1.5.0 excludes exact", "!= 1.5.0", "1.5.0", false},

		// And conjunction
		{">= 1.0.0 and < 2.0.0 includes", ">= 1.0.0 and < 2.0.0", "1.5.0", true},
		{">= 1.0.0 and < 2.0.0 excludes below", ">= 1.0.0 and < 2.0.0", "0.9.0", false},
		{">= 1.0.0 and < 2.0.0 excludes above", ">= 1.0.0 and < 2.0.0", "2.0.0", false},

		// Or disjunction
		{"~> 1.0 or ~> 2.0 includes first", "~> 1.0 or ~> 2.0", "1.5.0", true},
		{"~> 1.0 or ~> 2.0 includes second", "~> 1.0 or ~> 2.0", "2.5.0", true},
		{"~> 1.0 or ~> 2.0 excludes above", "~> 1.0 or ~> 2.0", "3.0.0", false},

		// Combined and/or with exclusion
		{"~> 1.0 and != 1.5.0 includes", "~> 1.0 and != 1.5.0", "1.4.0", true},
		{"~> 1.0 and != 1.5.0 excludes version", "~> 1.0 and != 1.5.0", "1.5.0", false},
		{"~> 1.0 and != 1.5.0 excludes major", "~> 1.0 and != 1.5.0", "2.0.0", false},
	}

	parser := NewParser()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r, err := parser.ParseNative(tt.input, "hex")
			if err != nil {
				t.Fatalf("ParseNative(%q, hex) error = %v", tt.input, err)
			}
			got := r.Contains(tt.version)
			if got != tt.want {
				t.Errorf("Contains(%q) = %v, want %v", tt.version, got, tt.want)
			}
		})
	}
}

func TestParseHexElixirAlias(t *testing.T) {
	parser := NewParser()
	r, err := parser.ParseNative("~> 1.2.3", "elixir")
	if err != nil {
		t.Fatalf("ParseNative with elixir scheme error = %v", err)
	}
	if !r.Contains("1.2.3") {
		t.Error("elixir scheme should contain 1.2.3")
	}
	if r.Contains("1.3.0") {
		t.Error("elixir scheme should not contain 1.3.0")
	}
}

func TestParseConanHyphenIsAnError(t *testing.T) {
	for _, input := range []string{
		"1 - 2",
		"1  - 2",
		" 1 - 2 ",
		">=1.0 1 - 2",
		"1 - 2 <3",
		"1 - 2 || >=3",
		"1 - 2, include_prerelease",
	} {
		r, err := ParseNative(input, "conan")
		if err == nil {
			t.Errorf("ParseNative(%q, conan) = %v, want an error", input, r)
		}
	}

	r, err := ParseNative(">=1.0 <2.0 || ^3.1", "conan")
	if err != nil {
		t.Fatalf("ParseNative(conan) error = %v", err)
	}
	for version, want := range map[string]bool{"1.5": true, "2.0": false, "3.2": true, "4.0": false} {
		if got := r.Contains(version); got != want {
			t.Errorf("Contains(%q) = %v, want %v", version, got, want)
		}
	}
}

func TestToVersString(t *testing.T) {
	parser := NewParser()

	tests := []struct {
		name   string
		r      *Range
		scheme string
		want   string
	}{
		{"unbounded", Unbounded(), "npm", "vers:npm/*"},
		{"empty", Empty(), "npm", "vers:npm/<0.0.0-0"},
		{"exact", Exact("1.0.0"), "npm", "vers:npm/1.0.0"},
		{
			"equivalent versions sorted by spelling",
			NewRange([]Interval{ExactInterval("1.0"), ExactInterval("1")}),
			"maven",
			"vers:maven/1|1.0",
		},
		{
			"conan numeric and text versions",
			NewRange([]Interval{ExactInterval("2"), ExactInterval("10"), ExactInterval("1a")}),
			"conan",
			"vers:conan/1a|2|10",
		},
		{"greater than", GreaterThan("1.0.0", true), "npm", "vers:npm/>=1.0.0"},
		{"less than", LessThan("2.0.0", false), "npm", "vers:npm/<2.0.0"},
		{
			"range",
			NewRange([]Interval{NewInterval("1.0.0", "2.0.0", true, false)}),
			"npm",
			"vers:npm/>=1.0.0|<2.0.0",
		},
		{
			"schemeless pypi calver range",
			NewRange([]Interval{NewInterval("2016.11.0", "3003rc1", true, false)}),
			"pypi",
			"vers:pypi/>=2016.11.0|<3003rc1",
		},
		{
			"schemeless pypi dev range",
			NewRange([]Interval{NewInterval("0.5.0b3.dev13", "0.5.0b3.dev97", true, false)}),
			"pypi",
			"vers:pypi/>=0.5.0b3.dev13|<0.5.0b3.dev97",
		},
		{
			"schemeless empty interval",
			NewRange([]Interval{NewInterval("2.0", "1.0", true, false)}),
			"pypi",
			"vers:pypi/",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := parser.ToVersString(tt.r, tt.scheme)
			if got != tt.want {
				t.Errorf("ToVersString() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestToVersStringCanonicalizesScheme(t *testing.T) {
	gem, err := ParseNative("~> 1.2", "rubygems")
	if err != nil {
		t.Fatal(err)
	}
	if got := ToVersString(gem, "rubygems"); got != "vers:gem/>=1.2|<2" {
		t.Errorf("ToVersString with alias scheme = %q, want vers:gem/>=1.2|<2", got)
	}

	untyped := NewRange([]Interval{GreaterThanInterval("v1.2.3", true)})
	if got := ToVersString(untyped, "golang"); got != "vers:go/>=v1.2.3" {
		t.Errorf("ToVersString untyped with alias = %q, want vers:go/>=v1.2.3", got)
	}

	npm, err := ParseNative("^1.2.3", "npm")
	if err != nil {
		t.Fatal(err)
	}
	if got := ToVersString(npm, "pypi"); got != "vers:npm/>=1.2.3|<2.0.0" {
		t.Errorf("ToVersString ignored typed range scheme = %q, want vers:npm/>=1.2.3|<2.0.0", got)
	}
}

func TestToVersStringEncodesMetacharacters(t *testing.T) {
	parser := NewParser()

	// A version string containing a VERS separator should be percent-encoded
	r := Exact("1.0|2.0")
	got := parser.ToVersString(r, "deb")
	if strings.Contains(got, "|2.0") && !strings.Contains(got, "%7C") {
		t.Errorf("ToVersString should encode | in version, got %q", got)
	}

	// Roundtrip: parse the encoded output and check containment
	parsed, err := parser.Parse(got)
	if err != nil {
		t.Fatalf("Parse(ToVersString()) failed: %v", err)
	}
	if !parsed.Contains("1.0|2.0") {
		t.Error("roundtrip should preserve exact version with metacharacter")
	}

	percent := parser.ToVersString(Exact("1.0%2F0"), "npm")
	if percent != "vers:npm/1.0%252F0" {
		t.Errorf("ToVersString() with percent = %q, want %q", percent, "vers:npm/1.0%252F0")
	}
	parsed, err = parser.Parse(percent)
	if err != nil {
		t.Fatalf("Parse(%q): %v", percent, err)
	}
	if version, ok := parsed.ExactVersion(); !ok || version != "1.0%2F0" {
		t.Errorf("Parse(%q).ExactVersion() = %q, %v, want %q, true", percent, version, ok, "1.0%2F0")
	}
}

func TestPublicAPISatisfies(t *testing.T) {
	tests := []struct {
		name       string
		version    string
		constraint string
		scheme     string
		want       bool
	}{
		{"vers URI", "1.5.0", "vers:npm/>=1.0.0", "", true},
		{"npm native", "1.5.0", "^1.0.0", "npm", true},
		{"gem native", "1.5.0", "~> 1.0", "gem", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Satisfies(tt.version, tt.constraint, tt.scheme)
			if err != nil {
				t.Fatalf("Satisfies() error = %v", err)
			}
			if got != tt.want {
				t.Errorf("Satisfies() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestNpmParseManyClauses(t *testing.T) {
	// Build a constraint with many || parts. Before the fix, this was O(n^3)
	// and would take seconds or minutes. Now it should complete quickly.
	parts := make([]string, 500)
	for i := range parts {
		parts[i] = fmt.Sprintf(">=%d.0.0 <%d.0.0", i, i+1)
	}
	input := strings.Join(parts, " || ")

	// Above the default limits, so raise them.
	p := &Parser{MaxLength: len(input), MaxConstraints: len(parts)}
	r, err := p.ParseNative(input, "npm")
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}
	if r == nil || r.IsEmpty() {
		t.Error("expected non-empty range")
	}
}

func TestParseNpmHyphenRangeOnlyAsAWholeComparatorSet(t *testing.T) {
	for _, input := range []string{
		"1.2.3 - 2.3.4 <2.0.0",
		"<2.0.0 1.2.3 - 2.3.4",
		"1.2.3 - 2.3.4 >=1.5.0",
		"1.2.3 - 2.3.4 ^1.0.0",
		"1.2.3 - 2.3.4 5.0.0",
		"1.2.3 - <2.0.0",
		"^1.0.0 - 2.0.0",
		"1 - 2 - 3",
		"=1.2.3 - 2.3.4",
		"=v1.2.3 - 2.3.4",
		"foo - 2.3.4",
		"1.2.3 - =2.3.4",
		"1.2.3 - abc",
	} {
		if r, err := ParseNative(input, "npm"); err == nil {
			t.Errorf("ParseNative(%q, npm) = %v, want an error", input, r)
		}
	}

	for input, version := range map[string]string{
		"1.2.3 - 2.3.4":                  "2.3.4",
		"1.2.3 - 2.3.4 || <1.0.0":        "0.5.0",
		"1.2.3 - 2.3.4 || 5.0.0 - 6.0.0": "5.5.0",
		"1 - 2":                          "2.9.0",
		"v1.2.3 - v2.3.4":                "2.0.0",
		"1.2.3-alpha - 2.3.4-beta":       "2.0.0",
		"1.2.3+build - 2.3.4":            "2.0.0",
		"1.2.3\t-\t2.3.4":                "2.0.0",
	} {
		r, err := ParseNative(input, "npm")
		if err != nil {
			t.Errorf("ParseNative(%q, npm): %v", input, err)
			continue
		}
		if !r.Contains(version) {
			t.Errorf("ParseNative(%q, npm) does not contain %s", input, version)
		}
	}
}

func TestParseNpmRejectsAMalformedVersionInAnyComparator(t *testing.T) {
	for _, input := range []string{
		"1.2.3-<2",
		"V1.2.3",
		">=V1.2.3",
		"01.2.3",
		"1.02.3",
		"1.2.03",
		"^01.2.3",
		"~1.02.3",
		"1-alpha",
		"1.2-alpha",
		">=1-alpha",
		"1.2.3-01",
		"1.2.3-alpha..1",
		"1.2.3-alpha.01",
		"1.2.3+",
		"<1.2.3-<2 || 2.0.0",
		// A doubled operator is not a version. node-semver rejects all six.
		"<<1.2.3",
		">==1.2.3",
		"==1.2.3",
		"~~1.2.3",
		"^^1.2.3",
		"^>1.2.3",
		// node-semver accepts all eight of these, but main returned a range
		// with the raw string as a bound, so an error is the better result.
		"1+build",
		"1.2+build",
		">=1+build",
		"1.x+build",
		"1.2.x-alpha",
		"1.2.3+a+b",
		"~=1.2.3",
		"^=1.2.3",
	} {
		if r, err := ParseNative(input, "npm"); err == nil {
			t.Errorf("ParseNative(%q, npm) = %v, want an error", input, r)
		}
	}

	for _, input := range []string{
		"1.2.3",
		"v1.2.3",
		"=1.2.3",
		">=1.2.3",
		">= 1.2.3",
		"1.2.3-alpha.1",
		"1.2.3-0",
		"1.2.3-a.0b",
		"1.2.3+build.01",
		"^0.0.3",
		"^1.2.x",
		"~1.2",
		">=1.x",
		"1.x",
		"1.2.*",
		"*",
		"",
		"1.2.3 || 2.x",
		">=1.0.0 <2.0.0",
	} {
		if _, err := ParseNative(input, "npm"); err != nil {
			t.Errorf("ParseNative(%q, npm): %v", input, err)
		}
	}
}

func TestParseCargoRejectsAMalformedVersionInAComparator(t *testing.T) {
	for _, input := range []string{
		">=01.2.3",
		">=1.2.3-01",
		">=V1.2.3",
		">=1+build",
	} {
		if r, err := ParseNative(input, "cargo"); err == nil {
			t.Errorf("ParseNative(%q, cargo) = %v, want an error", input, r)
		}
	}

	for _, input := range []string{
		">=1.2.3+build",
		">=1.2, <2",
	} {
		if _, err := ParseNative(input, "cargo"); err != nil {
			t.Errorf("ParseNative(%q, cargo): %v", input, err)
		}
	}
}

func TestParseNpmEdgeHyphenVersions(t *testing.T) {
	for _, input := range []string{
		"-2.3.4",
		"1.2.3-",
		">=-2.3.4",
		"<1.2.3-",
		"^1.2.3-",
		"~-1.2.3",
		"1.2.3- || 2.0.0",
		"1.2.3- <2.0.0",
		"1.2.3 -2.3.4",
		"1.2.3- 2.3.4",
		"1.2.3- - 2.0.0",
		"1.2.3 - -2.3.4",
	} {
		if r, err := ParseNative(input, "npm"); err == nil {
			t.Errorf("ParseNative(%q, npm) = %v, want an error", input, r)
		}
	}

	for input, version := range map[string]string{
		"1.2.3-alpha-":        "1.2.3-alpha-",
		"1.2.3--":             "1.2.3--",
		">=1.2.3-rc.1-":       "1.2.3",
		"^1.2.3-a-":           "1.5.0",
		"1.2.3 - 2.0.0-rc-":   "2.0.0-rc-",
		"1.2.3-alpha":         "1.2.3-alpha",
		">=1.2.3-0":           "1.2.3",
		"^1.2.3-alpha.1":      "1.5.0",
		"1.2.3+build-1":       "1.2.3",
		"1.2.3-rc-1 || 2.0.0": "2.0.0",
	} {
		r, err := ParseNative(input, "npm")
		if err != nil {
			t.Errorf("ParseNative(%q, npm): %v", input, err)
			continue
		}
		if !r.Contains(version) {
			t.Errorf("ParseNative(%q, npm) does not contain %s", input, version)
		}
	}
}
