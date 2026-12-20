package main

import "testing"

func TestStatusLine(t *testing.T) {
	cases := []struct {
		goos, goarch, want string
	}{
		{"linux", "amd64", "standcheck: ready (linux/amd64)"},
		{"linux", "arm64", "standcheck: ready (linux/arm64)"},
	}
	for _, c := range cases {
		got := statusLine(c.goos, c.goarch)
		if got != c.want {
			t.Fatalf("statusLine(%q,%q) = %q, want %q", c.goos, c.goarch, got, c.want)
		}
	}
}
