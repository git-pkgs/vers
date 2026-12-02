package vers

import "testing"

func openSSLCorpus() []string {
	return append(parityCorpus(),
		"1.1.1", "1.1.1w", "1.1.1k", "1.0.2u", "0.9.8zh", "1.1.0l", "1.1.1-alpha1", "1.1.1-beta2",
		"1.1.1-pre9", "3.0.0", "3.0.13", "3.2.1", "3.0.0-alpha17", "3.0.0-beta1", "10.20.30x",
		"1.1.", "1..1", ".1.1", "..", "1.1.x", "a.1.1", "1.a.1", "1.1.1.1", "1.1.1a.2",
		"1.1.1 ", " 1.1.1", "1.1.1-", "01.1.1", "1.01.1", "1.1.01a", "1.1", "1", "1.1.١",
	)
}

func assertOpenSSLParity(t *testing.T, versions []string) {
	t.Helper()
	for _, s := range versions {
		got, okGot := parseOpenSSLVersion(s)
		want, okWant := refParseOpenSSLVersion(s)
		if got != want || okGot != okWant {
			t.Fatalf("parseOpenSSLVersion(%q) = %+v, %v; reference implementation returns %+v, %v", s, got, okGot, want, okWant)
		}
	}
}

func TestParseOpenSSLVersionMatchesReference(t *testing.T) {
	assertOpenSSLParity(t, openSSLCorpus())
}

func TestParseOpenSSLVersionMatchesReferenceOnFixtures(t *testing.T) {
	assertOpenSSLParity(t, fixtureVersions(t))
}

func FuzzParseOpenSSLVersionMatchesReference(f *testing.F) {
	for _, s := range []string{"", ".", "..", "1.1", "1.1.1", "1.1.1w", "0.9.8zh", "1.1.1-alpha1", "3.0.13", "1.1.1.1", "a.1.1"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		got, okGot := parseOpenSSLVersion(s)
		want, okWant := refParseOpenSSLVersion(s)
		if got != want || okGot != okWant {
			t.Fatalf("parseOpenSSLVersion(%q) = %+v, %v; reference implementation returns %+v, %v", s, got, okGot, want, okWant)
		}
	})
}
