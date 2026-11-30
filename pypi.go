package vers

import (
	"regexp"
	"strings"
	"unicode/utf8"
)

// PEP 440 version parsing and comparison.
// https://peps.python.org/pep-0440/
//
// Version form: [N!]N(.N)*[{a|b|rc}N][.postN][.devN][+local]
// Ordering: .devN < aN < bN < rcN < (release) < .postN

// pep440Regex is derived from the canonical regex in PEP 440 Appendix B,
// simplified to the parts we need for ordering.
var pep440Regex = regexp.MustCompile(`(?i)^\s*v?` +
	`(?:(\d+)!)?` + // 1: epoch
	`(\d+(?:\.\d+)*)` + // 2: release
	`(?:[-_.]?(alpha|beta|preview|pre|rc|a|b|c)[-_.]?(\d*))?` + // 3,4: pre
	`(?:(?:[-_.]?(post|rev|r)[-_.]?(\d*))|(?:-(\d+)))?` + // 5,6,7: post (or -N implicit post)
	`(?:[-_.]?(dev)[-_.]?(\d*))?` + // 8,9: dev
	`(?:\+([a-z0-9]+(?:[-_.][a-z0-9]+)*))?` + // 10: local
	`\s*$`)

//nolint:goconst,mnd
var pep440PreTags = map[string]int{
	"a": 0, qualifierAlpha: 0,
	"b": 1, qualifierBeta: 1,
	"c": 2, "rc": 2, qualifierPre: 2, "preview": 2,
}

// Numeric components in PEP 440 are unbounded non-negative integers, so
// they are stored as digit strings and compared with cmpNumStr rather than
// converted to int.
type pep440Version struct {
	epoch   string
	release string
	hasPre  bool
	preTag  int
	preNum  string
	hasPost bool
	post    string
	hasDev  bool
	dev     string
	local   string
}

// Keep components as slices of the input. In particular, comparing versions
// doesn't need to materialize lists of release or local components.
func parsePEP440(s string) (pep440Version, bool) {
	// The regexp uses Unicode case folding: for example it accepts a Kelvin
	// sign in a local label. Preserve that behavior on the uncommon non-ASCII
	// path, instead of approximating regexp's folding rules in the scanner.
	if !isASCIIString(s) {
		return parsePEP440Regexp(s)
	}
	s = strings.Trim(s, " \t\r\n\f") // RE2's \s, not Unicode whitespace
	if len(s) > 0 && (s[0] == 'v' || s[0] == 'V') {
		s = s[1:]
	}

	var v pep440Version
	first, rest := cutPEP440Digits(s)
	if first == "" {
		return pep440Version{}, false
	}
	if strings.HasPrefix(rest, "!") {
		v.epoch = first
		s = rest[1:]
		first, rest = cutPEP440Digits(s)
		if first == "" {
			return pep440Version{}, false
		}
	}
	for len(rest) >= 2 && rest[0] == '.' && isASCIIDigit(rest[1]) {
		_, rest = cutPEP440Digits(rest[1:])
	}
	v.release = s[:len(s)-len(rest)]
	if rest == "" {
		return v, true
	}

	pre, n, remaining := cutPEP440Qualifier(rest, "preview", "alpha", "beta", "pre", "rc", "a", "b", "c")
	if pre != "" {
		v.hasPre, v.preTag, v.preNum, rest = true, pep440PreTags[pre], n, remaining
	}
	if len(rest) >= 2 && rest[0] == '-' && isASCIIDigit(rest[1]) {
		v.hasPost = true
		v.post, rest = cutPEP440Digits(rest[1:])
	} else if tag, n, remaining := cutPEP440Qualifier(rest, "post", "rev", "r"); tag != "" {
		v.hasPost, v.post, rest = true, n, remaining
	}
	if tag, n, remaining := cutPEP440Qualifier(rest, "dev"); tag != "" {
		v.hasDev, v.dev, rest = true, n, remaining
	}
	if rest == "" {
		return v, true
	}
	if rest[0] != '+' || len(rest) == 1 {
		return pep440Version{}, false
	}
	v.local = rest[1:]
	needAlnum := true
	for i := range len(v.local) {
		c := v.local[i]
		if isASCIIAlnum(c) {
			needAlnum = false
		} else if !needAlnum && isPEP440Separator(c) {
			needAlnum = true
		} else {
			return pep440Version{}, false
		}
	}
	if needAlnum {
		return pep440Version{}, false
	}
	return v, true
}

func parsePEP440Regexp(s string) (pep440Version, bool) {
	m := pep440Regex.FindStringSubmatch(s)
	if m == nil {
		return pep440Version{}, false
	}
	v := pep440Version{
		epoch: m[1], release: m[2],
		hasPre: m[3] != "", preTag: pep440PreTags[strings.ToLower(m[3])], preNum: m[4],
		hasPost: m[5] != "" || m[7] != "", post: m[6],
		hasDev: m[8] != "", dev: m[9],
		local: m[10],
	}
	if m[7] != "" {
		v.post = m[7]
	}
	return v, true
}

func isASCIIString(s string) bool {
	for i := range len(s) {
		if s[i] >= utf8.RuneSelf {
			return false
		}
	}
	return true
}

func cutPEP440Digits(s string) (digits, rest string) {
	i := 0
	for i < len(s) && isASCIIDigit(s[i]) {
		i++
	}
	return s[:i], s[i:]
}

func isPEP440Separator(c byte) bool { return c == '.' || c == '-' || c == '_' }

func cutPEP440Qualifier(s string, tags ...string) (tag, digits, rest string) {
	input := s
	if s != "" && isPEP440Separator(s[0]) {
		s = s[1:]
	}
	for _, tag := range tags {
		if len(s) < len(tag) || !strings.EqualFold(s[:len(tag)], tag) {
			continue
		}
		s = s[len(tag):]
		if s != "" && isPEP440Separator(s[0]) {
			s = s[1:]
		}
		digits, rest = cutPEP440Digits(s)
		return tag, digits, rest
	}
	return "", "", input
}

// pep440CompatibleUpper returns the exclusive upper bound for a ~= clause.
// ~= X.Y   -> < (X+1)
// ~= X.Y.Z -> < X.(Y+1)
// The bound is derived from release segments only and preserves the epoch.
func pep440CompatibleUpper(version string) (string, bool) {
	v, ok := parsePEP440(version)
	last := strings.LastIndexByte(v.release, '.')
	if !ok || last < 0 {
		return "", false
	}
	upper := bumpPEP440Release(v.release[:last])
	if cmpNumStr(v.epoch, "0") != 0 {
		upper = trimLeadingZeros(v.epoch) + "!" + upper
	}
	return upper, true
}

func bumpPEP440Release(release string) string {
	start := strings.LastIndexByte(release, '.') + 1
	return release[:start] + incNumStr(release[start:])
}

// incNumStr returns the decimal string s+1 for a non-negative integer string.
func incNumStr(s string) string {
	s = trimLeadingZeros(s)
	b := []byte(s)
	for i := len(b) - 1; i >= 0; i-- {
		if b[i] < '9' {
			b[i]++
			return string(b)
		}
		b[i] = '0'
	}
	return "1" + string(b)
}

func isDigits(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

// comparePyPI compares two PEP 440 version strings.
// Falls back to generic comparison if either side is not valid PEP 440.
func comparePyPI(a, b string) int {
	va, okA := parsePEP440(a)
	vb, okB := parsePEP440(b)
	if !okA || !okB {
		return CompareVersions(a, b)
	}

	if c := cmpNumStr(va.epoch, vb.epoch); c != 0 {
		return c
	}
	if c := compareDotNumbers(va.release, vb.release); c != 0 {
		return c
	}
	if c := cmpPEP440Pre(va, vb); c != 0 {
		return c
	}
	if c := cmpPEP440Post(va, vb); c != 0 {
		return c
	}
	if c := cmpPEP440Dev(va, vb); c != 0 {
		return c
	}
	return cmpPEP440Local(va.local, vb.local)
}

// cmpPEP440Pre orders the pre-release slot. A dev-only version (no pre, no
// post) sorts before all pre-releases; a version with no pre otherwise sorts
// after all pre-releases.
func cmpPEP440Pre(a, b pep440Version) int {
	ra, rb := pep440PreRank(a), pep440PreRank(b)
	if ra != rb {
		return cmpInt(ra, rb)
	}
	if !a.hasPre {
		return 0
	}
	if c := cmpInt(a.preTag, b.preTag); c != 0 {
		return c
	}
	return cmpNumStr(a.preNum, b.preNum)
}

func pep440PreRank(v pep440Version) int {
	if !v.hasPre && !v.hasPost && v.hasDev {
		return -1
	}
	if !v.hasPre {
		return 1
	}
	return 0
}

// cmpPEP440Post orders the post-release slot. Absence sorts before presence.
func cmpPEP440Post(a, b pep440Version) int {
	if a.hasPost != b.hasPost {
		if a.hasPost {
			return 1
		}
		return -1
	}
	if !a.hasPost {
		return 0
	}
	return cmpNumStr(a.post, b.post)
}

// cmpPEP440Dev orders the dev-release slot. Absence sorts after presence.
func cmpPEP440Dev(a, b pep440Version) int {
	if a.hasDev != b.hasDev {
		if a.hasDev {
			return -1
		}
		return 1
	}
	if !a.hasDev {
		return 0
	}
	return cmpNumStr(a.dev, b.dev)
}

// cmpNumStr compares two non-negative integer strings without converting
// to a fixed-width type. Empty is treated as zero. Leading zeros are ignored.
func cmpNumStr(a, b string) int {
	a = trimLeadingZeros(a)
	b = trimLeadingZeros(b)
	if len(a) != len(b) {
		return cmpInt(len(a), len(b))
	}
	return cmpString(a, b)
}

func trimLeadingZeros(s string) string {
	if s == "" {
		return "0"
	}
	i := 0
	for i < len(s)-1 && s[i] == '0' {
		i++
	}
	return s[i:]
}

func cutPEP440Local(s string) (part, rest string) {
	if i := strings.IndexAny(s, ".-_"); i >= 0 {
		return s[:i], s[i+1:]
	}
	return s, ""
}

func cmpPEP440Local(a, b string) int {
	for a != "" && b != "" {
		pa, ra := cutPEP440Local(a)
		pb, rb := cutPEP440Local(b)
		na, nb := isDigits(pa), isDigits(pb)
		if na != nb {
			return cmpInt(boolInt(na), boolInt(nb)) // numeric labels sort last
		}
		var c int
		if na {
			c = cmpNumStr(pa, pb)
		} else {
			c = cmpPEP440LocalText(pa, pb)
		}
		if c != 0 {
			return c
		}
		a, b = ra, rb
	}
	return cmpInt(boolInt(a != ""), boolInt(b != ""))
}

func cmpPEP440LocalText(a, b string) int {
	for i := range min(len(a), len(b)) {
		x, y := a[i], b[i]
		if x >= utf8.RuneSelf || y >= utf8.RuneSelf {
			return cmpString(strings.ToLower(a), strings.ToLower(b))
		}
		if x >= 'A' && x <= 'Z' {
			x += 'a' - 'A'
		}
		if y >= 'A' && y <= 'Z' {
			y += 'a' - 'A'
		}
		if x != y {
			return cmpInt(int(x), int(y))
		}
	}
	return cmpInt(len(a), len(b))
}
