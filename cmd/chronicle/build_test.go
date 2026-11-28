package main

import "testing"

const stampedSHA = "08679beff57e82e4749793b73bd7337bfeb796e8"

func TestBuildCommitReportsOnlyAFullSHA(t *testing.T) {
	orig := commit
	t.Cleanup(func() { commit = orig })

	for name, tc := range map[string]struct{ stamped, want string }{
		"a stamped build":     {stampedSHA, stampedSHA},
		"an unstamped build":  {"", ""},
		"an abbreviated sha":  {stampedSHA[:7], ""},
		"a ref, not a commit": {"main", ""},
		"a trailing newline":  {stampedSHA + "\n", ""},
	} {
		t.Run(name, func(t *testing.T) {
			commit = tc.stamped
			if got := buildCommit(); got != tc.want {
				t.Errorf("buildCommit() with %q = %q, want %q", tc.stamped, got, tc.want)
			}
		})
	}
}
