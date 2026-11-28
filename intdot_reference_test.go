package vers

// This file is a mechanically renamed copy of intDotPrefix and compareIntDot
// from before compareIntDot stopped splitting both versions into slices. It
// exists so the differential tests in intdot_parity_test.go can assert that the
// allocation-free rewrite orders every input exactly the way the previous code
// did. Do not edit it to fix a behavior difference; fix the real
// implementation instead.

import "strings"

func refIntDotPrefix(s string) string {
	for i := 0; i < len(s); i++ {
		if s[i] != '.' && !isASCIIDigit(s[i]) {
			return s[:i]
		}
	}
	return s
}

func refCompareIntDot(a, b string) int {
	a, b = refIntDotPrefix(a), refIntDotPrefix(b)
	pa, pb := strings.Split(a, "."), strings.Split(b, ".")
	for i := 0; i < len(pa) || i < len(pb); i++ {
		var va, vb string
		if i < len(pa) {
			va = pa[i]
		}
		if i < len(pb) {
			vb = pb[i]
		}
		if c := cmpNumStr(va, vb); c != 0 {
			return c
		}
	}
	return 0
}
