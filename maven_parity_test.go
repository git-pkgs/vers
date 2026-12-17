package vers

import (
	"slices"
	"testing"
)

func FuzzMavenComponentsMatchReference(f *testing.F) {
	for _, s := range append(parityCorpus(),
		"1.0.0-rc1", "1.0.0-RC1", "1a1b2", "-1..0", "1..-a.-1", "1-.b-.2", "1-m.0", "1-a-final-1",
		"0.00-ga", "1.0.Final", "1.0-RELEASE-0", "1-cr-1", "1.0.0-alpha.0.1", "1.2.3.4.5.6.7.8.9-rc1",
		"1.9999999999999999999999-rc1", "1-É2", "1-١.٢", "1-\xff2",
	) {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		var buf mavenBuffer
		if got, want := buf.parse(s), refParseMavenVersion(s); !slices.Equal(got, want) {
			t.Fatalf("Maven components for %q = %+v, want %+v", s, got, want)
		}
	})
}
