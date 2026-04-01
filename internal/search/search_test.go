package search

import "testing"

func TestMatchFuzzy(t *testing.T) {
	tests := []struct {
		name      string
		query     string
		candidate string
		want      bool
	}{
		{"empty query", "", "com.jeremie.launchtui.test", true},
		{"exact", "launchtui", "com.jeremie.launchtui.test", true},
		{"subsequence", "ltt", "com.jeremie.launchtui.test", true},
		{"case insensitive", "LaUnCh", "com.jeremie.launchtui.test", true},
		{"two tokens", "jer test", "com.jeremie.launchtui.test", true},
		{"no match", "xyz", "com.jeremie.launchtui.test", false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := MatchFuzzy(tc.query, tc.candidate)
			if got != tc.want {
				t.Fatalf("MatchFuzzy(%q, %q)=%v want %v", tc.query, tc.candidate, got, tc.want)
			}
		})
	}
}
