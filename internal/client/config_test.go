package client

import "testing"

func TestNormalizeServer(t *testing.T) {
	cases := map[string]string{
		"191.96.88.154":            "http://191.96.88.154:7676",
		"191.96.88.154:8080":       "http://191.96.88.154:8080",
		" 10.10.20.26/ ":           "http://10.10.20.26:7676",
		"http://10.10.20.26:7676/": "http://10.10.20.26:7676",
		"https://kouak.example":    "https://kouak.example",
		"::1":                      "http://[::1]:7676",
		"[::1]:9000":               "http://[::1]:9000",
		"localhost":                "http://localhost:7676",
	}
	for in, want := range cases {
		got, err := NormalizeServer(in)
		if err != nil || got != want {
			t.Errorf("NormalizeServer(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
	for _, bad := range []string{"", "ftp://x", "http://"} {
		if _, err := NormalizeServer(bad); err == nil {
			t.Errorf("NormalizeServer(%q) should fail", bad)
		}
	}
}
