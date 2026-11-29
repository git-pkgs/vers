package vers

// This file is a mechanically renamed copy of the pre-optimization compareAPK,
// which built a token slice for each side. It exists so the differential tests
// in apk_parity_test.go can assert that the lockstep scanner orders every input
// exactly the way the previous code did. Do not edit it to fix a behavior
// difference; fix the real implementation instead.

import "strings"

func refCompareAPK(a, b string) int {
	left := refParseAPKVersion(a)
	right := refParseAPKVersion(b)

	i := 0
	for refAPKTokenType(left, i) == refAPKTokenType(right, i) && refAPKTokenType(left, i) < apkTokenEnd {
		if c := compareAPKToken(left[i], right[i]); c != 0 {
			return c
		}
		i++
	}

	lt, rt := refAPKTokenType(left, i), refAPKTokenType(right, i)
	if lt == rt {
		return 0
	}
	if lt == apkTokenSuffix && left[i].number < apkSuffixNone {
		return -1
	}
	if rt == apkTokenSuffix && right[i].number < apkSuffixNone {
		return 1
	}
	if lt > rt {
		return -1
	}
	return 1
}

func refParseAPKVersion(s string) []apkToken {
	s = strings.TrimSpace(s)
	tokens := make([]apkToken, 0, 6) //nolint:mnd

	first, i := scanAPKDigits(s, 0)
	if first == "" {
		return append(tokens, apkToken{kind: apkTokenInvalid})
	}
	tokens = append(tokens, apkToken{kind: apkTokenInitialDigit, number: apkUint64(first), text: first})
	previous := apkTokenInitialDigit

	for i < len(s) {
		c := s[i]
		switch {
		case c >= 'a' && c <= 'z':
			if previous > apkTokenDigit {
				return append(tokens, apkToken{kind: apkTokenInvalid})
			}
			tokens = append(tokens, apkToken{kind: apkTokenLetter, number: uint64(c)})
			previous = apkTokenLetter
			i++
		case c == '.':
			if previous > apkTokenDigit {
				return append(tokens, apkToken{kind: apkTokenInvalid})
			}
			digits, next := scanAPKDigits(s, i+1)
			if digits == "" {
				return append(tokens, apkToken{kind: apkTokenInvalid})
			}
			tokens = append(tokens, apkToken{kind: apkTokenDigit, number: apkUint64(digits), text: digits})
			previous = apkTokenDigit
			i = next
		case c >= '0' && c <= '9':
			var kind int
			switch previous {
			case apkTokenInitialDigit, apkTokenDigit:
				kind = apkTokenDigit
			case apkTokenSuffix:
				kind = apkTokenSuffixNumber
			default:
				return append(tokens, apkToken{kind: apkTokenInvalid})
			}
			digits, next := scanAPKDigits(s, i)
			tokens = append(tokens, apkToken{kind: kind, number: apkUint64(digits), text: digits})
			previous = kind
			i = next
		case c == '_':
			if previous > apkTokenSuffixNumber {
				return append(tokens, apkToken{kind: apkTokenInvalid})
			}
			suffix, next := scanAPKLower(s, i+1)
			rank, ok := apkSuffixRank[suffix]
			if !ok {
				return append(tokens, apkToken{kind: apkTokenInvalid})
			}
			tokens = append(tokens, apkToken{kind: apkTokenSuffix, number: uint64(rank)})
			previous = apkTokenSuffix
			i = next
		case c == '~':
			if previous >= apkTokenCommitHash {
				return append(tokens, apkToken{kind: apkTokenInvalid})
			}
			hash, next := scanAPKHex(s, i+1)
			if hash == "" {
				return append(tokens, apkToken{kind: apkTokenInvalid})
			}
			tokens = append(tokens, apkToken{kind: apkTokenCommitHash, text: hash})
			previous = apkTokenCommitHash
			i = next
		case c == '-':
			if previous >= apkTokenRevisionNumber || i+1 >= len(s) || s[i+1] != 'r' {
				return append(tokens, apkToken{kind: apkTokenInvalid})
			}
			digits, next := scanAPKDigits(s, i+2)
			if digits == "" {
				return append(tokens, apkToken{kind: apkTokenInvalid})
			}
			tokens = append(tokens, apkToken{kind: apkTokenRevisionNumber, number: apkUint64(digits), text: digits})
			previous = apkTokenRevisionNumber
			i = next
		default:
			return append(tokens, apkToken{kind: apkTokenInvalid})
		}
	}

	return tokens
}

func refAPKTokenType(tokens []apkToken, i int) int {
	if i < len(tokens) {
		return tokens[i].kind
	}
	return apkTokenEnd
}
