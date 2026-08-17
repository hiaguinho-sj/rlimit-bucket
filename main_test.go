package main

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

func TestParseConfig(t *testing.T) {
	cases := []struct {
		name      string
		args      []string
		wantRate  float64
		wantBurst float64
		wantErr   bool
	}{
		{"defaults", nil, 5, 10, false},
		{"explicit", []string{"--rate", "2.5", "--burst", "4"}, 2.5, 4, false},
		{"zero rate", []string{"--rate", "0"}, 0, 0, true},
		{"negative burst", []string{"--burst", "-3"}, 0, 0, true},
		{"unknown flag", []string{"--nope"}, 0, 0, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var errBuf bytes.Buffer
			cfg, err := parseConfig(tc.args, &errBuf)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("parseConfig(%v) accepted bad input", tc.args)
				}
				return
			}
			if err != nil {
				t.Fatalf("parseConfig(%v) returned %v", tc.args, err)
			}
			if cfg.rate != tc.wantRate || cfg.burst != tc.wantBurst {
				t.Fatalf("got rate=%v burst=%v, want %v/%v", cfg.rate, cfg.burst, tc.wantRate, tc.wantBurst)
			}
		})
	}
}

func TestRunStream(t *testing.T) {
	clock := time.Date(2024, 4, 2, 9, 30, 0, 0, time.UTC)
	l := newTestLimiter(1, 2, &clock)
	var out, errOut bytes.Buffer
	code := run(l, strings.NewReader("a\na\na\n\nb\n"), &out, &errOut)
	if code != 0 {
		t.Fatalf("run returned %d", code)
	}
	got := strings.Split(strings.TrimSpace(out.String()), "\n")
	want := []string{"allow a", "allow a", "deny a", "allow b"}
	if len(got) != len(want) {
		t.Fatalf("stdout lines = %v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("line %d = %q, want %q", i, got[i], want[i])
		}
	}
	if !strings.Contains(errOut.String(), "allowed=3 rejected=1") {
		t.Fatalf("summary = %q", errOut.String())
	}
}
