package main

import (
	"strings"
	"testing"
)

func TestGitHubHeadingSlug(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{"Simple Heading", "simple-heading"},
		{"3. Build my_data.bin \u2014 required on every fresh checkout",
			"3-build-my_databin-required-on-every-fresh-checkout"},
		{"A - B", "a-b"},
		{"What's new?", "whats-new"},
	}
	for _, tc := range tests {
		got := githubHeadingSlug(tc.in)
		if got != tc.want {
			t.Errorf("githubHeadingSlug(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestHeadingIDIncludesInlineCode(t *testing.T) {
	src := "## 3. Build `my_data.bin` \u2014 required on every fresh checkout\n"
	out := string(renderMarkdown([]byte(src)))
	want := `id="3-build-my_databin-required-on-every-fresh-checkout"`
	if !strings.Contains(out, want) {
		t.Fatalf("heading with inline code has wrong id, want %s in:\n%s", want, out)
	}
}
