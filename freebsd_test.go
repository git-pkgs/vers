package vers

import (
	"errors"
	"testing"
)

func TestFreeBSDPortOrder(t *testing.T) {
	for _, tc := range []struct {
		a, b string
		want int
	}{
		{"1.0_12,1", "1.0_2,2", -1},
		{"1.0_9,1", "1.0_10,1", -1},
		{"1.0.1", "1.0_2", 1},
		{"1.0_1", "1.0", 1},
		{"10alpha", "10.a", 0},
		{"10alpha", "10", -1},
		{"10", "10a", -1},
		{"1.0r2", "1.0rc2", 1},
		{"1.d2", "1.Development2", 0},
		{"2.*", "2pl1", -1},
		{"10a1b2", "10a1.b2", 0},
		{"10", "10.0.0", 0},
		{"1..2", "1.2", 0},
		{"1+1", "1.0+1", 0},
		{"1+2", "1.1+1", -1},
	} {
		if got := CompareWithScheme(tc.a, tc.b, "freebsd"); got != tc.want {
			t.Errorf("%q vs %q = %d, want %d", tc.a, tc.b, got, tc.want)
		}
		if got := CompareWithScheme(tc.b, tc.a, "freebsd"); got != -tc.want {
			t.Errorf("reverse %q vs %q = %d, want %d", tc.b, tc.a, got, -tc.want)
		}
	}
}

func TestFreeBSDNativeRanges(t *testing.T) {
	for _, tc := range []struct {
		constraint, version string
		want                bool
	}{
		{"< 2,1 || >= 1,1", "3,1", true},
		{">= 1, < 5 || >= 2, < 3", "9", false},
		{"!= 1 || != 2", "3", true},
		{">= 1.6, <= 1.6.15 || >= 1.5, <= 1.6.9", "0", false},
		{"< 152.0.0,2", "152.0.0,1", true},
		{">= 1.0,1, < 1.0_2,1", "1.0_1,1", true},
		{">= 1.0,1,< 1.0_2,1", "1.0_2,1", false},
		{">= 1.0,1, < 1.0_2,1", "2.0", false},
		{">= 2,1, < 1,1", "3,1", false},
		{"< 1,1 || >= 2,1", "3,1", true},
		{"< 1,1 || >= 2,1", "1.5,1", false},
		{"< 2.*,1", "2alpha1,1", false},
		{"<= 1.0_2,1, != 1.0_1,1", "1.0_1,1", false},
		{"= 1.0,1", "1,1", true},
		{"< 1.0", "1.0rc1", true},
		{"< 1.0", "1.0,bad", false},
	} {
		r, err := ParseNative(tc.constraint, "freebsd")
		if err != nil {
			t.Fatal(err)
		}
		if r.Contains(tc.version) != tc.want {
			t.Errorf("%s in %s: want %v", tc.version, tc.constraint, tc.want)
		}
		if r.IsEmpty() {
			continue
		}
		uri := ToVersString(r, "freebsd")
		if got, err := Satisfies(tc.version, uri, ""); err != nil || got != tc.want {
			t.Errorf("%s in %s = %v, %v", tc.version, uri, got, err)
		}
	}
}

func TestFreeBSDScheme(t *testing.T) {
	const version = "1.0rc2_1,2"
	if got, err := NormalizeWithScheme(version, "freebsd"); err != nil || got != version {
		t.Fatalf("normalize = %q, %v", got, err)
	}
	if !IsPrereleaseWithScheme(version, "freebsd") || !IsStableWithScheme("1.0_1,2", "freebsd") {
		t.Error("incorrect FreeBSD release classification")
	}
	for version, want := range map[string]bool{
		"1.0.b1": true, "1.0beta1": true, "1.0.a3": true, "1.0.r2": true, "1.0snap1": true, "1.0.d2": true,
		"1.0b1": false, "1.0pl1": false, "1.0.pl1": false, "g20240101": false, "1.0+b1": true, "2.*": false,
		"10.7.p2": false, "10.7.p2_1,1": false, "1.0.g20240101": false, "2.4.1.s": false, "b1": false,
		"rc1": true, "beta1": true, "alpha1": true, "snap1": true, "1.0.pre1": true, "1.0pre1": true,
	} {
		if got := IsPrereleaseWithScheme(version, "freebsd"); got != want {
			t.Errorf("prerelease %q = %v, want %v", version, got, want)
		}
		if got := IsStableWithScheme(version, "freebsd"); got == want {
			t.Errorf("stable %q = %v, want %v", version, got, !want)
		}
	}
	for _, s := range []string{"1,bad", "1_", "1,", "1_2,bad", "1,2, <", "< 2 ||"} {
		if _, err := ParseNative(s, "freebsd"); err == nil {
			t.Errorf("accepted %q", s)
		}
	}
	p := Parser{MaxConstraints: 2}
	if _, err := p.ParseNative(">=1,1, <2,1", "freebsd"); err != nil {
		t.Fatal(err)
	}
	if _, err := p.ParseNative(">=1,1, <2,1 || =3,1", "freebsd"); !errors.Is(err, ErrTooManyConstraints) {
		t.Errorf("constraint limit: %v", err)
	}
}
