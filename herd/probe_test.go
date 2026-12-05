package herd

import "testing"

func TestLooksLikeHerdWhich(t *testing.T) {
	t.Parallel()
	cases := []struct {
		out  string
		want bool
	}{
		{"This site is served by [Valet\\Drivers\\BasicValetDriver].", true},
		{`{"path":"/app","driver":"Valet\\Drivers\\BasicValetDriver"}`, true},
		{"LaravelGoValetDriver", true},
		{"", false},
		{"Error finding executable PHP. Quitting for safety.", false},
		{"php: command not found\nError finding executable PHP.", false},
	}
	for _, tc := range cases {
		if got := looksLikeHerdWhich(tc.out); got != tc.want {
			t.Fatalf("looksLikeHerdWhich(%q)=%v, want %v", tc.out, got, tc.want)
		}
	}
}
