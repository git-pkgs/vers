package vers

import "testing"

var orderingVersions = []string{
	"0", "1", "1.0", "1.0.0", "1.0.0.0", "01", "1.00", "2", "10", "2.1", "2.10", "2.2", "1.2.3", "1.2.3.4",
	"1.0.0-alpha", "1.0.0-alpha.1", "1.0.0-alpha.beta", "1.0.0-beta.2", "1.0.0-beta.11", "1.0.0-rc.1",
	"2.0.0-rc.1", "1.0.0+build", "1.0.0-1", "1.0.0-a", "1.0.0-A", "1.0.0-0.3.7",
	"15.x-dev", "1.x-dev", "dev-main", "dev-MAIN", "dev-feature", "v1.2", "V2.0.0", "v.2.8.1.0",
	"1.0a1", "1.0b2", "1.0rc1", "1.0.post1", "1.0.dev0", "1.0a1.dev1", "1!1.0", "1.0+local", "1.0+local.2",
	"python_v.0.5.12.1", "1.0-alpha1", "1.0-beta", "1.0-RC1", "1.0-patch1", "1.0-p1", "1.0.0-stable",
	"1:1.0-1", "1.0~rc1", "1.0-1", "1.0-1ubuntu1", "1.0-r1", "1.0_p1", "2:0.9", "1.0+dfsg-2",
	"1.0-SNAPSHOT", "1.0.0.Final", "1.0.0-M1", "1.0.0.RC8", "1.0.0-gradle-rework-beta1", "1.ga", "1-sp",
	"abc", "1.1.1a", "1a", "3.0.0", "1..2", ".1", "1.", "", " 1.0 ", "1.0.0.pre", "1.a", "1.0.a.1",
	"1-rc", "1.rc", "1.0.rc", "1-rc5", "1-rc-5", "1-rc.0", "1-rc.5", "1.rc1", "1.0.1", "1-1", "1.0-1",
	"1.0-beta-2", "2.0-M3", "1.0.0.RELEASE", "1.0-cr1", "1.0-a1", "1.0-b", "1.0-m2", "1.0alpha", "1.0.0-jre",
	"1.1-SNAPSHOT", "1.1.0-snapshot", "1-alpha", "1.alpha", "1.0.alpha1", "1.0.0.0-rc", "0-rc1", "0.0-beta",
}

func sign(n int) int {
	switch {
	case n < 0:
		return -1
	case n > 0:
		return 1
	}
	return 0
}

// The sort in ToVersString and the lookup in Intersect depend on this.
func TestConsistentOrderIsTransitive(t *testing.T) {
	schemes := []string{
		schemeDeb, schemeDebian, schemeGem, schemeRubyGems, schemeNuGet, schemeSemVer, schemeHex,
		schemeElixir, schemeNginx, schemeNPM, schemePyPI, schemeComposer, schemeMaven,
	}
	for _, scheme := range schemes {
		t.Run(scheme, func(t *testing.T) {
			consistent := consistentOrderFor(scheme)
			if consistent == nil {
				t.Fatal("no consistency test")
			}
			var versions []string
			for _, v := range orderingVersions {
				if consistent(v) {
					versions = append(versions, v)
				}
			}
			if len(versions) < 10 { //nolint:mnd
				t.Fatalf("only %d versions accepted", len(versions))
			}
			cmp := compareFuncFor(scheme)
			n := len(versions)
			order := make([][]int, n)
			for i := range order {
				order[i] = make([]int, n)
				for j := range order[i] {
					order[i][j] = sign(cmp(versions[i], versions[j]))
				}
			}
			for i := range n {
				for j := range n {
					if order[i][j] != -order[j][i] {
						t.Fatalf("cmp(%q, %q) = %d but cmp(%q, %q) = %d", versions[i], versions[j], order[i][j], versions[j], versions[i], order[j][i])
					}
					if order[i][j] > 0 {
						continue
					}
					for k := range n {
						if order[j][k] > 0 {
							continue
						}
						if want := min(order[i][j], order[j][k]); order[i][k] != want {
							t.Fatalf("cmp(%q, %q) = %d and cmp(%q, %q) = %d but cmp(%q, %q) = %d", versions[i], versions[j], order[i][j], versions[j], versions[k], order[j][k], versions[i], versions[k], order[i][k])
						}
					}
				}
			}
		})
	}
}
