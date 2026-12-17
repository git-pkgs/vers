package vers

import "strings"

// The parser from before the scanner rewrite, for differential tests.
func refParseMavenVersion(s string) []mavenComponent {
	// Maven versions are split by . and - AND on transitions between digits and letters
	s = strings.ToLower(s)

	// Split on delimiters and digit/letter transitions, tracking separators
	parts, afterDashFlags := refSplitMavenVersionWithSeparators(s)
	var result []mavenComponent
	if len(parts) > 0 {
		result = make([]mavenComponent, 0, len(parts))
	}

	for i, part := range parts {
		if part == "" {
			continue
		}
		// Check if next part is a digit (for single-letter qualifier normalization)
		nextIsDigit := false
		if i+1 < len(parts) {
			nextIsDigit = isDigits(parts[i+1])
		}
		// Normalize qualifier aliases
		normalized := normalizeMavenQualifierWithNext(part, nextIsDigit)
		if normalized == "" {
			// Skip empty qualifiers (ga, final, release are equivalent to nothing)
			continue
		}
		afterDash := false
		if i < len(afterDashFlags) {
			afterDash = afterDashFlags[i]
		}
		if isDigits(normalized) {
			result = append(result, mavenComponent{isNumeric: true, value: normalized, afterDash: afterDash})
		} else {
			result = append(result, mavenComponent{value: normalized, afterDash: afterDash})
		}
	}

	// Maven normalization: remove trailing null-equivalent components
	// A null component is: 0 for numeric, "" for string (already handled above)
	// Also remove trailing zeros BEFORE the first qualifier (if any)
	result = normalizeMavenComponents(result)

	return result
}

// refSplitMavenVersionWithSeparators splits a Maven version string and tracks which parts came after a dash.
// Returns the parts and a parallel slice of booleans indicating if each part is "after dash" (sublist).
// Both '-' separator AND digit-letter transitions create sublist context.
func refSplitMavenVersionWithSeparators(s string) ([]string, []bool) {
	var parts []string
	var afterDash []bool
	var current strings.Builder
	var lastWasDigit bool
	firstChar := true
	currentAfterDash := false // first component is never after dash

	for _, c := range s {
		if c == '.' || c == '-' {
			if current.Len() > 0 {
				parts = append(parts, current.String())
				afterDash = append(afterDash, currentAfterDash)
				current.Reset()
			}
			// '-' creates afterDash context (sublist in Maven's model)
			// '.' does NOT create afterDash context
			currentAfterDash = (c == '-')
			firstChar = true
			continue
		}

		isDigit := c >= '0' && c <= '9'

		// Split on digit/letter transitions (but not at the start)
		// In Maven, digit-letter transitions also create sublist context
		if !firstChar && isDigit != lastWasDigit && current.Len() > 0 {
			parts = append(parts, current.String())
			afterDash = append(afterDash, currentAfterDash)
			current.Reset()
			// Digit-letter transition creates sublist for the new component
			currentAfterDash = true
		}

		current.WriteRune(c)
		lastWasDigit = isDigit
		firstChar = false
	}

	if current.Len() > 0 {
		parts = append(parts, current.String())
		afterDash = append(afterDash, currentAfterDash)
	}

	return parts, afterDash
}
