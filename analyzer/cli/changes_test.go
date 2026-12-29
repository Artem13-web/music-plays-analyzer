package cli

import (
	"encoding/json"
	"errors"
	"os"
	"reflect"
	"testing"
	"time"

	"github.com/Artem13-web/music-plays-analyzer/analyzer/dataset"
	"github.com/Artem13-web/music-plays-analyzer/analyzer/report"
)

func writeSample(t *testing.T) {
	t.Helper()
	d := dataset.New("Лінія", []int{1000, 1500, 1500, 900, 2000}, nil, time.Unix(100, 0))
	raw, err := dataset.Encode(d)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile("sample.json", raw, 0600); err != nil {
		t.Fatal(err)
	}
}

func TestOfflineChangesReport(t *testing.T) {
	t.Chdir(t.TempDir())
	writeSample(t)
	src := &fakeSource{}
	check(t, src, report.Render, 0, "--mode=offline", "--input=sample.json",
		"--changes-report", "my changes.json", "--report=page.html")
	if src.calls != 0 {
		t.Fatal("offline called generator")
	}
	raw, err := os.ReadFile("my changes.json")
	if err != nil {
		t.Fatal(err)
	}
	const expected = `{
		"artist":"Лінія",
		"periods":[
			{"period":2,"plays":1500,"change":500},
			{"period":3,"plays":1500,"change":0},
			{"period":4,"plays":900,"change":-600},
			{"period":5,"plays":2000,"change":1100}
		]
	}`
	var got, want any
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(expected), &want); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("want %s, got %s", expected, raw)
	}
}

func TestChangesReportFailures(t *testing.T) {
	t.Chdir(t.TempDir())
	writeSample(t)
	if err := os.WriteFile("bad.json", []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	src := &fakeSource{}
	check(t, src, report.Render, 1, "--mode=offline", "--input=bad.json", "--changes-report=out.json")
	if _, err := os.Stat("out.json"); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected no report after invalid input, stat error: %v", err)
	}

	const original = "original contents\n"
	if err := os.WriteFile("out.json", []byte(original), 0600); err != nil {
		t.Fatal(err)
	}
	for _, input := range []string{"bad.json", "sample.json"} {
		check(t, src, report.Render, 1, "--mode=offline", "--input", input, "--changes-report=out.json")
		if data, err := os.ReadFile("out.json"); err != nil || string(data) != original {
			t.Fatalf("report changed for %s: %q, %v", input, data, err)
		}
	}
}

func TestChangesReportFlags(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, args := range [][]string{
		{"--subject=A", "--count=5", "--changes-report=out.json"},
		{"--mode=offline", "--changes-report"},
		{"--mode=offline", "--changes-report= "},
		{"--mode=offline", "--changes-report=x", "--changes-report=y"},
		{"--mode=offline", "--changes-report=x", "--report=./x"},
	} {
		check(t, &fakeSource{}, report.Render, 2, args...)
	}
}
