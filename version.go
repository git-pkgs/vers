package vers

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	schemeALPM          = "alpm"
	schemeAlpine        = "alpine"
	schemeAPK           = "apk"
	schemeBazel         = "bazel"
	schemeCargo         = "cargo"
	schemeComposer      = "composer"
	schemeConan         = "conan"
	schemeDatetime      = "datetime"
	schemeDeb           = "deb"
	schemeDebian        = "debian"
	schemeElixir        = "elixir"
	schemeGem           = "gem"
	schemeGentoo        = "gentoo"
	schemeFreeBSD       = "freebsd"
	schemeGo            = "go"
	schemeGolang        = "golang"
	schemeHex           = "hex"
	schemeIntDot        = "intdot"
	schemeLexicographic = "lexicographic"
	schemeMaven         = "maven"
	schemeNginx         = "nginx"
	schemeNPM           = "npm"
	schemeNuGet         = "nuget"
	schemeOpenSSL       = "openssl"
	schemePyPI          = "pypi"
	schemePub           = "pub"
	schemeRPM           = "rpm"
	schemeRubyGems      = "rubygems"
	schemeSemVer        = "semver"
	qualifierAlpha      = "alpha"
	qualifierBeta       = "beta"
	qualifierPre        = "pre"
)

// SemanticVersionRegex matches semantic version strings (with optional v prefix).
var SemanticVersionRegex = regexp.MustCompile(`^v?(\d+)(?:\.(\d+))?(?:\.(\d+))?(?:-([^+]+))?(?:\+(.+))?$`)

// versionCache caches parsed versions to avoid re-parsing the same strings.
var versionCache = &boundedCache{
	items: make(map[string]*VersionInfo),
	max:   10000, //nolint:mnd
}

type boundedCache struct {
	mu    sync.RWMutex
	items map[string]*VersionInfo
	max   int
}

func (c *boundedCache) Load(key string) (*VersionInfo, bool) {
	c.mu.RLock()
	v, ok := c.items[key]
	c.mu.RUnlock()
	return v, ok
}

func (c *boundedCache) Store(key string, value *VersionInfo) {
	c.mu.Lock()
	if len(c.items) >= c.max {
		c.items = make(map[string]*VersionInfo)
	}
	c.items[key] = value
	c.mu.Unlock()
}

// VersionInfo represents a parsed version with its components.
type VersionInfo struct {
	Major      int
	Minor      int
	Patch      int
	Prerelease string
	Build      string
	Original   string
}

// ParseVersion parses a version string into its components.
func ParseVersion(s string) (*VersionInfo, error) {
	if s == "" {
		return nil, fmt.Errorf("empty version string")
	}

	if cached, ok := versionCache.Load(s); ok {
		return cached, nil
	}

	v, err := parseVersionUncached(s)
	if err != nil {
		return nil, err
	}
	versionCache.Store(s, v)
	return v, nil
}

func parseVersionUncached(s string) (*VersionInfo, error) {
	v := &VersionInfo{Original: s}

	if isDigits(s) {
		v.Major, _ = strconv.Atoi(s)
		return v, nil
	}

	if semver, ok := parseSemverValue(s); ok {
		return parseSemverValueInfo(v, semver), nil
	}

	if strings.Contains(s, ".") {
		return parseDotSeparated(v, s), nil
	}

	if strings.Contains(s, "-") {
		parts := strings.SplitN(s, "-", 2) //nolint:mnd
		v.Major, _ = strconv.Atoi(parts[0])
		if len(parts) > 1 {
			v.Prerelease = parts[1]
		}
		return v, nil
	}

	return nil, fmt.Errorf("invalid version format: %s", s)
}

func parseSemverValueInfo(v *VersionInfo, semver semverValue) *VersionInfo {
	if semver.core[0] != "" {
		v.Major, _ = strconv.Atoi(semver.core[0])
	}
	if semver.core[1] != "" {
		v.Minor, _ = strconv.Atoi(semver.core[1])
	}
	if semver.core[2] != "" {
		v.Patch, _ = strconv.Atoi(semver.core[2])
	}
	v.Prerelease = semver.pre
	if i := strings.IndexByte(v.Original, '+'); i >= 0 {
		v.Build = v.Original[i+1:]
	}
	return v
}

func parseDotSeparated(v *VersionInfo, s string) *VersionInfo {
	parts := strings.Split(s, ".")
	if len(parts) >= 1 {
		v.Major, _ = strconv.Atoi(parts[0])
	}
	if len(parts) >= 2 && !strings.Contains(parts[1], "-") { //nolint:mnd
		v.Minor, v.Prerelease = splitAlphaSuffix(parts[1])
	}
	if len(parts) >= 3 && v.Prerelease == "" { //nolint:mnd
		if strings.Contains(parts[2], "-") {
			patchParts := strings.SplitN(parts[2], "-", 2) //nolint:mnd
			v.Patch, _ = strconv.Atoi(patchParts[0])
			if len(patchParts) > 1 {
				v.Prerelease = patchParts[1]
			}
		} else {
			v.Patch, v.Prerelease = splitAlphaSuffix(parts[2])
		}
	}
	if len(parts) > 3 && v.Prerelease == "" { //nolint:mnd
		v.Prerelease = strings.Join(parts[3:], ".")
	}
	return v
}

// splitAlphaSuffix splits a segment into its leading integer and a trailing
// suffix that starts with a letter. "2b1" -> (2, "b1"), "dev1" -> (0, "dev1"),
// "5" -> (5, ""). Segments whose non-numeric tail does not start with a letter
// (e.g. "0|2", "0~rc1") return ("", 0) with the tail dropped, matching the
// previous behaviour for schemes we don't yet handle here.
func splitAlphaSuffix(s string) (int, string) {
	i := 0
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		i++
	}
	if i < len(s) && isLetter(s[i]) {
		n, _ := strconv.Atoi(s[:i])
		return n, s[i:]
	}
	n, _ := strconv.Atoi(s)
	return n, ""
}

func isLetter(c byte) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

// String returns the normalized version string.
func (v *VersionInfo) String() string {
	result := fmt.Sprintf("%d.%d.%d", v.Major, v.Minor, v.Patch)
	if v.Prerelease != "" {
		result += "-" + v.Prerelease
	}
	return result
}

// Compare compares this version to another.
// Returns -1 if v < other, 0 if v == other, 1 if v > other.
func (v *VersionInfo) Compare(other *VersionInfo) int {
	// Compare major
	if v.Major < other.Major {
		return -1
	}
	if v.Major > other.Major {
		return 1
	}

	// Compare minor
	if v.Minor < other.Minor {
		return -1
	}
	if v.Minor > other.Minor {
		return 1
	}

	// Compare patch
	if v.Patch < other.Patch {
		return -1
	}
	if v.Patch > other.Patch {
		return 1
	}

	// Handle prerelease comparison
	// No prerelease > has prerelease (1.0.0 > 1.0.0-alpha)
	if v.Prerelease == "" && other.Prerelease != "" {
		return 1
	}
	if v.Prerelease != "" && other.Prerelease == "" {
		return -1
	}
	if v.Prerelease == "" && other.Prerelease == "" {
		return 0
	}

	return comparePrerelease(v.Prerelease, other.Prerelease)
}

// IsStable returns true if this is a stable release (no prerelease).
func (v *VersionInfo) IsStable() bool {
	return v.Prerelease == ""
}

// IsPrerelease returns true if this is a prerelease version.
func (v *VersionInfo) IsPrerelease() bool {
	return v.Prerelease != ""
}

// IncrementMajor returns a new version with major incremented.
func (v *VersionInfo) IncrementMajor() *VersionInfo {
	return &VersionInfo{
		Major: v.Major + 1,
		Minor: 0,
		Patch: 0,
	}
}

// IncrementMinor returns a new version with minor incremented.
func (v *VersionInfo) IncrementMinor() *VersionInfo {
	return &VersionInfo{
		Major: v.Major,
		Minor: v.Minor + 1,
		Patch: 0,
	}
}

// IncrementPatch returns a new version with patch incremented.
func (v *VersionInfo) IncrementPatch() *VersionInfo {
	return &VersionInfo{
		Major: v.Major,
		Minor: v.Minor,
		Patch: v.Patch + 1,
	}
}

// CompareVersions compares two version strings.
// Returns -1 if a < b, 0 if a == b, 1 if a > b.
func CompareVersions(a, b string) int {
	if a == b {
		return 0
	}
	if a == "" {
		return -1
	}
	if b == "" {
		return 1
	}
	if va, ok := parseSemverValue(a); ok {
		if vb, ok := parseSemverValue(b); ok {
			for i := range va.core {
				if c := cmpNumStr(va.core[i], vb.core[i]); c != 0 {
					return c
				}
			}
			return compareSemverPrereleaseStrings(va.pre, vb.pre)
		}
	}

	va, errA := ParseVersion(a)
	vb, errB := ParseVersion(b)

	if errA != nil && errB != nil {
		// Fall back to string comparison
		if a < b {
			return -1
		}
		return 1
	}
	if errA != nil {
		return -1
	}
	if errB != nil {
		return 1
	}

	return va.Compare(vb)
}

// CompareWithScheme compares two version strings using scheme-specific rules.
// Returns -1 if a < b, 0 if a == b, 1 if a > b.
func CompareWithScheme(a, b, scheme string) int {
	if a == b {
		return 0
	}
	if scheme == schemeBazel || scheme == schemeGem || scheme == schemeRubyGems || scheme == schemeGo || scheme == schemeGolang {
		return compareFuncFor(scheme)(a, b)
	}
	if a == "" {
		return -1
	}
	if b == "" {
		return 1
	}

	return compareFuncFor(scheme)(a, b)
}

// compareFuncFor returns the version comparison function for a scheme.
func compareFuncFor(scheme string) func(a, b string) int {
	switch scheme {
	case schemeBazel:
		return compareBazel
	case schemeSemVer, schemeHex, schemeElixir, schemeNginx, schemeNPM:
		return func(a, b string) int { return orderInvalid(compareSemver(a, b), a, b, schemeSemVer) }
	case schemeCargo:
		return func(a, b string) int { return orderInvalid(compareCargo(a, b), a, b, schemeCargo) }
	case schemeGo, schemeGolang:
		return compareGo
	case schemeComposer:
		return compareComposer
	case schemePub:
		// pub accepts only x.y.z, but "1.2" and "v1.2.0" still name one version.
		return func(a, b string) int { return orderInvalid(comparePub(a, b), a, b, schemeSemVer) }
	case schemeGem, schemeRubyGems:
		return compareGem
	case schemeDeb, schemeDebian:
		return func(a, b string) int { return orderInvalid(compareDebian(a, b), a, b, schemeDeb) }
	case schemeRPM:
		return compareRPM
	case schemeNuGet:
		return func(a, b string) int { return orderInvalid(compareNuGet(a, b), a, b, schemeNuGet) }
	case schemeMaven:
		return compareMaven
	case schemePyPI:
		return func(a, b string) int { return orderInvalid(comparePyPI(a, b), a, b, schemePyPI) }
	case schemeLexicographic:
		return cmpString
	case schemeDatetime:
		return compareDatetime
	case schemeIntDot:
		return compareIntDot
	case schemeAPK, schemeAlpine:
		return func(a, b string) int { return orderInvalid(compareAPK(a, b), a, b, schemeAPK) }
	case schemeFreeBSD:
		return compareFreeBSD
	case schemeGentoo:
		return compareGentoo
	case schemeALPM:
		return compareALPM
	case schemeConan:
		return compareConan
	case schemeOpenSSL:
		return compareOpenSSL
	default:
		return func(a, b string) int { return orderInvalid(CompareVersions(a, b), a, b, schemeSemVer) }
	}
}

// orderInvalid returns c, the result of comparing a with b, unless it is 0 for
// two different versions of which at least one is invalid for the scheme. An
// invalid version sorts before a valid one, and two sort by their text.
func orderInvalid(c int, a, b, scheme string) int {
	if c != 0 || a == b {
		return c
	}
	validA, validB := validVersionForScheme(a, scheme), validVersionForScheme(b, scheme)
	switch {
	case validA && validB:
		return 0
	case validA:
		return 1
	case validB:
		return -1
	default:
		return cmpText(a, b)
	}
}

// cmpText compares two strings byte by byte, and runs of digits as numbers, so
// "1.0_9" sorts before "1.0_10". Only identical strings are equal.
func cmpText(a, b string) int {
	restA, restB := a, b
	for restA != "" && restB != "" {
		numA, numB := leadingDigits(restA), leadingDigits(restB)
		if numA == "" || numB == "" {
			if restA[0] != restB[0] {
				return cmpInt(int(restA[0]), int(restB[0]))
			}
			restA, restB = restA[1:], restB[1:]
			continue
		}
		if c := cmpNumStr(numA, numB); c != 0 {
			return c
		}
		restA, restB = restA[len(numA):], restB[len(numB):]
	}
	if c := cmpInt(len(restA), len(restB)); c != 0 {
		return c
	}
	return cmpString(a, b)
}

func leadingDigits(s string) string {
	return s[:len(s)-len(strings.TrimLeft(s, "0123456789"))]
}

// consistentOrderFor returns a test for the versions that compareFuncFor's
// comparison orders consistently: it compares them by a parsed key, and
// orderInvalid breaks ties within one key by validity and then by text, so
// it is transitive over any set of them. It returns nil for schemes
// with no such test. Versions that fail it reach fallback comparisons that
// can order three versions in a cycle.
func consistentOrderFor(scheme string) func(version string) bool {
	switch scheme {
	case schemeDeb, schemeDebian, schemeGem, schemeRubyGems, schemeNuGet:
		return func(string) bool { return true }
	case schemeSemVer, schemeHex, schemeElixir, schemeNginx, schemeNPM:
		return func(version string) bool {
			_, ok := parseSemverValue(strings.TrimSpace(version))
			return ok
		}
	case schemePyPI:
		return func(version string) bool {
			_, ok := parsePEP440(version)
			return ok
		}
	case schemeComposer:
		return func(version string) bool {
			_, ok := parseComposerVersion(version)
			return ok && !isComposerBranchVersion(version)
		}
	case schemeMaven:
		return mavenOrderConsistent
	default:
		return nil
	}
}

// mavenOrderConsistent accepts dotted numbers optionally followed by one
// pre-release qualifier and its number, such as 1.2, 1.2-rc1 or 1.2.beta-3.
// compareMaven is transitive over these. Other shapes are not: a missing
// component equals a zero but not what a zero equals, so 1-rc, 1-rc.0 and
// 1-rc5 form a cycle.
func mavenOrderConsistent(version string) bool {
	var buf mavenBuffer
	components := buf.parse(version)
	i := 0
	for i < len(components) && components[i].isNumeric && !components[i].afterDash {
		i++
	}
	if i == 0 {
		return false
	}
	if i == len(components) {
		return true
	}
	if components[i].isNumeric {
		return false
	}
	order, known := getMavenQualifierOrder(components[i].value)
	if !known || order >= mavenQualifierOrder[""] {
		return false
	}
	i++
	if i < len(components) && components[i].isNumeric && components[i].afterDash {
		i++
	}
	return i == len(components)
}

func compareDatetime(a, b string) int {
	ta, errA := time.Parse(time.RFC3339Nano, a)
	tb, errB := time.Parse(time.RFC3339Nano, b)
	if errA != nil || errB != nil {
		return cmpString(a, b)
	}
	return ta.Compare(tb)
}

func canonicalScheme(scheme string) string {
	switch scheme {
	case schemeRubyGems:
		return schemeGem
	case schemeDebian:
		return schemeDeb
	case schemeGolang:
		return schemeGo
	case schemeElixir:
		return schemeHex
	case schemeAlpine:
		return schemeAPK
	default:
		return scheme
	}
}

// compareNuGet compares two NuGet version strings.
// NuGet uses 4-part versions, trailing zeros are equivalent, and prereleases are case-insensitive.
func compareNuGet(a, b string) int {
	partsA := parseNuGetVersion(a)
	partsB := parseNuGetVersion(b)

	// Compare numeric parts (up to 4)
	for i := 0; i < 4; i++ {
		if c := cmpNumStr(partsA.numeric[i], partsB.numeric[i]); c != 0 {
			return c
		}
	}

	// Handle prerelease comparison
	// No prerelease > has prerelease (1.0.0 > 1.0.0-alpha)
	if partsA.prerelease == "" && partsB.prerelease != "" {
		return 1
	}
	if partsA.prerelease != "" && partsB.prerelease == "" {
		return -1
	}
	if partsA.prerelease == "" && partsB.prerelease == "" {
		return 0
	}

	// NuGet prerelease comparison is case-insensitive
	return compareNuGetPrerelease(partsA.prerelease, partsB.prerelease)
}

type nugetVersion struct {
	numeric    [4]string // major, minor, patch, revision
	prerelease string
}

func parseNuGetVersion(s string) nugetVersion {
	result := nugetVersion{}

	// Split off build metadata (ignored in comparison)
	if idx := strings.Index(s, "+"); idx != -1 {
		s = s[:idx]
	}

	// Split off prerelease
	if idx := strings.Index(s, "-"); idx != -1 {
		result.prerelease = s[idx+1:]
		s = s[:idx]
	}

	// Parse numeric parts without allocating a temporary slice.
	for i := 0; i < len(result.numeric) && s != ""; i++ {
		part := s
		if dot := strings.IndexByte(s, '.'); dot >= 0 {
			part, s = s[:dot], s[dot+1:]
		} else {
			s = ""
		}
		if isDigits(part) {
			result.numeric[i] = part
		}
	}

	return result
}

func compareNuGetPrerelease(a, b string) int {
	// NuGet prerelease comparison is SemVer 2 ordering, case-insensitive.
	return compareSemverPrereleaseStrings(strings.ToLower(a), strings.ToLower(b))
}

// compareMaven compares two Maven version strings.
// Maven has special qualifier ordering: alpha < beta < milestone < rc < snapshot < "" (release) < sp
// Key rules:
// - A sublist (afterDash) item is LESS than a direct numeric item (list < int)
// - A sublist item is GREATER than a direct string item (list > string)
// - Trailing zeros are removed from the base version (before any sublist starts)
func compareMaven(a, b string) int {
	var bufA, bufB mavenBuffer
	partsA := bufA.parse(a)
	partsB := bufB.parse(b)

	maxLen := len(partsA)
	if len(partsB) > maxLen {
		maxLen = len(partsB)
	}

	for i := 0; i < maxLen; i++ {
		var compA, compB mavenComponent
		if i < len(partsA) {
			compA = partsA[i]
		} else {
			compA = mavenComponent{isNull: true}
		}
		if i < len(partsB) {
			compB = partsB[i]
		} else {
			compB = mavenComponent{isNull: true}
		}

		cmp := compareMavenComponentsNew(compA, compB)
		if cmp != 0 {
			return cmp
		}
	}

	return 0
}

// compareMavenComponentsNew compares two Maven components with proper handling of sublist vs direct items.
func compareMavenComponentsNew(a, b mavenComponent) int {
	if a.isNull && b.isNull {
		return 0
	}
	if a.isNull {
		return -compareMavenToNull(b)
	}
	if b.isNull {
		return compareMavenToNull(a)
	}

	if a.afterDash != b.afterDash {
		return compareMavenDifferentLevels(a, b)
	}

	return compareMavenSameLevel(a, b)
}

func compareMavenDifferentLevels(a, b mavenComponent) int {
	if a.afterDash {
		if b.isNumeric {
			return -1 // sublist < direct numeric
		}
		return 1 // sublist > direct string
	}
	if a.isNumeric {
		return 1 // direct numeric > sublist
	}
	return -1 // direct string < sublist
}

func compareMavenSameLevel(a, b mavenComponent) int {
	if a.isNumeric && b.isNumeric {
		return cmpNumStr(a.value, b.value)
	}
	if a.isNumeric {
		return 1 // numeric > any qualifier
	}
	if b.isNumeric {
		return -1 // qualifier < numeric
	}

	orderA, okA := getMavenQualifierOrder(a.value)
	orderB, okB := getMavenQualifierOrder(b.value)
	if orderA != orderB {
		return cmpInt(orderA, orderB)
	}
	if !okA && !okB {
		return cmpString(a.value, b.value)
	}
	return 0
}

func cmpInt(a, b int) int {
	if a < b {
		return -1
	}
	if a > b {
		return 1
	}
	return 0
}

func cmpString(a, b string) int {
	if a < b {
		return -1
	}
	if a > b {
		return 1
	}
	return 0
}

// compareMavenToNull compares a component to null (missing component).
func compareMavenToNull(comp mavenComponent) int {
	if comp.isNumeric {
		return compareMavenNumericToNull(comp)
	}
	return compareMavenQualifierToNull(comp.value)
}

func compareMavenNumericToNull(comp mavenComponent) int {
	if cmpNumStr(comp.value, "0") == 0 {
		return 0
	}
	return 1
}

func compareMavenQualifierToNull(qualifier string) int {
	orderComp, _ := getMavenQualifierOrder(qualifier)
	orderNull := mavenQualifierOrder[""]
	return cmpInt(orderComp, orderNull)
}

type mavenComponent struct {
	value     string // digits or a normalized qualifier
	isNumeric bool
	isNull    bool
	afterDash bool // true if this component came after a dash (or digit-letter transition)
}

// Maven qualifier ordering
// Order: alpha < beta < milestone < rc < snapshot < "" (release) < sp < unknown < numbers
//
//nolint:mnd,goconst
var mavenQualifierOrder = map[string]int{
	qualifierAlpha: 1,
	qualifierBeta:  2,
	"milestone":    3,
	"rc":           4,
	"snapshot":     5,
	"":             6, // release
	"sp":           7, // sp comes after release but before unknown qualifiers
}

func getMavenQualifierOrder(q string) (int, bool) {
	order, ok := mavenQualifierOrder[strings.ToLower(q)]
	if ok {
		return order, true
	}
	return 8, false //nolint:mnd
}

// Common versions fit on the stack. Longer versions grow the slice as needed.
type mavenBuffer [8]mavenComponent

func (buf *mavenBuffer) parse(s string) []mavenComponent {
	s = strings.ToLower(s)
	components := buf[:0]
	for i := skipMavenSeparators(s, 0); i < len(s); {
		start := i
		numeric := isASCIIDigit(s[i])
		i++
		for i < len(s) && s[i] != '.' && s[i] != '-' && isASCIIDigit(s[i]) == numeric {
			i++
		}

		part := s[start:i]
		// A dash or a digit/letter transition starts a sublist. Among
		// consecutive separators only the last one determines the level.
		afterDash := start > 0 && s[start-1] != '.'
		i = skipMavenSeparators(s, i)
		if !numeric {
			nextIsDigit := i < len(s) && isASCIIDigit(s[i])
			part = normalizeMavenQualifierWithNext(part, nextIsDigit)
			if part == "" {
				continue
			}
		}
		components = append(components, mavenComponent{value: part, isNumeric: numeric, afterDash: afterDash})
	}
	return normalizeMavenComponents(components)
}

func skipMavenSeparators(s string, i int) int {
	for i < len(s) && (s[i] == '.' || s[i] == '-') {
		i++
	}
	return i
}

// normalizeMavenComponents removes trailing null-equivalent components.
// In Maven, trailing zeros are removed from each "level":
// - From the base version (before any sublist)
// - From the end of the version
// This makes "1.0-a" normalize to [1, a] (the 0 is trailing in the base)
func normalizeMavenComponents(components []mavenComponent) []mavenComponent {
	if len(components) == 0 {
		return components
	}

	// Find the first sublist component (afterDash=true)
	firstSublistIdx := -1
	for i, c := range components {
		if c.afterDash {
			firstSublistIdx = i
			break
		}
	}

	// Remove trailing zeros from the base portion (before first sublist)
	if firstSublistIdx > 0 {
		// Trim trailing zeros from base (indices 0 to firstSublistIdx-1)
		baseEnd := firstSublistIdx
		for baseEnd > 1 && components[baseEnd-1].isNumeric && cmpNumStr(components[baseEnd-1].value, "0") == 0 {
			baseEnd--
		}
		if baseEnd < firstSublistIdx {
			components = append(components[:baseEnd], components[firstSublistIdx:]...)
		}
	} else if firstSublistIdx == -1 {
		// No sublist - just remove trailing zeros from the end
		for len(components) > 0 {
			last := components[len(components)-1]
			if last.isNumeric && cmpNumStr(last.value, "0") == 0 {
				components = components[:len(components)-1]
			} else {
				break
			}
		}
	}
	// If firstSublistIdx == 0, the first component is a sublist, nothing to trim from base

	return components
}

// normalizeMavenQualifier normalizes Maven qualifier aliases
// In Maven, single-letter qualifiers (a, b, m) only become their full forms when followed by a digit
// This is handled by normalizeMavenQualifierWithNext
func normalizeMavenQualifier(q string) string {
	switch q {
	case "cr":
		return "rc"
	case "ga", "final", "release":
		return "" // These are equivalent to release (no qualifier)
	default:
		return q
	}
}

// normalizeMavenQualifierWithNext normalizes a qualifier considering the next part
func normalizeMavenQualifierWithNext(q string, nextIsDigit bool) string {
	// Single-letter qualifiers become their full form only when followed by a digit
	if nextIsDigit && len(q) == 1 {
		switch q {
		case "a":
			return qualifierAlpha
		case "b":
			return qualifierBeta
		case "m":
			return "milestone"
		}
	}
	return normalizeMavenQualifier(q)
}

func comparePrerelease(a, b string) int {
	partsA := strings.Split(a, ".")
	partsB := strings.Split(b, ".")

	maxLen := len(partsA)
	if len(partsB) > maxLen {
		maxLen = len(partsB)
	}

	for i := 0; i < maxLen; i++ {
		var partA, partB string
		if i < len(partsA) {
			partA = partsA[i]
		}
		if i < len(partsB) {
			partB = partsB[i]
		}

		if partA == "" {
			return -1
		}
		if partB == "" {
			return 1
		}

		// Try numeric comparison
		numA, errA := strconv.Atoi(partA)
		numB, errB := strconv.Atoi(partB)

		if errA == nil && errB == nil {
			if numA < numB {
				return -1
			}
			if numA > numB {
				return 1
			}
		} else {
			// String comparison
			if partA < partB {
				return -1
			}
			if partA > partB {
				return 1
			}
		}
	}

	return 0
}
