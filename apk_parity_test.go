package vers

import (
	"bufio"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// apkParityCorpus adds the APK token forms to the shared corpus: every suffix
// with and without a number, commit hashes, revisions, letters after digits,
// leading zeros, whitespace and each way a version becomes invalid part-way.
func apkParityCorpus() []string {
	return append(parityCorpus(),
		" 1.2.3 ", "\t1.0\n", "1.2.3_cvs", "1.2.3_svn1", "1.2.3_git", "1.2.3_hg2", "1.2.3_p",
		"1.2.3_alpha2_beta3", "1.2.3_rc_p", "1.2.3_unknown", "1.2.3_RC1", "1.2.3_",
		"1.2.3~abc", "1.2.3~ABCdef0", "1.2.3~", "1.2.3~xyz", "1.2.3~abc~def", "1.2.3~abc-r1",
		"1.2.3-r1~abc", "1.2.3-r1-r2", "1.2.3-r01", "1.2.3a.4", "1.2.3ab", "1.2a_rc1",
		"1.02", "1.002", "1.2", "1.020", "01.2", "1.2.03", "1.2.3_rc01", "1.2.3_p0",
		"1.2.3a1", "1.2.3_rc1a", "1.2.3_rc1.2", "1.2.3-r1a", "1.2.3-r1.2", "1.2.3-r1_p1",
		"18446744073709551615", "18446744073709551616", "1.99999999999999999999",
	)
}

// apkDataVersions reads every version that apk-tools' own test data mentions,
// both sides of each comparison and each validity line.
func apkDataVersions(t *testing.T) []string {
	t.Helper()
	f, err := os.Open(filepath.Join("testdata", "local", "data", "apk_version.data"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()

	seen := make(map[string]bool)
	var versions []string
	add := func(v string) {
		if !seen[v] {
			seen[v] = true
			versions = append(versions, v)
		}
	}
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()
		if i := strings.Index(line, "#"); i >= 0 {
			line = line[:i]
		}
		fields := strings.Fields(line)
		switch len(fields) {
		case 1:
			add(strings.TrimPrefix(fields[0], "!"))
		case 3:
			add(fields[0])
			add(fields[2])
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
	if len(versions) < 100 {
		t.Fatalf("apk_version.data yielded only %d versions", len(versions))
	}
	return versions
}

func refValidAPKVersion(s string) bool {
	tokens := refParseAPKVersion(s)
	for _, t := range tokens {
		if t.kind == apkTokenInvalid {
			return false
		}
	}
	return len(tokens) > 0
}

func refAPKVersionIsPrerelease(s string) bool {
	for _, t := range refParseAPKVersion(s) {
		if t.kind == apkTokenInvalid {
			return false
		}
		if t.kind == apkTokenSuffix && t.number < apkSuffixNone {
			return true
		}
	}
	return false
}

func TestCompareAPKMatchesReference(t *testing.T) {
	assertParity(t, "compareAPK", apkParityCorpus(), compareAPK, refCompareAPK)
}

func TestCompareAPKMatchesReferenceOnData(t *testing.T) {
	versions := append(apkDataVersions(t), fixtureVersions(t)...)
	assertParity(t, "compareAPK", versions, compareAPK, refCompareAPK)
}

func TestAPKClassifiersMatchReference(t *testing.T) {
	versions := append(apkParityCorpus(), apkDataVersions(t)...)
	for _, v := range versions {
		if got, want := validAPKVersion(v), refValidAPKVersion(v); got != want {
			t.Errorf("validAPKVersion(%q) = %v, reference returns %v", v, got, want)
		}
		if got, want := apkVersionIsPrerelease(v), refAPKVersionIsPrerelease(v); got != want {
			t.Errorf("apkVersionIsPrerelease(%q) = %v, reference returns %v", v, got, want)
		}
	}
}

func FuzzCompareAPKMatchesReference(f *testing.F) {
	for _, v := range apkParityCorpus() {
		f.Add(v, "1.2.3_rc1-r1")
	}
	f.Fuzz(func(t *testing.T, a, b string) {
		if got, want := compareAPK(a, b), refCompareAPK(a, b); got != want {
			t.Fatalf("compareAPK(%q, %q) = %d, reference returns %d", a, b, got, want)
		}
		if got, want := validAPKVersion(a), refValidAPKVersion(a); got != want {
			t.Fatalf("validAPKVersion(%q) = %v, reference returns %v", a, got, want)
		}
	})
}

func TestAPKScannerEndsAfterInvalidToken(t *testing.T) {
	sc := newAPKScanner("1.2_bogus_rc1")
	var kinds []int
	for range 6 {
		kinds = append(kinds, sc.next().kind)
	}
	want := []int{apkTokenInitialDigit, apkTokenDigit, apkTokenInvalid, apkTokenEnd, apkTokenEnd, apkTokenEnd}
	if !slices.Equal(kinds, want) {
		t.Fatalf("token kinds = %v, want %v", kinds, want)
	}
}
