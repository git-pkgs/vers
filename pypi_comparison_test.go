package vers

import (
	"strings"
	"testing"
)

var pypiComparisonPairs = []struct{ name, a, b string }{
	{"release", "1.2.3", "1.2.4"},
	{"prerelease", "2!1.2.3rc2", "2!1.2.3rc10"},
	{"local", "1.0b1.post2.dev3+TEST_001.5", "1.0b1.post2.dev3+test-1.6"},
}

func TestPyPIComparisonAllocs(t *testing.T) {
	for _, tc := range pypiComparisonPairs {
		t.Run(tc.name, func(t *testing.T) {
			if n := testing.AllocsPerRun(100, func() {
				CompareWithScheme(tc.a, tc.b, "pypi")
			}); n != 0 {
				t.Errorf("comparison allocated %v times, want 0", n)
			}
		})
	}
}

func BenchmarkPyPIComparison(b *testing.B) {
	for _, tc := range pypiComparisonPairs {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				CompareWithScheme(tc.a, tc.b, "pypi")
			}
		})
	}
}

// Use the original regexp and split-based component ordering as an independent
// reference for the scanner, including the existing fallback for invalid input.
func refComparePyPI(a, b string) int {
	x, okA := parsePEP440Regexp(a)
	y, okB := parsePEP440Regexp(b)
	if !okA || !okB {
		return CompareVersions(a, b)
	}
	if c := cmpNumStr(x.epoch, y.epoch); c != 0 {
		return c
	}
	xr, yr := strings.Split(x.release, "."), strings.Split(y.release, ".")
	for i := range max(len(xr), len(yr)) {
		var aa, bb string
		if i < len(xr) {
			aa = xr[i]
		}
		if i < len(yr) {
			bb = yr[i]
		}
		if c := cmpNumStr(aa, bb); c != 0 {
			return c
		}
	}
	if c := cmpPEP440Pre(x, y); c != 0 {
		return c
	}
	if c := cmpPEP440Post(x, y); c != 0 {
		return c
	}
	if c := cmpPEP440Dev(x, y); c != 0 {
		return c
	}
	sep := func(r rune) bool { return r == '.' || r == '_' || r == '-' }
	xl, yl := strings.FieldsFunc(strings.ToLower(x.local), sep), strings.FieldsFunc(strings.ToLower(y.local), sep)
	for i := range min(len(xl), len(yl)) {
		aa, bb := xl[i], yl[i]
		an, bn := isDigits(aa), isDigits(bb)
		switch {
		case an != bn:
			return cmpInt(boolInt(an), boolInt(bn))
		case an:
			if c := cmpNumStr(aa, bb); c != 0 {
				return c
			}
		default:
			if c := cmpString(aa, bb); c != 0 {
				return c
			}
		}
	}
	return cmpInt(len(xl), len(yl))
}

func TestPyPIComparisonParity(t *testing.T) {
	versions := append(parityCorpus(), "V01!001.2", "1.2.0.0.0.0.0.0", "1a..post1", "1a--01", "1alphapostdev",
		"1_PREVIEW_03-r.4-dev_5", "1.post.", "1.ALPHA-00", "1-400000000000000000000000",
		"1+alpha.002", "1+ALPHA-2", "1+ALPHA_02.BETA", "1+K", "1+k", "1+ſ", "1+S", "1poſt03",
		"1+a-", "1+a..b", "1+.x", "1+?", "1!1!2", "\f1.0\n", "\v1.0", "\u00851", "１.２")
	assertParity(t, "comparePyPI", versions, comparePyPI, refComparePyPI)
}

// Empty qualifier numbers can consume a separator even when the next
// qualifier has its own separator. Check those boundaries without relying
// on arbitrary bytes from the fuzzer forming a valid version.
func TestPyPISuffixesMatchRegexp(t *testing.T) {
	for _, pre := range []string{"", "A", "alpha-", "_B.", "rc-02", "PREVIEW03", ".pre-"} {
		for _, post := range []string{"", "-01", ".POST", "rev-", "r4", ".poster"} {
			for _, dev := range []string{"", "DEV", "-dev.", "_dev_99", ".devx"} {
				for _, local := range []string{"", "+abc_002-1", "+X.", "+K", "+ſ"} {
					s := "V001!1.000.2" + pre + post + dev + local
					got, ok := parsePEP440(s)
					want, refOK := parsePEP440Regexp(s)
					if ok != refOK || got != want {
						t.Fatalf("parse(%q) = %#v, %v; regexp: %#v, %v", s, got, ok, want, refOK)
					}
				}
			}
		}
	}
}

func FuzzPyPIComparisonParity(f *testing.F) {
	for _, a := range []string{"", "1.2.3", "2!1.02b.5.post4.dev2+ABC_03", "1dev", "1+K", "1.0a--1", "١.٢", "1...1"} {
		f.Add(a, "1.0")
	}
	f.Fuzz(func(t *testing.T, a, b string) {
		got, ok := parsePEP440(a)
		want, refOK := parsePEP440Regexp(a)
		if ok != refOK || got != want {
			t.Fatalf("parse(%q) = %#v, %v; regexp: %#v, %v", a, got, ok, want, refOK)
		}
		if got, want := comparePyPI(a, b), refComparePyPI(a, b); got != want {
			t.Fatalf("compare(%q, %q) = %d; reference: %d", a, b, got, want)
		}
	})
}
