package search

import "strings"

func MatchFuzzy(query string, candidate string) bool {
	q := strings.TrimSpace(strings.ToLower(query))
	c := strings.ToLower(candidate)
	if q == "" {
		return true
	}

	for _, token := range strings.Fields(q) {
		if !subsequence(token, c) {
			return false
		}
	}
	return true
}

func subsequence(needle, haystack string) bool {
	if needle == "" {
		return true
	}

	ri := 0
	runes := []rune(needle)
	for _, hr := range haystack {
		if hr == runes[ri] {
			ri++
			if ri == len(runes) {
				return true
			}
		}
	}
	return false
}
