package cli

import (
	"bytes"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/Artem13-web/music-plays-analyzer/analyzer/report"
)

func check(t *testing.T, src *fakeSource, render renderer, want int, args ...string) string {
	t.Helper()
	var out, diag bytes.Buffer
	now := func() time.Time { return time.Unix(100, 0) }
	got := execute(append([]string{"analyze", "--no-color"}, args...), &out, &diag, src, now, render)
	if got != want || (got == 0) != (out.Len() > 0) || (got != 0) != (diag.Len() > 0) {
		t.Fatalf("%q: want %d, got %d, out=%q, err=%q", args, want, got, out.String(), diag.String())
	}
	return out.String() + diag.String()
}

func TestTwoSources(t *testing.T) {
	t.Chdir(t.TempDir())
	src := &fakeSource{values: []int{90000, 7, 90000, 7, 7}}
	online := check(t, src, report.Render, 0, "--count=5", "--subject=Лінія", "--seed=0",
		"--save=dataset.json", "--report=online report.html")
	if src.calls != 1 {
		t.Fatal("expected one online call")
	}
	for _, name := range []string{"", "dataset.json"} {
		args := []string{"--mode=offline"}
		if name != "" {
			args = append(args, "--input", name, "--report=offline.html")
		}
		if got := check(t, src, report.Render, 0, args...); got != online {
			t.Fatalf("want %s, got %s", online, got)
		}
	}
	for _, file := range []string{"online report.html", "offline.html"} {
		b, err := os.ReadFile(file)
		if err != nil || !bytes.Contains(b, []byte("180\u00a0021")) {
			t.Errorf("%s: missing sum, %v", file, err)
		}
	}
	before, err := os.ReadFile("dataset.json")
	if err != nil {
		t.Fatal(err)
	}
	for _, target := range []string{"dataset.json", "offline.html"} {
		check(t, src, report.Render, 1, "--mode=offline", "--report", target)
	}
	after, err := os.ReadFile("dataset.json")
	if err != nil || !bytes.Equal(before, after) {
		t.Fatal("input file changed")
	}
	if err := os.WriteFile("bad.json", []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, input := range []string{"absent", ".", "bad.json"} {
		check(t, src, report.Render, 1, "--mode=offline", "--input", input)
	}
	if src.calls != 1 {
		t.Fatal("offline called generator")
	}
}

func TestModeFlags(t *testing.T) {
	t.Chdir(t.TempDir())
	src := &fakeSource{}
	for _, args := range [][]string{
		{"--count=5", "--subject=A", "--input=dataset.json"},
		{"--mode=offline", "--count=0"}, {"--mode=offline", "--subject="},
		{"--mode=offline", "--seed=0"}, {"--mode=offline", "--save=x.json"},
		{"--mode=offline", "--input="}, {"--mode=offline", "--report=   "},
		{"--count=5", "--subject=A", "--save="}, {"--mode=weird"},
		{"--count=5", "--subject=A", "--save=x", "--report=./x"},
		{"--mode=offline", "--mode=offline"}, {"--mode=offline", "extra"},
	} {
		check(t, src, report.Render, 2, args...)
	}
	files, err := os.ReadDir(".")
	if err != nil || len(files) != 0 || src.calls != 0 {
		t.Fatalf("unexpected side effects: %v, %v", files, err)
	}
}

func TestOutputFailures(t *testing.T) {
	t.Chdir(t.TempDir())
	src := &fakeSource{values: []int{1, 2, 3, 4, 5}}
	args := []string{"--mode=online", "--count=5", "--subject=Лінія", "--save=data.json"}
	fail := func(report.View) ([]byte, error) { return nil, errors.New("broken template") }
	check(t, src, fail, 1, append(args, "--report=broken.html")...)
	if files, err := os.ReadDir("."); err != nil || len(files) != 0 {
		t.Fatal("file created before rendering")
	}
	msg := check(t, src, report.Render, 1, append(args, "--report=missing/out.html")...)
	if !strings.Contains(msg, "уже збережено") || !strings.Contains(msg, "data.json") {
		t.Fatal(msg)
	}
	before, err := os.ReadFile("data.json")
	if err != nil {
		t.Fatal(err)
	}
	check(t, src, report.Render, 1, append(args, "--report=other.html")...)
	after, err := os.ReadFile("data.json")
	if err != nil || !bytes.Equal(before, after) {
		t.Fatal("JSON overwritten")
	}
	if _, err = os.Stat("other.html"); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("unexpected HTML")
	}
}
