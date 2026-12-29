// Package report prepares a read-only view and an offline HTML document.
package report

import (
	"bytes"
	_ "embed"
	"fmt"
	"html/template"
	"strconv"
	"strings"
	"time"

	"github.com/Artem13-web/music-plays-analyzer/analyzer"
	"github.com/Artem13-web/music-plays-analyzer/analyzer/dataset"
)

//go:embed report.tmpl
var source string

type Period struct {
	Position int
	Plays    analyzer.PlayCount
	Category string
	Height   float64
}

type Category struct {
	Name, Range string
	Count       int
}

type View struct {
	Artist, Mode, Origin, Acquired, Created, Seed string
	Stats                                         analyzer.MusicStatistics
	Periods                                       []Period
	Categories                                    []Category
}

func New(d dataset.Dataset, s analyzer.MusicSeries, r analyzer.MusicStatistics,
	mode string, now time.Time) View {
	v := View{Artist: s.Artist(), Mode: mode, Origin: d.Origin, Acquired: d.Acquired,
		Created: now.UTC().Format(time.RFC3339), Seed: "не задано", Stats: r,
		Categories: []Category{
			{"Низька", "0–9 999", r.Low}, {"Середня", "10 000–199 999", r.Medium},
			{"Висока", "200 000–1 999 999", r.High}, {"Дуже висока", "2 000 000–10 000 000", r.VeryHigh},
		},
	}
	if d.Seed != nil {
		v.Seed = strconv.FormatInt(*d.Seed, 10)
	}
	for i, n := range s.Values() {
		var height float64
		if r.Max > 0 {
			height = 100 * float64(n) / float64(r.Max)
		}
		v.Periods = append(v.Periods, Period{i + 1, n, n.Category(), height})
	}
	return v
}

func number(n any) string {
	digits := fmt.Sprint(n)
	for i := len(digits) - 3; i > 0; i -= 3 {
		digits = digits[:i] + "\u00a0" + digits[i:]
	}
	return digits
}
func average(n float64) string {
	parts := strings.Split(fmt.Sprintf("%.2f", n), ".")
	return number(parts[0]) + "," + parts[1]
}

func Render(v View) ([]byte, error) { return render(source, v) }
func render(text string, v View) ([]byte, error) {
	t, err := template.New("music").Option("missingkey=error").Funcs(template.FuncMap{
		"num": number, "avg": average,
	}).Parse(text)
	if err != nil {
		return nil, err
	}
	var b bytes.Buffer
	if err = t.Execute(&b, v); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}
