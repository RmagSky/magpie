package plugin

import "testing"

// A spec pinned to a version tag is measured against the repository's latest
// release, not its branch: commits after the release are not an update.

func TestVersionTagMatchesReleases(t *testing.T) {
	yes := []string{"0.5.3", "v1.2.0", "10.0.12"}
	no := []string{"main", "1.2", "dev-1.2.3", "semver:^1.0"}
	for _, r := range yes {
		if !versionTag.MatchString(r) {
			t.Errorf("%q should read as a release", r)
		}
	}
	for _, r := range no {
		if versionTag.MatchString(r) {
			t.Errorf("%q should not read as a release", r)
		}
	}
}

func TestSemverAfter(t *testing.T) {
	cases := []struct {
		a, b string
		want bool
	}{
		{"0.5.4", "0.5.3", true},
		{"v0.6.0", "0.5.9", true},
		{"1.0.0", "0.99.99", true},
		{"0.5.3", "0.5.3", false},
		{"0.5.2", "0.5.3", false},
		{"v1.10.0", "v1.9.0", true},
	}
	for _, c := range cases {
		if got := semverAfter(c.a, c.b); got != c.want {
			t.Errorf("semverAfter(%q, %q) = %v, want %v", c.a, c.b, got, c.want)
		}
	}
}
