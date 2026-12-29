package main

import (
	"bytes"
	"errors"
	"slices"
	"strings"
	"testing"
)

type fakeSource struct {
	values []int
	err    error
	calls  int
	artist string
	n      int
	seed   *int64
}

func (f *fakeSource) Plays(n int, artist string, seed *int64) ([]int, error) {
	f.calls++
	f.n, f.artist, f.seed = n, artist, seed
	return f.values, f.err
}

func TestCLI(t *testing.T) {
	for _, tc := range []struct {
		name string
		args []string
		code int
		part string
	}{
		{"missing command", nil, 2, "Вкажіть"},
		{"unknown", []string{"other"}, 2, "Невідома"},
		{"extra", []string{"version", "x"}, 2, "Зайві"},
		{"help", []string{"--", "help"}, 0, "Варіант 26"},
		{"short help", []string{"analyze", "-h"}, 0, "--count"},
		{"version", []string{"version"}, 0, version},
		{"missing count", []string{"analyze", "--subject", "AIDA"}, 2, "--count"},
		{"missing subject", []string{"analyze", "--count", "5"}, 2, "--subject"},
		{"unknown flag", []string{"analyze", "--oops"}, 2, "oops"},
		{"bad seed", []string{"analyze", "--seed", "xyz"}, 2, "seed"},
		{"repeat", []string{"analyze", "--count=5", "--count=6", "--subject=A"}, 2, "двічі"},
		{"extra word", []string{"analyze", "--count=5", "--subject=A", "B"}, 2, "зайвий"},
		{"empty", []string{"analyze", "--count=5", "--subject", "   "}, 2, "порожньою"},
		{"too long", []string{"summary", "--count=5", "--subject", strings.Repeat("а", 101)}, 2, "100"},
		{"escape", []string{"analyze", "--count=5", "--subject", "A\x1b[31m"}, 2, "керівні"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := &fakeSource{}
			var out, diag bytes.Buffer
			code := run(tc.args, &out, &diag, src)
			good, bad := out.String(), diag.String()
			if tc.code != 0 {
				good, bad = bad, good
			}
			if code != tc.code || src.calls != 0 || bad != "" || !strings.Contains(good, tc.part) {
				t.Errorf("want code %d, %q, no calls. Got %d, %q, %q, calls=%d",
					tc.code, tc.part, code, out.String(), diag.String(), src.calls)
			}
		})
	}
}

func TestInvalidCount(t *testing.T) {
	for _, n := range []string{"4", "101", "0", "-1", "abc", "5.5"} {
		t.Run(n, func(t *testing.T) {
			var out, diag bytes.Buffer
			src := &fakeSource{}
			code := run([]string{"analyze", "--count", n, "--subject=A"}, &out, &diag, src)
			if code != 2 || out.Len() != 0 || diag.Len() == 0 || src.calls != 0 {
				t.Errorf("want 2, stderr only, no calls. Got %d, %q, %q, calls=%d",
					code, out.String(), diag.String(), src.calls)
			}
		})
	}
}

func TestGeneratorFailures(t *testing.T) {
	for _, tc := range []struct {
		name    string
		values  []int
		err     error
		message string
	}{
		{"error", nil, errors.New("тестова помилка"), "Помилка генератора"},
		{"wrong count", []int{1, 2, 3, 4, 5, 6}, nil, "очікувалося 5"},
		{"bad value", []int{1, 2, 3, 4, -1}, nil, "Помилка даних"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var out, diag bytes.Buffer
			src := &fakeSource{values: tc.values, err: tc.err}
			code := run([]string{"analyze", "--count=5", "--subject=AIDA"}, &out, &diag, src)
			if code != 1 || out.Len() != 0 || !strings.Contains(diag.String(), tc.message) {
				t.Errorf("want 1 and %q in stderr only. Got %d, %q, %q",
					tc.message, code, out.String(), diag.String())
			}
		})
	}
}

func TestOutput(t *testing.T) {
	for _, cmd := range []string{"analyze", "summary"} {
		t.Run(cmd, func(t *testing.T) {
			var out, diag bytes.Buffer
			src := &fakeSource{values: []int{90000, 7, 90000, 7, 7}}
			args := []string{cmd, "--count", "5", "--subject", "  -The Band  ", "--no-color"}
			if cmd == "summary" {
				args = append(args, "--seed=0")
			}
			code := run(args, &out, &diag, src)
			if code != 0 || diag.Len() != 0 || src.calls != 1 || src.artist != "-The Band" || src.n != 5 {
				t.Fatalf("want success, one call with 5 and -The Band. Got %d %q %+v", code, diag.String(), src)
			}
			if cmd == "summary" && (src.seed == nil || *src.seed != 0) || cmd == "analyze" && src.seed != nil {
				t.Fatalf("unexpected seed for %s: %v", cmd, src.seed)
			}
			s := out.String()
			for _, want := range []string{"Сума: 180021", "Середнє: 36004.20", "Вище середнього: 2",
				"Низька 3\nСередня 2\nВисока 0\nДуже висока 0",
				"Значення 90000, частота 2\nЗначення 7, частота 3"} {
				if !strings.Contains(s, want) {
					t.Errorf("want %q in %q", want, s)
				}
			}
			if strings.Contains(s, "\x1b") || strings.Contains(s, "за періодами") != (cmd == "analyze") {
				t.Errorf("unexpected formatting for %s: %q", cmd, s)
			}
		})
	}
}

// Інтеграція з навчальним пакетом. Випадковий Generate тут не потрібний.
func TestSeed(t *testing.T) {
	src := musicSource{}
	a, b := int64(42), int64(43)
	read := func(seed int64) []int {
		t.Helper()
		values, err := src.Plays(20, "AIDA", &seed)
		if err != nil || len(values) != 20 {
			t.Fatalf("want 20 values, got %v, %v", values, err)
		}
		return values
	}
	x, y, z := read(a), read(a), read(b)
	if !slices.Equal(x, y) || slices.Equal(x, z) {
		t.Errorf("want equal samples only for 42 and 42. Got %v %v %v", x, y, z)
	}
	if _, err := src.Plays(5, "", &a); err == nil {
		t.Error("expected error for empty artist")
	}
}
