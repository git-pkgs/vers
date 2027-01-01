package vers

import (
	"cmp"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// Older VuXML bounds also include reversed suffixes (1.1.1t,1_2) and double commas (8,0,0).
var freeBSDVersion = regexp.MustCompile(`^[a-zA-Z0-9*][a-zA-Z0-9.+:*]*(?:-[a-zA-Z0-9.+:*]+)*(?:_[0-9]+(?:,[0-9]+)?|,[0-9]+(?:_[0-9]+|,[0-9]+)?)?$`)

type freeBSDPort struct {
	version         string
	epoch, revision uint64
}

func splitFreeBSD(s string) freeBSDPort {
	// pkg accepts a full name-version and takes the text after the last dash.
	s = s[strings.LastIndexByte(s, '-')+1:]
	var port freeBSDPort
	if i := strings.LastIndexByte(s, '_'); i >= 0 {
		suffix := s[i+1:]
		port.revision = freeBSDNumber(suffix)
		if j := strings.LastIndexByte(suffix, ','); j >= 0 {
			port.epoch = freeBSDNumber(suffix[j+1:])
		}
		s = s[:i]
	} else if i := strings.LastIndexByte(s, ','); i >= 0 {
		port.epoch = freeBSDNumber(s[i+1:])
		s = s[:i]
	}
	port.version = s
	return port
}

func freeBSDNumber(s string) uint64 {
	n, _ := strconv.ParseUint(leadingDigits(s), 10, 64)
	return n
}

type freeBSDComponent struct {
	number int64
	letter byte
	patch  int64
}

func freeBSDDigits(s string) (int64, string) {
	digits := leadingDigits(s)
	n, _ := strconv.ParseInt(digits, 10, 64)
	return n, s[len(digits):]
}

func freeBSDStage(word string) bool {
	switch word {
	case "pl", "snap", "alpha", "beta", "pre", "rc":
		return true
	}
	return false
}

func nextFreeBSDComponent(s string) (freeBSDComponent, string) {
	var part freeBSDComponent
	switch {
	case s == "" || s[0] == '+':
		return part, s
	case s[0] == '*':
		// A star sorts below even a component with no leading number.
		const star = -2
		part.number = star
		block, _, _ := strings.Cut(s, "+")
		return part, s[len(block):]
	case isASCIIDigit(s[0]):
		part.number, s = freeBSDDigits(s)
	default:
		part.number = -1
	}
	if len(s) > 0 && isASCIIAlpha(s[0]) {
		end := 1
		for end < len(s) && isASCIIAlpha(s[end]) {
			end++
		}
		word := strings.ToLower(s[:end])
		// 10alpha is 10.alpha, whereas 10a is one component.
		if part.number >= 0 && freeBSDStage(word) {
			return part, s
		}
		if word != "pl" {
			part.letter = word[0]
		}
		s = s[end:]
		part.patch = -1
		if len(s) > 0 && isASCIIDigit(s[0]) {
			part.patch, s = freeBSDDigits(s)
		}
	}
	for len(s) > 0 && !isASCIIAlnum(s[0]) && s[0] != '+' && s[0] != '*' {
		s = s[1:]
	}
	return part, s
}

func compareFreeBSD(a, b string) int {
	left, right := splitFreeBSD(a), splitFreeBSD(b)
	if c := cmp.Compare(left.epoch, right.epoch); c != 0 {
		return c
	}
	a, b = left.version, right.version
	for a != "" || b != "" {
		// Each side of a plus is padded independently with zero components.
		if (a == "" || a[0] == '+') && (b == "" || b[0] == '+') {
			a, b = strings.TrimPrefix(a, "+"), strings.TrimPrefix(b, "+")
			continue
		}
		x, restA := nextFreeBSDComponent(a)
		y, restB := nextFreeBSDComponent(b)
		if c := cmp.Or(cmp.Compare(x.number, y.number), cmp.Compare(x.letter, y.letter), cmp.Compare(x.patch, y.patch)); c != 0 {
			return c
		}
		a, b = restA, restB
	}
	return cmp.Compare(left.revision, right.revision)
}

func freeBSDPrerelease(s string) bool {
	s = splitFreeBSD(s).version
	for first := true; s != ""; first = false {
		if s[0] == '+' {
			s = s[1:]
			continue
		}
		end := 0
		for end < len(s) && isASCIIAlpha(s[end]) {
			end++
		}
		word := strings.ToLower(s[:end])
		if word != "pl" && freeBSDStage(word) {
			return true
		}
		// Ports shorten 1.0-beta1 to 1.0.b1, but also 10.7p2 to 10.7.p2 and 1.0-g20240101 to 1.0.g20240101.
		if !first && len(word) == 1 && strings.IndexByte("abrd", word[0]) >= 0 {
			return true
		}
		_, s = nextFreeBSDComponent(s)
	}
	return false
}

// A comma before an operator separates bounds. A comma before digits starts an epoch.
func cutFreeBSDBound(s string) (bound, rest string) {
	for i, c := range s {
		if c == ',' && constraintOperator(strings.TrimSpace(s[i+1:])) != "" {
			return s[:i], s[i+1:]
		}
	}
	return s, ""
}

func (p *Parser) parseFreeBSDRange(s string) (*Range, error) {
	s = strings.TrimSpace(s)
	if s == "*" {
		return Unbounded(), nil
	}
	count := 0
	result := &Range{Scheme: schemeFreeBSD}
	for clause := range strings.SplitSeq(s, "||") {
		if strings.TrimSpace(clause) == "" {
			return nil, fmt.Errorf("empty FreeBSD range clause")
		}
		r := Unbounded()
		r.Scheme = schemeFreeBSD
		for clause != "" {
			bound, rest := cutFreeBSDBound(clause)
			count += strings.Count(bound, "|") + 1
			if err := p.checkConstraints(count); err != nil {
				return nil, err
			}
			if strings.TrimSpace(bound) == "" {
				return nil, fmt.Errorf("empty FreeBSD bound")
			}
			other, err := parseConstraints(bound, schemeFreeBSD)
			if err != nil {
				return nil, err
			}
			r = r.Intersect(other)
			clause = rest
		}
		result = result.Union(r)
		// Sorting the original bounds can pair limits from different clauses.
		result.RawConstraints = nil
	}
	return result, nil
}
