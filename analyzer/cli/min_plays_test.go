package cli

import (
	"bytes"
	"slices"
	"strings"
	"testing"
)

func TestMinPlays(t *testing.T) {
	for _, tc := range []struct {
		threshold string
		rows      []string
	}{
		{"10000", []string{"3. 10000", "4. 25000", "5. 10000"}},
		{"0", []string{"1. 0", "2. 9999", "3. 10000", "4. 25000", "5. 10000"}},
		{"10000000", nil},
	} {
		t.Run(tc.threshold, func(t *testing.T) {
			src := &fakeSource{values: []int{0, 9999, 10000, 25000, 10000}}
			args := []string{"analyze", "--count=5", "--subject=A", "--no-color", "--min-plays", tc.threshold}
			var out, diag bytes.Buffer
			if code := run(args, &out, &diag, src); code != 0 {
				t.Fatalf("exit %d: %s", code, diag.String())
			}
			list, stats, ok := strings.Cut(out.String(), "Статистика прослуховувань")
			if !ok || !strings.Contains(stats, "Сума: 54999\n") || !strings.Contains(stats, "Мінімум: 0\n") {
				t.Fatalf("expected full statistics: %s", out.String())
			}
			var rows []string
			for _, line := range strings.Split(list, "\n") {
				if pair, _, found := strings.Cut(line, " — "); found {
					rows = append(rows, strings.Join(strings.Fields(pair), " "))
				}
			}
			if !slices.Equal(rows, tc.rows) || (tc.threshold != "0" && strings.Contains(list, "9999")) {
				t.Errorf("want %v, got %s", tc.rows, list)
			}
		})
	}
}

func TestInvalidMinPlays(t *testing.T) {
	for _, value := range []string{"-1", "10000001", "1.5", "abc", ""} {
		var out, diag bytes.Buffer
		src := &fakeSource{}
		args := []string{"analyze", "--count=5", "--subject=A", "--min-plays=" + value}
		code := run(args, &out, &diag, src)
		if code != 2 || src.calls != 0 || out.Len() != 0 || !strings.Contains(diag.String(), "min-plays") {
			t.Errorf("threshold %q: code %d, calls %d, out=%q, err=%q", value, code, src.calls, out.String(), diag.String())
		}
	}
}
