package vers

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

func joinN(n int, sep string, item func(int) string) string {
	parts := make([]string, n)
	for i := range parts {
		parts[i] = item(i)
	}
	return strings.Join(parts, sep)
}

var constraintListCases = []struct {
	name   string
	scheme string
	sep    string
	item   func(int) string
}{
	{"generic", "generic", "|", func(i int) string { return fmt.Sprintf("!=%d.0", i) }},
	{"npm or", "npm", " || ", func(i int) string { return fmt.Sprintf("%d.0.0", i) }},
	{"npm and", "npm", " ", func(i int) string { return fmt.Sprintf(">=%d.0.0", i) }},
	{"gem", "gem", ",", func(i int) string { return fmt.Sprintf("!= %d.0", i) }},
	{"pypi", "pypi", ",", func(i int) string { return fmt.Sprintf("!=%d.0", i) }},
	{"cargo", "cargo", ",", func(i int) string { return fmt.Sprintf(">=%d.0.0", i) }},
	{"composer or", "composer", " || ", func(i int) string { return fmt.Sprintf("%d.0", i) }},
	{"composer and", "composer", " ", func(i int) string { return fmt.Sprintf("!=%d.0", i) }},
	{"pub", "pub", " ", func(i int) string { return fmt.Sprintf(">=%d.0.0", i) }},
	{"hex or", "hex", " or ", func(i int) string { return fmt.Sprintf("== %d.0.0", i) }},
	{"hex and", "hex", " and ", func(i int) string { return fmt.Sprintf("!= %d.0.0", i) }},
	{"go", "go", ",", func(i int) string { return fmt.Sprintf(">=%d.0.0", i) }},
	{"conan or", "conan", "||", func(i int) string { return fmt.Sprintf("%d.0", i) }},
	{"conan and", "conan", " ", func(i int) string { return fmt.Sprintf(">%d.0", i) }},
	{"openssl", "openssl", ",", func(i int) string { return fmt.Sprintf("3.0.%d", i) }},
	{"nginx", "nginx", ",", func(i int) string { return fmt.Sprintf("1.0.%d", i) }},
}

func parseCase(p *Parser, scheme, input string) error {
	_, err := p.ParseNative(input, scheme)
	return err
}

func TestConstraintLimit(t *testing.T) {
	for _, tc := range constraintListCases {
		t.Run(tc.name, func(t *testing.T) {
			atLimit := joinN(DefaultMaxConstraints, tc.sep, tc.item)
			if err := parseCase(NewParser(), tc.scheme, atLimit); errors.Is(err, ErrTooManyConstraints) {
				t.Errorf("%d constraints rejected: %v", DefaultMaxConstraints, err)
			}
			over := joinN(DefaultMaxConstraints+1, tc.sep, tc.item)
			if len(over) > DefaultMaxLength {
				t.Fatalf("fixture is %d bytes, over the length limit", len(over))
			}
			for name, p := range map[string]*Parser{"NewParser": NewParser(), "zero Parser": {}} {
				if err := parseCase(p, tc.scheme, over); !errors.Is(err, ErrTooManyConstraints) {
					t.Errorf("%s: %d constraints: got %v, want ErrTooManyConstraints", name, DefaultMaxConstraints+1, err)
				}
			}
			raised := &Parser{MaxConstraints: DefaultMaxConstraints + 1}
			if err := parseCase(raised, tc.scheme, over); errors.Is(err, ErrTooManyConstraints) {
				t.Errorf("MaxConstraints %d: %v", DefaultMaxConstraints+1, err)
			}
		})
	}
}

func TestExplicitConstraintLimit(t *testing.T) {
	p := &Parser{MaxConstraints: 2}
	if _, err := p.Parse("vers:maven/1|2"); err != nil {
		t.Fatal(err)
	}
	if _, err := p.Parse("vers:maven/1|2|3"); !errors.Is(err, ErrTooManyConstraints) {
		t.Fatalf("Parse returned %v, want ErrTooManyConstraints", err)
	}
	if _, err := p.ParseNative(">=1,!=2|!=3|!=4", "pypi"); !errors.Is(err, ErrTooManyConstraints) {
		t.Fatalf("ParseNative returned %v, want ErrTooManyConstraints", err)
	}
}

func TestLengthLimit(t *testing.T) {
	versAt := "vers:npm/>=1.0.0|<" + strings.Repeat("9", DefaultMaxVersLength-len("vers:npm/>=1.0.0|<"))
	nativeAt := ">=1.0.0 <" + strings.Repeat("9", DefaultMaxLength-len(">=1.0.0 <"))
	for _, tc := range []struct {
		name  string
		parse func(*Parser, string) error
		input string
		limit int
	}{
		{"Parse", func(p *Parser, s string) error { _, err := p.Parse(s); return err }, versAt, DefaultMaxVersLength},
		{"ParseNative", func(p *Parser, s string) error { _, err := p.ParseNative(s, "npm"); return err }, nativeAt, DefaultMaxLength},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.parse(NewParser(), tc.input); errors.Is(err, ErrRangeTooLong) {
				t.Errorf("%d bytes rejected: %v", len(tc.input), err)
			}
			over := tc.input + "9"
			for name, p := range map[string]*Parser{"NewParser": NewParser(), "zero Parser": {}} {
				err := tc.parse(p, over)
				if !errors.Is(err, ErrRangeTooLong) {
					t.Fatalf("%s: %d bytes: got %v, want ErrRangeTooLong", name, len(over), err)
				}
				if want := fmt.Sprintf("(%d > %d)", len(over), tc.limit); !strings.Contains(err.Error(), want) {
					t.Errorf("%s: error %q does not say %s", name, err, want)
				}
			}
			if err := tc.parse(&Parser{MaxLength: len(over)}, over); errors.Is(err, ErrRangeTooLong) {
				t.Errorf("MaxLength %d: %v", len(over), err)
			}
			if err := tc.parse(&Parser{MaxLength: 10}, tc.input[:11]); !errors.Is(err, ErrRangeTooLong) {
				t.Errorf("MaxLength 10, 11 bytes: got %v", err)
			}
		})
	}
}

func TestPackageFunctionsUseDefaultLimits(t *testing.T) {
	if _, err := Parse("vers:pypi/" + strings.Repeat("1", DefaultMaxVersLength)); !errors.Is(err, ErrRangeTooLong) {
		t.Errorf("Parse: got %v", err)
	}
	if _, err := ParseNative(strings.Repeat("1", DefaultMaxLength+1), "npm"); !errors.Is(err, ErrRangeTooLong) {
		t.Errorf("ParseNative: got %v", err)
	}
}

func TestParseDropsRepeatedVersions(t *testing.T) {
	const n = 3000
	r, err := Parse("vers:maven/2|>=1|" + joinN(n, "|", func(int) string { return "2" }) + "|<3|5")
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if got, want := ToVersString(r, "maven"), "vers:maven/>=1|2|<3|5"; got != want {
		t.Errorf("ToVersString = %s, want %s", got, want)
	}
	for version, want := range map[string]bool{"0.5": true, "2": true, "4": true, "5": true} {
		if got := r.Contains(version); got != want {
			t.Errorf("Contains(%q) = %v, want %v", version, got, want)
		}
	}
	if got := len(r.Intersect(r).Intervals); got != 1 {
		t.Errorf("self-intersection has %d intervals, want 1", got)
	}
}

// OSV advisories list affected versions one by one; the largest have
// thousands of entries.
func TestParseLongVersionEnumeration(t *testing.T) {
	const n = 3000
	r, err := Parse("vers:maven/" + joinN(n, "|", func(i int) string { return fmt.Sprintf("=2.%d", n-1-i) }))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	want := "vers:maven/" + joinN(n, "|", func(i int) string { return fmt.Sprintf("2.%d", i) })
	if got := ToVersString(r, "maven"); got != want {
		t.Fatal("serialized versions are out of order or missing")
	}
	if !r.Contains("2.1500") || r.Contains("2.1500.1") || r.Contains("3.0") {
		t.Errorf("Contains gave wrong results for a %d-version enumeration", n)
	}
	if got, ok := r.MinimumVersion(); !ok || got != "2.0" {
		t.Errorf("MinimumVersion() = (%q, %v), want (\"2.0\", true)", got, ok)
	}
}
