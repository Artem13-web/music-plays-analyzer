package report

import (
	"html"
	"strings"
	"testing"
	"time"

	"github.com/Artem13-web/music-plays-analyzer/analyzer/dataset"
)

func sample(t *testing.T, name string, values []int) View {
	t.Helper()
	d := dataset.New(name, values, nil, time.Unix(100, 0))
	s, err := d.Series()
	if err != nil {
		t.Fatal(err)
	}
	r, err := s.Analyze()
	if err != nil {
		t.Fatal(err)
	}
	return New(d, s, r, "offline", time.Unix(200, 0))
}

func TestSafeReport(t *testing.T) {
	for _, name := range []string{
		`<b>Тест</b> & "дані"`,
		`<script>document.title='НЕБЕЗПЕЧНО'</script>`,
		strings.Repeat("ї", 100),
	} {
		v := sample(t, name, []int{0, 1, 2, 3, 4})
		b, err := Render(v)
		if err != nil {
			t.Fatal(err)
		}
		page := string(b)
		for _, part := range []string{`lang="uk"`, `charset="utf-8"`,
			"<title>Музична популярність · Варіант 26</title>",
			"<h1>" + html.EscapeString(name) + "</h1>", "Повторів немає", "Дуже висока",
			"1970-01-01T00:01:40Z", "1970-01-01T00:03:20Z", "2,00", "offline", "generator"} {
			if !strings.Contains(page, part) {
				t.Errorf("missing %s", part)
			}
		}
		if strings.Contains(page, "<script") || strings.Contains(page, "<b>Тест") ||
			strings.Contains(page, "ZgotmplZ") || strings.Count(page, "</small></td><td>0</td>") != 3 {
			t.Error("unsafe HTML or missing zero categories")
		}
	}
}

func TestReportOrder(t *testing.T) {
	b, err := Render(sample(t, "Тест", []int{90000, 7, 90000, 7, 7}))
	if err != nil {
		t.Fatal(err)
	}
	text := string(b)
	a := strings.Index(text, "<td>90\u00a0000</td><td>2</td>")
	z := strings.Index(text, "<td>7</td><td>3</td>")
	if a < 0 || z <= a || !strings.Contains(text, "36\u00a0004,20") {
		t.Error("frequency order or average")
	}
}

func TestTemplateFailures(t *testing.T) {
	for _, tmpl := range []string{"{{", "prefix {{.Missing}}"} {
		b, err := render(tmpl, View{})
		if err == nil || len(b) > 0 {
			t.Fatalf("expected failure without bytes, got %q %v", b, err)
		}
	}
}
