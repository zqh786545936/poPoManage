package scanner

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"
)

type regionAlias struct {
	Alias         string
	CanonicalName string
	Code          string
	Priority      int
}

var regionAliases = buildRegionAliases()

func parseStructuredFileName(baseName string) (regionName string, regionCode string, examYear int) {
	normalized := normalizeFileName(baseName)
	examYear = extractExamYear(normalized)

	for _, alias := range regionAliases {
		if strings.Contains(normalized, alias.Alias) {
			return alias.CanonicalName, alias.Code, examYear
		}
	}

	return "", defaultRegionCode, examYear
}

func normalizeFileName(name string) string {
	replacer := strings.NewReplacer(
		" ", "",
		"\t", "",
		"_", "",
		"-", "",
		"－", "",
		"—", "",
		"（", "(",
		"）", ")",
		"【", "[",
		"】", "]",
	)
	return strings.TrimSpace(replacer.Replace(name))
}

func extractExamYear(name string) int {
	yearRe := regexp.MustCompile(`(?:19|20)\d{2}`)
	match := yearRe.FindString(name)
	if match == "" {
		return 0
	}

	var year int
	if _, err := fmt.Sscanf(match, "%d", &year); err != nil {
		return 0
	}
	if year < 1990 || year > 2035 {
		return 0
	}
	return year
}

func buildRegionAliases() []regionAlias {
	preferredNames := make(map[string]string, len(regionCodeMap))
	for name, code := range regionCodeMap {
		if existing, ok := preferredNames[code]; !ok || compareCanonicalNames(name, existing) < 0 {
			preferredNames[code] = name
		}
	}

	aliases := make([]regionAlias, 0, len(regionCodeMap))
	for name, code := range regionCodeMap {
		canonicalName := name
		if !looksCanonicalRegionName(name) {
			canonicalName = preferredNames[code]
		}
		aliases = append(aliases, regionAlias{
			Alias:         normalizeFileName(name),
			CanonicalName: canonicalName,
			Code:          code,
			Priority:      regionPriority(canonicalName),
		})
	}

	sort.SliceStable(aliases, func(i, j int) bool {
		leftLen := utf8.RuneCountInString(aliases[i].Alias)
		rightLen := utf8.RuneCountInString(aliases[j].Alias)
		if leftLen != rightLen {
			return leftLen > rightLen
		}
		if aliases[i].Priority != aliases[j].Priority {
			return aliases[i].Priority > aliases[j].Priority
		}
		return aliases[i].Alias < aliases[j].Alias
	})

	return aliases
}

func compareCanonicalNames(left string, right string) int {
	leftScore := canonicalNameScore(left)
	rightScore := canonicalNameScore(right)
	if leftScore != rightScore {
		if leftScore > rightScore {
			return -1
		}
		return 1
	}

	leftLen := utf8.RuneCountInString(left)
	rightLen := utf8.RuneCountInString(right)
	if leftLen != rightLen {
		if leftLen > rightLen {
			return -1
		}
		return 1
	}

	return strings.Compare(left, right)
}

func canonicalNameScore(name string) int {
	score := regionPriority(name) * 100
	if looksCanonicalRegionName(name) {
		score += 50
	}
	score += utf8.RuneCountInString(name)
	return score
}

func looksCanonicalRegionName(name string) bool {
	suffixes := []string{"特别行政区", "自治区", "自治州", "地区", "盟", "省", "市", "州", "县"}
	for _, suffix := range suffixes {
		if strings.HasSuffix(name, suffix) {
			return true
		}
	}
	return false
}

func regionPriority(name string) int {
	switch {
	case strings.HasSuffix(name, "特别行政区"):
		return 6
	case strings.HasSuffix(name, "自治区"):
		return 5
	case strings.HasSuffix(name, "自治州"), strings.HasSuffix(name, "地区"), strings.HasSuffix(name, "盟"):
		return 4
	case strings.HasSuffix(name, "市"):
		return 3
	case strings.HasSuffix(name, "省"):
		return 2
	default:
		return 1
	}
}
