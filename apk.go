package vers

import "strings"

// APK version comparison follows the tokenizer in apk-tools src/version.c
// at commit 900a3f5280bfad7ea22eda7de46d0d4c0c9ce8f2.

const (
	apkTokenInitialDigit = iota
	apkTokenDigit
	apkTokenLetter
	apkTokenSuffix
	apkTokenSuffixNumber
	apkTokenCommitHash
	apkTokenRevisionNumber
	apkTokenEnd
	apkTokenInvalid
)

const apkSuffixNone = 5

var apkSuffixRank = map[string]int{
	"alpha": 1,
	"beta":  2,
	"pre":   3,
	"rc":    4,
	"cvs":   6,
	"svn":   7,
	"git":   8,
	"hg":    9,
	"p":     10,
}

type apkToken struct {
	kind   int
	number uint64
	text   string
}

func compareAPK(a, b string) int {
	left, right := newAPKScanner(a), newAPKScanner(b)
	lt, rt := left.next(), right.next()
	for lt.kind == rt.kind && lt.kind < apkTokenEnd {
		if c := compareAPKToken(lt, rt); c != 0 {
			return c
		}
		lt, rt = left.next(), right.next()
	}

	if lt.kind == rt.kind {
		return 0
	}
	if lt.kind == apkTokenSuffix && lt.number < apkSuffixNone {
		return -1
	}
	if rt.kind == apkTokenSuffix && rt.number < apkSuffixNone {
		return 1
	}
	if lt.kind > rt.kind {
		return -1
	}
	return 1
}

func validAPKVersion(s string) bool {
	sc := newAPKScanner(s)
	for t := sc.next(); t.kind != apkTokenEnd; t = sc.next() {
		if t.kind == apkTokenInvalid {
			return false
		}
	}
	return true
}

// apkVersionIsPrerelease needs no invalid check of its own: the scanner ends
// at the first invalid token, so only a suffix before it can decide.
func apkVersionIsPrerelease(s string) bool {
	sc := newAPKScanner(s)
	for t := sc.next(); t.kind != apkTokenEnd; t = sc.next() {
		if t.kind == apkTokenSuffix && t.number < apkSuffixNone {
			return true
		}
	}
	return false
}

// apkScanner yields one token at a time, so compareAPK walks both versions in
// lockstep instead of building a token slice for each side. After an invalid
// token, and once the input is used up, it returns apkTokenEnd.
type apkScanner struct {
	s        string
	i        int
	previous int
	started  bool
	done     bool
}

func newAPKScanner(s string) apkScanner {
	return apkScanner{s: strings.TrimSpace(s)}
}

func (sc *apkScanner) next() apkToken {
	if sc.done {
		return apkToken{kind: apkTokenEnd}
	}
	s, i := sc.s, sc.i
	if !sc.started {
		sc.started = true
		first, next := scanAPKDigits(s, 0)
		if first == "" {
			return sc.invalid()
		}
		sc.previous, sc.i = apkTokenInitialDigit, next
		return apkToken{kind: apkTokenInitialDigit, number: apkUint64(first), text: first}
	}
	if i >= len(s) {
		sc.done = true
		return apkToken{kind: apkTokenEnd}
	}

	c := s[i]
	switch {
	case c >= 'a' && c <= 'z':
		if sc.previous > apkTokenDigit {
			return sc.invalid()
		}
		sc.previous, sc.i = apkTokenLetter, i+1
		return apkToken{kind: apkTokenLetter, number: uint64(c)}
	case c == '.':
		if sc.previous > apkTokenDigit {
			return sc.invalid()
		}
		digits, next := scanAPKDigits(s, i+1)
		if digits == "" {
			return sc.invalid()
		}
		sc.previous, sc.i = apkTokenDigit, next
		return apkToken{kind: apkTokenDigit, number: apkUint64(digits), text: digits}
	case c >= '0' && c <= '9':
		var kind int
		switch sc.previous {
		case apkTokenInitialDigit, apkTokenDigit:
			kind = apkTokenDigit
		case apkTokenSuffix:
			kind = apkTokenSuffixNumber
		default:
			return sc.invalid()
		}
		digits, next := scanAPKDigits(s, i)
		sc.previous, sc.i = kind, next
		return apkToken{kind: kind, number: apkUint64(digits), text: digits}
	case c == '_':
		if sc.previous > apkTokenSuffixNumber {
			return sc.invalid()
		}
		suffix, next := scanAPKLower(s, i+1)
		rank, ok := apkSuffixRank[suffix]
		if !ok {
			return sc.invalid()
		}
		sc.previous, sc.i = apkTokenSuffix, next
		return apkToken{kind: apkTokenSuffix, number: uint64(rank)}
	case c == '~':
		if sc.previous >= apkTokenCommitHash {
			return sc.invalid()
		}
		hash, next := scanAPKHex(s, i+1)
		if hash == "" {
			return sc.invalid()
		}
		sc.previous, sc.i = apkTokenCommitHash, next
		return apkToken{kind: apkTokenCommitHash, text: hash}
	case c == '-':
		if sc.previous >= apkTokenRevisionNumber || i+1 >= len(s) || s[i+1] != 'r' {
			return sc.invalid()
		}
		digits, next := scanAPKDigits(s, i+2)
		if digits == "" {
			return sc.invalid()
		}
		sc.previous, sc.i = apkTokenRevisionNumber, next
		return apkToken{kind: apkTokenRevisionNumber, number: apkUint64(digits), text: digits}
	default:
		return sc.invalid()
	}
}

func (sc *apkScanner) invalid() apkToken {
	sc.done = true
	return apkToken{kind: apkTokenInvalid}
}

func compareAPKToken(a, b apkToken) int {
	switch a.kind {
	case apkTokenDigit:
		if strings.HasPrefix(a.text, "0") || strings.HasPrefix(b.text, "0") {
			return cmpString(a.text, b.text)
		}
		return cmpUint64(a.number, b.number)
	case apkTokenInitialDigit, apkTokenSuffixNumber, apkTokenRevisionNumber, apkTokenLetter, apkTokenSuffix:
		return cmpUint64(a.number, b.number)
	default:
		return cmpString(a.text, b.text)
	}
}

func apkUint64(s string) uint64 {
	var n uint64
	for i := 0; i < len(s); i++ {
		n = n*10 + uint64(s[i]-'0')
	}
	return n
}

func scanAPKDigits(s string, i int) (string, int) {
	start := i
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		i++
	}
	return s[start:i], i
}

func scanAPKLower(s string, i int) (string, int) {
	start := i
	for i < len(s) && s[i] >= 'a' && s[i] <= 'z' {
		i++
	}
	return s[start:i], i
}

func scanAPKHex(s string, i int) (string, int) {
	start := i
	for i < len(s) {
		c := s[i]
		if (c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F') {
			i++
		} else {
			break
		}
	}
	return s[start:i], i
}

func cmpUint64(a, b uint64) int {
	if a < b {
		return -1
	}
	if a > b {
		return 1
	}
	return 0
}
