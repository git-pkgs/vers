package vers

import "testing"

// intDotCorpus adds the IntDot cases to the shared parity corpus: leading
// zeros, components past the 64-bit range, empty components from leading,
// repeated and trailing dots, long and uneven component counts, and the
// characters that end the numeric prefix (letters, separators, spaces and
// non-ASCII digits).
func intDotCorpus() []string {
	return append(parityCorpus(),
		"01.002", "1.02", "1.2.0", "1.2.00", "0001", "000", "0.0.0.0",
		"99999999999999999999", "99999999999999999999.1", "100000000000000000000",
		"18446744073709551615", "18446744073709551616",
		"1...", "...1", "1.2.", "1.2..", "..1..",
		"1.2.3.4.5.6.7.8.9", "1.2.3.4.5.6.7.9", "1.2.3.4.5.6.7.8.9.0",
		"1.2a3", "1.2-3.4", "v1.2", " 1.2", "1.2 ", "1,2", "1.2\x00.3",
		"١.٢", "1.٢",
	)
}

func TestCompareIntDotMatchesReference(t *testing.T) {
	assertParity(t, "compareIntDot", intDotCorpus(), compareIntDot, refCompareIntDot)
}

func TestCompareIntDotMatchesReferenceOnFixtures(t *testing.T) {
	assertParity(t, "compareIntDot", fixtureVersions(t), compareIntDot, refCompareIntDot)
}

func FuzzCompareIntDotMatchesReference(f *testing.F) {
	for _, v := range []string{"", ".", "1.", ".1", "1..2", "01.002", "1.2.3", "1.2.3.4.5.6.7.8.9", "1.2a", "99999999999999999999"} {
		f.Add(v, "1.2.3")
	}
	f.Fuzz(func(t *testing.T, a, b string) {
		if got, want := compareIntDot(a, b), refCompareIntDot(a, b); got != want {
			t.Fatalf("compareIntDot(%q, %q) = %d, reference implementation returns %d", a, b, got, want)
		}
	})
}
