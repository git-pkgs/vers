package vers

import (
	"fmt"
	"slices"
	"testing"
)

func TestRangeContains(t *testing.T) {
	tests := []struct {
		name    string
		r       *Range
		version string
		want    bool
	}{
		{
			"single interval contains",
			NewRange([]Interval{NewInterval("1.0.0", "2.0.0", true, false)}),
			"1.5.0",
			true,
		},
		{
			"single interval excludes below",
			NewRange([]Interval{NewInterval("1.0.0", "2.0.0", true, false)}),
			"0.9.0",
			false,
		},
		{
			"single interval excludes above",
			NewRange([]Interval{NewInterval("1.0.0", "2.0.0", true, false)}),
			"2.0.0",
			false,
		},
		{
			"multiple intervals (union)",
			NewRange([]Interval{
				NewInterval("1.0.0", "2.0.0", true, true),
				NewInterval("3.0.0", "4.0.0", true, true),
			}),
			"3.5.0",
			true,
		},
		{
			"gap between intervals",
			NewRange([]Interval{
				NewInterval("1.0.0", "2.0.0", true, true),
				NewInterval("3.0.0", "4.0.0", true, true),
			}),
			"2.5.0",
			false,
		},
		{
			"exclusion",
			&Range{
				Intervals:  []Interval{NewInterval("1.0.0", "3.0.0", true, true)},
				Exclusions: []string{"2.0.0"},
			},
			"2.0.0",
			false,
		},
		{
			"exclusion allows other versions",
			&Range{
				Intervals:  []Interval{NewInterval("1.0.0", "3.0.0", true, true)},
				Exclusions: []string{"2.0.0"},
			},
			"2.1.0",
			true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.r.Contains(tt.version)
			if got != tt.want {
				t.Errorf("Contains(%q) = %v, want %v", tt.version, got, tt.want)
			}
		})
	}
}

func TestRangeIsEmpty(t *testing.T) {
	tests := []struct {
		name string
		r    *Range
		want bool
	}{
		{"no intervals", &Range{}, true},
		{"empty intervals only", NewRange([]Interval{EmptyInterval()}), true},
		{"valid interval", NewRange([]Interval{NewInterval("1.0.0", "2.0.0", true, true)}), false},
		{"unbounded", Unbounded(), false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.r.IsEmpty()
			if got != tt.want {
				t.Errorf("IsEmpty() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestRangeIsUnbounded(t *testing.T) {
	tests := []struct {
		name string
		r    *Range
		want bool
	}{
		{"unbounded", Unbounded(), true},
		{"bounded", NewRange([]Interval{NewInterval("1.0.0", "2.0.0", true, true)}), false},
		{
			"unbounded with exclusion",
			&Range{
				Intervals:  []Interval{UnboundedInterval()},
				Exclusions: []string{"1.0.0"},
			},
			false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.r.IsUnbounded()
			if got != tt.want {
				t.Errorf("IsUnbounded() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestRangeExactVersion(t *testing.T) {
	tests := []struct {
		name        string
		rangeValue  *Range
		wantVersion string
		wantOK      bool
	}{
		{name: "nil range"},
		{name: "empty range", rangeValue: Empty()},
		{name: "unbounded range", rangeValue: Unbounded()},
		{name: "exact range", rangeValue: Exact("1.2.3"), wantVersion: "1.2.3", wantOK: true},
		{
			name: "scheme equivalent bounds",
			rangeValue: &Range{
				Intervals: []Interval{NewInterval("1.0", "1.0.0", true, true)},
				Scheme:    "pypi",
			},
			wantVersion: "1.0",
			wantOK:      true,
		},
		{
			name:       "exclusive bound",
			rangeValue: NewRange([]Interval{NewInterval("1.2.3", "1.2.3", true, false)}),
		},
		{
			name:       "bounded range",
			rangeValue: NewRange([]Interval{NewInterval("1.0.0", "2.0.0", true, true)}),
		},
		{
			name: "matching exclusion",
			rangeValue: &Range{
				Intervals:  []Interval{ExactInterval("1.2.3")},
				Exclusions: []string{"1.2.3"},
			},
		},
		{
			name: "unrelated exclusion",
			rangeValue: &Range{
				Intervals:  []Interval{ExactInterval("1.2.3")},
				Exclusions: []string{"2.0.0"},
			},
			wantVersion: "1.2.3",
			wantOK:      true,
		},
		{
			name: "multiple intervals",
			rangeValue: NewRange([]Interval{
				ExactInterval("1.2.3"),
				ExactInterval("2.0.0"),
			}),
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			gotVersion, gotOK := test.rangeValue.ExactVersion()
			if gotVersion != test.wantVersion || gotOK != test.wantOK {
				t.Errorf("ExactVersion() = (%q, %v), want (%q, %v)",
					gotVersion, gotOK, test.wantVersion, test.wantOK)
			}
		})
	}
}

func TestRangeMinimumVersion(t *testing.T) {
	tests := []struct {
		name        string
		rangeValue  *Range
		wantVersion string
		wantOK      bool
	}{
		{name: "nil range"},
		{name: "empty range", rangeValue: Empty()},
		{name: "unbounded range", rangeValue: Unbounded()},
		{
			name:        "inclusive lower bound",
			rangeValue:  NewRange([]Interval{NewInterval("1.2.3", "2.0.0", true, false)}),
			wantVersion: "1.2.3",
			wantOK:      true,
		},
		{
			name:       "exclusive lower bound",
			rangeValue: NewRange([]Interval{NewInterval("1.2.3", "2.0.0", false, false)}),
		},
		{
			name: "excluded lower bound",
			rangeValue: &Range{
				Intervals:  []Interval{NewInterval("1.2.3", "2.0.0", true, false)},
				Exclusions: []string{"1.2.3"},
			},
		},
		{
			name: "excluded exact interval before included interval",
			rangeValue: &Range{
				Intervals: []Interval{
					ExactInterval("1.0.0"),
					ExactInterval("2.0.0"),
				},
				Exclusions: []string{"1.0.0"},
			},
			wantVersion: "2.0.0",
			wantOK:      true,
		},
		{
			name: "unsorted intervals",
			rangeValue: NewRange([]Interval{
				ExactInterval("2.0.0"),
				ExactInterval("1.0.0"),
			}),
			wantVersion: "1.0.0",
			wantOK:      true,
		},
		{
			name: "equivalent inclusive and exclusive bounds",
			rangeValue: NewRange([]Interval{
				NewInterval("1.0.0", "2.0.0", false, false),
				NewInterval("1.0.0", "1.5.0", true, false),
			}),
			wantVersion: "1.0.0",
			wantOK:      true,
		},
		{
			name: "scheme equivalent bounds",
			rangeValue: &Range{
				Intervals: []Interval{
					ExactInterval("2.0"),
					ExactInterval("1.0.0"),
				},
				Scheme: "pypi",
			},
			wantVersion: "1.0.0",
			wantOK:      true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			gotVersion, gotOK := test.rangeValue.MinimumVersion()
			if gotVersion != test.wantVersion || gotOK != test.wantOK {
				t.Errorf("MinimumVersion() = (%q, %v), want (%q, %v)",
					gotVersion, gotOK, test.wantVersion, test.wantOK)
			}
		})
	}
}

func TestRangeMinimumVersionFromNativeConstraint(t *testing.T) {
	tests := []struct {
		constraint  string
		scheme      string
		wantVersion string
		wantOK      bool
	}{
		{constraint: "^1.2.3", scheme: "npm", wantVersion: "1.2.3", wantOK: true},
		{constraint: "1.2.3 || 2.0.0", scheme: "npm", wantVersion: "1.2.3", wantOK: true},
		{constraint: "<3", scheme: "npm"},
		{constraint: ">=1.0.0,!=1.0.0", scheme: "pypi"},
	}

	for _, test := range tests {
		t.Run(test.scheme+" "+test.constraint, func(t *testing.T) {
			rangeValue, err := ParseNative(test.constraint, test.scheme)
			if err != nil {
				t.Fatal(err)
			}
			gotVersion, gotOK := rangeValue.MinimumVersion()
			if gotVersion != test.wantVersion || gotOK != test.wantOK {
				t.Errorf("MinimumVersion() = (%q, %v), want (%q, %v)",
					gotVersion, gotOK, test.wantVersion, test.wantOK)
			}
		})
	}
}

func TestRangeUnion(t *testing.T) {
	tests := []struct {
		name    string
		r1      *Range
		r2      *Range
		version string
		want    bool
	}{
		{
			"union of non-overlapping",
			NewRange([]Interval{NewInterval("1.0.0", "2.0.0", true, true)}),
			NewRange([]Interval{NewInterval("3.0.0", "4.0.0", true, true)}),
			"3.5.0",
			true,
		},
		{
			"union of overlapping",
			NewRange([]Interval{NewInterval("1.0.0", "3.0.0", true, true)}),
			NewRange([]Interval{NewInterval("2.0.0", "4.0.0", true, true)}),
			"3.5.0",
			true,
		},
		{
			"union preserves first range",
			NewRange([]Interval{NewInterval("1.0.0", "2.0.0", true, true)}),
			NewRange([]Interval{NewInterval("3.0.0", "4.0.0", true, true)}),
			"1.5.0",
			true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.r1.Union(tt.r2)
			got := result.Contains(tt.version)
			if got != tt.want {
				t.Errorf("Union().Contains(%q) = %v, want %v", tt.version, got, tt.want)
			}
		})
	}
}

func TestRangeIntersect(t *testing.T) {
	tests := []struct {
		name    string
		r1      *Range
		r2      *Range
		version string
		want    bool
	}{
		{
			"intersection of overlapping",
			NewRange([]Interval{NewInterval("1.0.0", "3.0.0", true, true)}),
			NewRange([]Interval{NewInterval("2.0.0", "4.0.0", true, true)}),
			"2.5.0",
			true,
		},
		{
			"intersection excludes non-overlap from first",
			NewRange([]Interval{NewInterval("1.0.0", "3.0.0", true, true)}),
			NewRange([]Interval{NewInterval("2.0.0", "4.0.0", true, true)}),
			"1.5.0",
			false,
		},
		{
			"intersection excludes non-overlap from second",
			NewRange([]Interval{NewInterval("1.0.0", "3.0.0", true, true)}),
			NewRange([]Interval{NewInterval("2.0.0", "4.0.0", true, true)}),
			"3.5.0",
			false,
		},
		{
			"non-overlapping produces empty",
			NewRange([]Interval{NewInterval("1.0.0", "2.0.0", true, true)}),
			NewRange([]Interval{NewInterval("3.0.0", "4.0.0", true, true)}),
			"1.5.0",
			false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.r1.Intersect(tt.r2)
			got := result.Contains(tt.version)
			if got != tt.want {
				t.Errorf("Intersect().Contains(%q) = %v, want %v", tt.version, got, tt.want)
			}
		})
	}
}

func TestIntersectUnsortedIntervals(t *testing.T) {
	left, err := Parse("vers:maven/>2.10|2.8|<2.2|2.8")
	if err != nil {
		t.Fatal(err)
	}
	right, err := Parse("vers:maven/>=2.8|<=2.10|2.1|2.2|2.11")
	if err != nil {
		t.Fatal(err)
	}
	want := []Interval{ExactInterval("2.1"), ExactInterval("2.8"), ExactInterval("2.11")}
	for _, r := range []*Range{left.Intersect(right), right.Intersect(left)} {
		if !slices.Equal(r.Intervals, want) {
			t.Errorf("intersection = %v, want %v", r.Intervals, want)
		}
	}
}

// These schemes' comparisons are not a consistent ordering for every pair
// of valid versions.
func TestIntersectInconsistentOrdering(t *testing.T) {
	for _, tc := range []struct{ a, b, version string }{
		{"vers:composer/2|10|15.x-dev", "vers:composer/15.x-dev", "15.x-dev"},
		{"vers:maven/<1", "vers:maven/1.x|1-rc", "1-rc"},
		{"vers:alpm/1-1|1", "vers:alpm/1-2", "1-2"},
	} {
		a, err := Parse(tc.a)
		if err != nil {
			t.Fatal(err)
		}
		b, err := Parse(tc.b)
		if err != nil {
			t.Fatal(err)
		}
		if !a.Intersect(b).Contains(tc.version) || !b.Intersect(a).Contains(tc.version) {
			t.Errorf("intersection of %s and %s does not contain %s", tc.a, tc.b, tc.version)
		}
	}
}

// Long lists of single versions are intersected by lookup when the scheme
// orders every version consistently, and pair by pair otherwise. A dev
// branch or an ALPM version without a release makes the order inconsistent.
func TestIntersectLongVersionLists(t *testing.T) {
	list := func(format string) string {
		return joinN(100, "|", func(i int) string { return fmt.Sprintf(format, i) })
	}
	for _, tc := range []struct {
		name, left, right string
		want              map[string]bool
	}{
		{
			"lookup",
			"vers:composer/" + list("3.%d") + "|2|10",
			"vers:composer/" + list("4.%d") + "|3.7.0|3.8|>=3.95",
			map[string]bool{"3.7": true, "3.7.0": true, "3.8": true, "3.96": true, "3.9": false, "4.1": false, "2": false},
		},
		{
			"composer dev branch",
			"vers:composer/" + list("3.%d") + "|2|10|15.x-dev",
			"vers:composer/15.x-dev|" + list("4.%d") + "|3.7.0|3.8",
			map[string]bool{"15.x-dev": true, "3.7": true, "3.8": true, "3.9": false, "4.1": false, "10": false},
		},
		{
			"alpm version without a release",
			"vers:alpm/1-3|" + list("1%03d"),
			"vers:alpm/1|1-1|1-2|" + list("2%03d"),
			map[string]bool{"1-3": true, "1000": false, "2000": false},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			left, err := Parse(tc.left)
			if err != nil {
				t.Fatal(err)
			}
			right, err := Parse(tc.right)
			if err != nil {
				t.Fatal(err)
			}
			for _, r := range []*Range{left.Intersect(right), right.Intersect(left)} {
				for version, want := range tc.want {
					if got := r.Contains(version); got != want {
						t.Errorf("Contains(%q) = %v, want %v", version, got, want)
					}
				}
			}
		})
	}
}

// Conan orders 10, 1a and 2 in a cycle, and a serialized range pairs
// neighbouring bounds when it is parsed again.
func TestLongInconsistentRangeRoundTrips(t *testing.T) {
	r, err := Parse("vers:conan/10|>=1a|" + joinN(62, "|", func(i int) string { return fmt.Sprintf("%d", 100+i) }) + "|<2")
	if err != nil {
		t.Fatal(err)
	}
	again, err := Parse(ToVersString(r, "conan"))
	if err != nil {
		t.Fatal(err)
	}
	if !r.Contains("0") || !again.Contains("0") {
		t.Errorf("Contains(\"0\") = %v, after a round trip %v, want true for both", r.Contains("0"), again.Contains("0"))
	}
}

func TestRangeExclude(t *testing.T) {
	r := Unbounded().Exclude("1.5.0")

	if !r.Contains("1.0.0") {
		t.Error("should contain 1.0.0")
	}
	if r.Contains("1.5.0") {
		t.Error("should not contain excluded 1.5.0")
	}
	if !r.Contains("2.0.0") {
		t.Error("should contain 2.0.0")
	}
}

func TestIntersectVersStringRoundTrips(t *testing.T) {
	versions := []string{"0.5", "1", "1.5", "2", "2.5", "3", "3.5", "4", "5"}
	tests := []struct {
		a, b string
		want string
	}{
		{"vers:maven/1|2", "vers:maven/2|3", "vers:maven/2"},
		{"vers:maven/1", "vers:maven/1", "vers:maven/1"},
		{"vers:maven/>=1|<3", "vers:maven/>=2|<4", "vers:maven/>=2|<3"},
		{"vers:maven/>=1|<=4", "vers:maven/2|3|5", "vers:maven/2|3"},
		{"vers:maven/>=1", "vers:maven/<3", "vers:maven/>=1|<3"},
		{"vers:maven/>=1", "vers:maven/>=2", "vers:maven/>=2"},
		{"vers:maven/<3", "vers:maven/<2", "vers:maven/<2"},
		{"vers:maven/>=3", "vers:maven/<1", "vers:maven/"},
		{"vers:maven/2", "vers:maven/<3", "vers:maven/2"},
		{"vers:maven/>=1", "vers:maven/2", "vers:maven/2"},
	}
	for _, tt := range tests {
		t.Run(tt.a+" and "+tt.b, func(t *testing.T) {
			a, err := Parse(tt.a)
			if err != nil {
				t.Fatal(err)
			}
			b, err := Parse(tt.b)
			if err != nil {
				t.Fatal(err)
			}
			out := a.Intersect(b)
			got := ToVersString(out, "maven")
			if got != tt.want {
				t.Errorf("ToVersString = %q, want %q", got, tt.want)
			}
			if out.IsEmpty() {
				// "vers:maven/" parses as every version, so there is no reparse to compare.
				for _, v := range versions {
					if out.Contains(v) {
						t.Errorf("empty intersection contains %s", v)
					}
				}
				return
			}
			again, err := Parse(got)
			if err != nil {
				t.Fatalf("Parse(%q): %v", got, err)
			}
			for _, v := range versions {
				if again.Contains(v) != out.Contains(v) {
					t.Errorf("%q contains %s = %v, intersection = %v", got, v, again.Contains(v), out.Contains(v))
				}
			}
		})
	}
}

func TestRangeExcludePreservesRawConstraints(t *testing.T) {
	original, err := ParseNative(">=1.0, <2.0", "gem")
	if err != nil {
		t.Fatal(err)
	}
	if len(original.RawConstraints) == 0 {
		t.Fatal("test precondition: native range should carry raw constraints")
	}

	excluded := original.Exclude("1.5")
	if excluded.Contains("1.5") {
		t.Error("excluded version should not be contained")
	}
	if len(excluded.RawConstraints) != len(original.RawConstraints) {
		t.Errorf("Exclude dropped RawConstraints: got %d, want %d", len(excluded.RawConstraints), len(original.RawConstraints))
	}

	serialized := ToVersString(excluded, "gem")
	roundTripped, err := Parse(serialized)
	if err != nil {
		t.Fatalf("Parse(%q): %v", serialized, err)
	}
	if roundTripped.Contains("1.5") || !roundTripped.Contains("1.4") || roundTripped.Contains("2.0") {
		t.Errorf("serialized exclusion did not round-trip: %q", serialized)
	}
}

func TestRangeExcludeIgnoresIrrelevantVersion(t *testing.T) {
	original, err := Parse("vers:npm/>=1.0.0|<2.0.0")
	if err != nil {
		t.Fatal(err)
	}

	unchanged := original.Exclude("3.0.0")
	if len(unchanged.Exclusions) != 0 {
		t.Errorf("Exclude added an irrelevant version: %v", unchanged.Exclusions)
	}
	if got, want := ToVersString(unchanged, "npm"), ToVersString(original, "npm"); got != want {
		t.Errorf("Exclude changed serialization for a version outside the range: %q vs %q", got, want)
	}

	stillExcluded := original.Exclude("1.5.0").Exclude("1.5.0")
	if len(stillExcluded.Exclusions) != 1 {
		t.Errorf("Exclude added a duplicate exclusion: %v", stillExcluded.Exclusions)
	}
}

func TestRangeUnionExclusionRetention(t *testing.T) {
	base, _ := Parse("vers:npm/>=1.0.0")
	excluded := base.Exclude("1.5.0")
	later, _ := Parse("vers:npm/>=2.0.0")

	if excluded.Union(later).Contains("1.5.0") {
		t.Error("Union should keep an exclusion the other operand does not contain")
	}
	if later.Union(excluded).Contains("1.5.0") {
		t.Error("Union should keep an exclusion the other operand does not contain (reversed)")
	}

	serialized := ToVersString(excluded.Union(later), "npm")
	roundTripped, err := Parse(serialized)
	if err != nil {
		t.Fatalf("Parse(%q): %v", serialized, err)
	}
	if roundTripped.Contains("1.5.0") {
		t.Errorf("serialized union lost the exclusion: %q", serialized)
	}

	covering, _ := Parse("vers:npm/>=1.4.0")
	if !excluded.Union(covering).Contains("1.5.0") {
		t.Error("Union should drop an exclusion the other operand contains")
	}
	if !covering.Union(excluded).Contains("1.5.0") {
		t.Error("Union should drop an exclusion the other operand contains (reversed)")
	}
}

func TestRangeUnionInheritsScheme(t *testing.T) {
	generic := NewRange([]Interval{GreaterThanInterval("1.0.dev1", true)})
	typed, _ := Parse("vers:pypi/<2.0")

	if got := generic.Union(typed).Scheme; got != "pypi" {
		t.Errorf("Union scheme = %q, want pypi", got)
	}
	if got := typed.Union(generic).Scheme; got != "pypi" {
		t.Errorf("Union scheme (reversed) = %q, want pypi", got)
	}
	if got := generic.Intersect(typed).Scheme; got != "pypi" {
		t.Errorf("Intersect scheme = %q, want pypi", got)
	}
	if got := typed.Intersect(generic).Scheme; got != "pypi" {
		t.Errorf("Intersect scheme (reversed) = %q, want pypi", got)
	}

	typedEmpty := &Range{Scheme: "pypi"}
	if got := typedEmpty.Union(generic).Scheme; got != "pypi" {
		t.Errorf("Union with typed empty operand scheme = %q, want pypi", got)
	}
	if got := generic.Union(typedEmpty).Scheme; got != "pypi" {
		t.Errorf("Union with typed empty operand (reversed) scheme = %q, want pypi", got)
	}
}

func TestRangeAlgebraDedupsEquivalentExclusions(t *testing.T) {
	left, _ := Parse("vers:semver/>=1.0.0")
	right, _ := Parse("vers:semver/>=1.0.0")
	left = left.Exclude("1.5")
	right = right.Exclude("1.5.0")

	if got := left.Union(right).Exclusions; len(got) != 1 {
		t.Errorf("Union exclusions = %v, want one entry", got)
	}
	if got := left.Intersect(right).Exclusions; len(got) != 1 {
		t.Errorf("Intersect exclusions = %v, want one entry", got)
	}
}

func TestRangeString(t *testing.T) {
	tests := []struct {
		name string
		r    *Range
		want string
	}{
		{"empty", &Range{}, "empty"},
		{"unbounded", Unbounded(), "*"},
		{
			"single interval",
			NewRange([]Interval{NewInterval("1.0.0", "2.0.0", true, false)}),
			"[1.0.0,2.0.0)",
		},
		{
			"multiple intervals",
			NewRange([]Interval{
				NewInterval("1.0.0", "2.0.0", true, true),
				NewInterval("3.0.0", "4.0.0", true, true),
			}),
			"[1.0.0,2.0.0] | [3.0.0,4.0.0]",
		},
		{
			"with exclusion",
			&Range{
				Intervals:  []Interval{NewInterval("1.0.0", "3.0.0", true, true)},
				Exclusions: []string{"2.0.0"},
			},
			"[1.0.0,3.0.0] excluding 2.0.0",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.r.String()
			if got != tt.want {
				t.Errorf("String() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestExact(t *testing.T) {
	r := Exact("1.2.3")

	if !r.Contains("1.2.3") {
		t.Error("Exact should contain its version")
	}
	if r.Contains("1.2.4") {
		t.Error("Exact should not contain other versions")
	}
}

func TestUnbounded(t *testing.T) {
	r := Unbounded()

	if !r.Contains("0.0.0") {
		t.Error("Unbounded should contain any version")
	}
	if !r.Contains("999.999.999") {
		t.Error("Unbounded should contain any version")
	}
	if !r.IsUnbounded() {
		t.Error("IsUnbounded() should return true")
	}
}

func TestRangeContainsVPrefixedBound(t *testing.T) {
	schemes := []string{
		"alpm", "apk", "cargo", "composer", "conan", "deb", "gem", "generic",
		"gentoo", "go", "hex", "intdot", "lexicographic", "maven", "npm",
		"nuget", "openssl", "pub", "pypi", "rpm", "semver",
	}
	versions := []string{"v1.2.3", "V1.2.3", "v1.11.1-8.oe1", "v1.1.1w"}

	for _, scheme := range schemes {
		for _, version := range versions {
			if scheme == schemePyPI && (version == "v1.11.1-8.oe1" || version == "v1.1.1w") {
				// Not PEP 440: pypi ranges contain no such version at all.
				continue
			}
			t.Run(scheme+"/"+version, func(t *testing.T) {
				for _, tt := range []struct {
					constraint string
					want       bool
				}{
					{"<" + version, false},
					{"<=" + version, true},
					{">" + version, false},
					{">=" + version, true},
					{version, true},
					{"!=" + version, false},
				} {
					r, err := Parse("vers:" + scheme + "/" + tt.constraint)
					if err != nil {
						t.Fatalf("Parse(vers:%s/%s) error = %v", scheme, tt.constraint, err)
					}
					if got := r.Contains(version); got != tt.want {
						t.Errorf("vers:%s/%s (%v).Contains(%q) = %v, want %v", scheme, tt.constraint, r, version, got, tt.want)
					}
				}
			})
		}
	}
}

func TestRPMRangeWithLetterLeadingVersion(t *testing.T) {
	tests := []struct {
		vers    string
		version string
		want    bool
	}{
		{"vers:rpm/<v1.11.1-8.oe1", "v1.11.1-8.oe1", false},
		{"vers:rpm/<v1.11.1-8.oe1", "v2.0.0-1.oe1", false},
		{"vers:rpm/<v1.11.1-8.oe1", "v1.11.1-7.oe1", true},
		{"vers:rpm/v1.11.1-8.oe1", "v1.11.1-8.oe1", true},
		{"vers:rpm/<v.1.4.2~0-1.1", "v.1.4.2~0-1.1", false},
		{"vers:rpm/v.1.4.2~0-1.1", "v.1.4.2~0-1.1", true},
	}

	for _, tt := range tests {
		t.Run(tt.vers+"/"+tt.version, func(t *testing.T) {
			r, err := Parse(tt.vers)
			if err != nil {
				t.Fatalf("Parse(%q) error = %v", tt.vers, err)
			}
			if got := r.Contains(tt.version); got != tt.want {
				t.Errorf("Parse(%q).Contains(%q) = %v, want %v", tt.vers, tt.version, got, tt.want)
			}
		})
	}
}

func TestComposerNumericBranchVPrefix(t *testing.T) {
	for _, branch := range []string{"1.x-dev", "1.2.x-dev"} {
		for _, bound := range []string{branch, "v" + branch} {
			ranges := map[string]func() (*Range, error){
				"Parse":       func() (*Range, error) { return Parse("vers:composer/" + bound) },
				"ParseNative": func() (*Range, error) { return ParseNative(bound, "composer") },
			}
			for name, parse := range ranges {
				r, err := parse()
				if err != nil {
					t.Fatalf("%s(%q) error = %v", name, bound, err)
				}
				for _, version := range []string{branch, "v" + branch} {
					if !r.Contains(version) {
						t.Errorf("%s(%q) (%v).Contains(%q) = false, want true", name, bound, r, version)
					}
				}
			}
		}
	}
}
