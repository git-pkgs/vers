// Package vers provides version range parsing and comparison according to the VERS specification.
//
// VERS (Version Range Specification) is a universal format for expressing version ranges
// across different package ecosystems. This package supports parsing vers URIs, native
// package manager syntax, and provides version comparison functionality.
//
// Quick Start:
//
//	// Parse a vers URI
//	r, _ := vers.Parse("vers:npm/>=1.2.3|<2.0.0")
//	r.Contains("1.5.0") // true
//
//	// Parse native package manager syntax
//	r, _ = vers.ParseNative("^1.2.3", "npm")
//
//	// Check if version satisfies constraint
//	vers.Satisfies("1.5.0", ">=1.0.0,<2.0.0", "npm") // true
//
//	// Compare versions
//	vers.Compare("1.2.3", "1.2.4") // -1
//
// See https://github.com/package-url/purl-spec/blob/main/VERSION-RANGE-SPEC.rst
package vers

import "strings"

// Version is the library version.
const Version = "0.8.1"

// Parse parses a vers URI string into a Range.
//
// The vers URI format is: vers:<scheme>/<constraints>
// For example: vers:npm/>=1.2.3|<2.0.0
//
// Use vers:<scheme>/* for an unbounded range that matches all versions.
func Parse(versURI string) (*Range, error) {
	return defaultParser.Parse(versURI)
}

// ParseNative parses a native package manager version range into a Range.
//
// Supported schemes:
//   - bazel: >=1.0|<2.0
//   - npm: ^1.2.3, ~1.2.3, 1.2.3 - 2.0.0, >=1.0.0 <2.0.0, ||
//   - composer: ^1.2.3, ~1.2, 1.2.*, >=1.0 <2.0, ||
//   - gem/rubygems: ~> 1.2, >= 1.0, < 2.0
//   - pypi: >=1.0,<2.0, ~=1.4.2, !=1.5.0
//   - pub: ^1.2.3, >=1.2.3 <2.0.0, any
//   - maven: [1.0,2.0), (1.0,2.0], [1.0,)
//   - nuget: [1.0,2.0), (1.0,2.0]
//   - cargo: ^1.2.3, ~1.2.3, >=1.0.0, <2.0.0
//   - go: >=1.0.0, <2.0.0
//   - hex/elixir: ~> 1.2, >= 1.0 and < 2.0
//   - deb/debian: >= 1.0, << 2.0
//   - rpm: >= 1.0, <= 2.0
//   - freebsd: >= 1.0,1, < 1.0_2,1
//   - conan: ^1.2, ~1.2, >1 <2, ||
//   - openssl: exact versions, optionally comma-separated
//   - nginx: 0.8.40+, 0.7.52-0.8.39
func ParseNative(constraint string, scheme string) (*Range, error) {
	return defaultParser.ParseNative(constraint, scheme)
}

// Satisfies checks if a version satisfies a constraint.
//
// If scheme is empty, constraint is parsed as a vers URI.
// Otherwise, constraint is parsed as native package manager syntax.
func Satisfies(version, constraint, scheme string) (bool, error) {
	return satisfies(version, constraint, scheme, false)
}

// SatisfiesIncludingPrereleases parses the constraint as Satisfies does and
// checks the version with [Range.ContainsIncludingPrereleases]. The version
// must be valid for the scheme.
func SatisfiesIncludingPrereleases(version, constraint, scheme string) (bool, error) {
	return satisfies(version, constraint, scheme, true)
}

func satisfies(version, constraint, scheme string, includePrereleases bool) (bool, error) {
	var r *Range
	var err error

	if scheme == "" {
		r, err = Parse(constraint)
	} else {
		r, err = ParseNative(constraint, scheme)
	}
	if err != nil {
		return false, err
	}

	return r.contains(version, nil, includePrereleases), nil
}

// Compare compares two version strings.
// Returns -1 if a < b, 0 if a == b, 1 if a > b.
func Compare(a, b string) int {
	return CompareVersions(a, b)
}

// HighestSatisfying returns the highest version in versions that
// satisfies constraint under the given scheme. Versions that fail to
// parse are skipped. Returns ("", nil) when no version in the list
// satisfies the constraint — a non-nil error is reserved for a
// constraint that itself fails to parse.
//
// Common shape for package-manager resolvers: fetch the list of
// available versions from the registry, then pick the highest one
// that still satisfies the user's manifest constraint.
//
// If scheme is empty, constraint is parsed as a vers URI.
func HighestSatisfying(versions []string, constraint, scheme string) (string, error) {
	var r *Range
	var err error
	if scheme == "" {
		r, err = Parse(constraint)
	} else {
		r, err = ParseNative(constraint, scheme)
	}
	if err != nil {
		return "", err
	}
	effectiveScheme := scheme
	if effectiveScheme == "" {
		effectiveScheme = r.Scheme
	}

	var best string
	for _, v := range versions {
		if !r.Contains(v) {
			continue
		}
		if best == "" || CompareWithScheme(v, best, effectiveScheme) > 0 {
			best = v
		}
	}
	return best, nil
}

// ValidWithScheme checks whether a version is valid for the given scheme.
func ValidWithScheme(version, scheme string) bool {
	return validVersionForScheme(version, scheme)
}

// Valid checks if a version string is valid.
func Valid(version string) bool {
	_, err := ParseVersion(version)
	return err == nil
}

// IsStableWithScheme checks whether a valid version has no prerelease part.
func IsStableWithScheme(version, scheme string) bool {
	valid, prerelease := classifyVersionWithScheme(version, scheme)
	return valid && !prerelease
}

// IsPrereleaseWithScheme checks whether a valid version has a prerelease part.
func IsPrereleaseWithScheme(version, scheme string) bool {
	valid, prerelease := classifyVersionWithScheme(version, scheme)
	return valid && prerelease
}

func classifyVersionWithScheme(version, scheme string) (bool, bool) {
	if !validVersionForScheme(version, scheme) {
		return false, false
	}
	version = strings.TrimSpace(version)

	switch canonicalScheme(scheme) {
	case schemeBazel:
		parsed, ok := parseBazelVersion(version)
		return ok, len(parsed.prerelease) != 0
	case schemePyPI:
		parsed, ok := parsePEP440(version)
		return ok, parsed.hasPre || parsed.hasDev
	case schemeComposer:
		if isComposerBranchVersion(version) || composerNumericBranchRegex.MatchString(version) {
			return true, true
		}
		parsed, ok := parseComposerVersion(version)
		return ok, parsed.stability < composerStabilityStable
	case schemeNuGet:
		return true, parseNuGetVersion(version).prerelease != ""
	case schemeDeb:
		_, upstream, revision := splitDebianVersion(version)
		return true, strings.Contains(upstream, "~") || strings.Contains(revision, "~")
	case schemeRPM:
		_, releaseVersion, release := splitRPMVersion(version)
		return true, strings.Contains(releaseVersion, "~") || strings.Contains(release, "~")
	case schemeMaven:
		return true, mavenVersionIsPrerelease(version)
	case schemeOpenSSL:
		parsed, ok := parseOpenSSLVersion(version)
		if !ok {
			return false, false
		}
		if cmpNumStr(parsed.core[0], "3") >= 0 {
			return true, strings.HasPrefix(parsed.patch, "-")
		}
		return true, strings.HasPrefix(parsed.patch, "-alpha") || strings.HasPrefix(parsed.patch, "-beta")
	case schemeFreeBSD:
		return true, freeBSDPrerelease(version)
	case schemeGentoo:
		return true, gentooVersionIsPrerelease(version)
	case schemeAPK:
		return true, apkVersionIsPrerelease(version)
	case schemeConan:
		_, _, prerelease, _, _ := splitConanVersion(version)
		return true, prerelease
	case schemeLexicographic, schemeDatetime, schemeIntDot, schemeNginx, schemeALPM:
		return true, false
	}

	parsed, err := ParseVersion(version)
	return err == nil, err == nil && parsed.IsPrerelease()
}

func mavenVersionIsPrerelease(version string) bool {
	releaseOrder := mavenQualifierOrder[""]
	var buf mavenBuffer
	for _, component := range buf.parse(version) {
		if component.isNumeric {
			continue
		}
		order, _ := getMavenQualifierOrder(component.value)
		if order < releaseOrder {
			return true
		}
	}
	return false
}

func gentooVersionIsPrerelease(version string) bool {
	version, _ = splitGentooRevision(version)
	_, suffixes, more := splitGentooBase(version)
	for more {
		suffix, rest, hasMore := nextGentooSuffix(suffixes)
		kind, _ := parseGentooSuffix(suffix)
		if gentooSuffixRank(kind) < 0 {
			return true
		}
		suffixes, more = rest, hasMore
	}
	return false
}

// Normalize normalizes a version string to a consistent format.
func Normalize(version string) (string, error) {
	v, err := ParseVersion(version)
	if err != nil {
		return "", err
	}
	return v.String(), nil
}

// NormalizeWithScheme normalizes a version without discarding scheme-specific
// components. Schemes without a canonical text form are validated and trimmed.
func NormalizeWithScheme(version, scheme string) (string, error) {
	return normalizeVersionForScheme(version, scheme)
}

// Exact creates a range that matches only the specified version.
func Exact(version string) *Range {
	return NewRange([]Interval{ExactInterval(version)})
}

// GreaterThan creates a range for versions greater than (or equal to) the specified version.
func GreaterThan(version string, inclusive bool) *Range {
	return NewRange([]Interval{GreaterThanInterval(version, inclusive)})
}

// LessThan creates a range for versions less than (or equal to) the specified version.
func LessThan(version string, inclusive bool) *Range {
	return NewRange([]Interval{LessThanInterval(version, inclusive)})
}

// Unbounded creates a range that matches all versions.
func Unbounded() *Range {
	return NewRange([]Interval{UnboundedInterval()})
}

// Empty creates a range that matches no versions.
func Empty() *Range {
	return NewRange([]Interval{EmptyInterval()})
}

// ToVersString converts a Range back to a vers URI string. See
// Parser.ToVersString for what an empty Range gives.
func ToVersString(r *Range, scheme string) string {
	return defaultParser.ToVersString(r, scheme)
}

var defaultParser = NewParser()
