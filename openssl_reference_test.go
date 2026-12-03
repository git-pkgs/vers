package vers

// This file is a mechanically renamed copy of parseOpenSSLVersion from before it
// stopped splitting the version with strings.SplitN. It exists so the
// differential tests in openssl_parity_test.go can assert that the
// allocation-free rewrite parses every input exactly the way the previous code
// did. Do not edit it to fix a behavior difference; fix the real
// implementation instead.

import "strings"

func refParseOpenSSLVersion(s string) (opensslVersion, bool) {
	var v opensslVersion
	parts := strings.SplitN(s, ".", 3) //nolint:mnd
	if len(parts) != 3 || !isDigits(parts[0]) || !isDigits(parts[1]) {
		return v, false
	}
	i := 0
	for i < len(parts[2]) && isASCIIDigit(parts[2][i]) {
		i++
	}
	if i == 0 {
		return v, false
	}
	v.core = [3]string{parts[0], parts[1], parts[2][:i]}
	v.patch = parts[2][i:]
	return v, true
}
