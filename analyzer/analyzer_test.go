package analyzer

import (
	"reflect"
	"strings"
	"testing"
)

// Очікувані значення обчислено вручну без генератора.
func TestAnalyze(t *testing.T) {
	cases := []struct {
		name   string
		values []int
		want   MusicStatistics
	}{
		{
			name:   "category boundaries",
			values: []int{0, 9999, 10000, 199999, 200000, 1999999, 2000000, 10000000},
			want: MusicStatistics{
				Count: 8, Sum: 14419997, Min: 0, Max: 10000000,
				Average: 1802499.625, AboveAvg: 3,
				Low: 2, Medium: 2, High: 2, VeryHigh: 2,
			},
		},
		{
			name:   "first occurrence order",
			values: []int{90000, 7, 90000, 7, 7},
			want: MusicStatistics{
				Count: 5, Sum: 180021, Min: 7, Max: 90000,
				Average: 36004.2, AboveAvg: 2, Low: 3, Medium: 2,
				RepeatsLoop: 3, RepeatsMap: 3,
				Duplicates: []Duplicate{{Value: 90000, Count: 2}, {Value: 7, Count: 3}},
			},
		},
		{
			name:   "all equal",
			values: []int{200000, 200000, 200000, 200000, 200000},
			want: MusicStatistics{
				Count: 5, Sum: 1000000, Min: 200000, Max: 200000,
				Average: 200000, High: 5, RepeatsLoop: 4, RepeatsMap: 4,
				Duplicates: []Duplicate{{Value: 200000, Count: 5}},
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			series, err := NewMusicSeries("AIDA", tc.values)
			if err != nil {
				t.Fatal(err)
			}
			got, err := series.Analyze()
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("отримано %+v, очікувалось %+v", got, tc.want)
			}
		})
	}
}

func TestCategory(t *testing.T) {
	for _, tc := range []struct {
		value PlayCount
		want  string
	}{
		{0, "Низька"}, {9999, "Низька"},
		{10000, "Середня"}, {199999, "Середня"},
		{200000, "Висока"}, {1999999, "Висока"},
		{2000000, "Дуже висока"}, {10000000, "Дуже висока"},
	} {
		if got := tc.value.Category(); got != tc.want {
			t.Errorf("%d: отримано %q, очікувалось %q", tc.value, got, tc.want)
		}
	}
}

func TestNewMusicSeries(t *testing.T) {
	for _, tc := range []struct {
		name, artist string
		values       []int
		wantErr      bool
	}{
		{"empty", "AIDA", nil, true},
		{"too few", "AIDA", make([]int, 4), true},
		{"too many", "AIDA", make([]int, 101), true},
		{"negative", "AIDA", []int{1, 2, 3, 4, -1}, true},
		{"too high", "AIDA", []int{10000001, 2, 3, 4, 5}, true},
		{"blank artist", "   ", make([]int, 5), true},
		{"long artist", strings.Repeat("а", 101), make([]int, 5), true},
		{"upper limits", strings.Repeat("а", 100), make([]int, 100), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := NewMusicSeries(tc.artist, tc.values)
			if (err != nil) != tc.wantErr {
				t.Errorf("помилка: %v, очікувалась помилка: %t", err, tc.wantErr)
			}
		})
	}
}

func TestSeriesCopies(t *testing.T) {
	input := []int{1, 2, 3, 4, 5}
	s, err := NewMusicSeries("  AIDA  ", input)
	if err != nil {
		t.Fatal(err)
	}
	input[0] = 50
	s.Values()[1] = 60
	if got := s.Values(); !reflect.DeepEqual(got, []PlayCount{1, 2, 3, 4, 5}) {
		t.Errorf("отримано %v, очікувалось [1 2 3 4 5]", got)
	}
	if s.Artist() != "AIDA" {
		t.Errorf("отримано %q, очікувалось AIDA", s.Artist())
	}
}
