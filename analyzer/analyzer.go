package analyzer

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

// PlayCount — кількість прослуховувань за період.
type PlayCount int

// Category визначає категорію популярності.
func (p PlayCount) Category() string {
	switch {
	case p < 0 || p > 10000000:
		return "Некоректне значення"
	case p < 10000:
		return "Низька"
	case p < 200000:
		return "Середня"
	case p < 2000000:
		return "Висока"
	default:
		return "Дуже висока"
	}
}

// Перевірка назви виконавця.
func ValidateArtist(artist string) error {
	artist = strings.TrimSpace(artist)

	if artist == "" {
		return fmt.Errorf("назва виконавця не може бути порожньою")
	}

	if !utf8.ValidString(artist) || strings.IndexFunc(artist, unicode.IsControl) >= 0 {
		return fmt.Errorf("назва має бути текстом UTF-8 і не може містити керівні символи")
	}

	if utf8.RuneCountInString(artist) > 100 {
		return fmt.Errorf("назва виконавця не повинна перевищувати 100 символів")
	}

	return nil
}

// Перевірка кількості періодів.
func ValidateCount(count int) error {
	if count < 5 || count > 100 {
		return fmt.Errorf("кількість періодів має бути від 5 до 100")
	}

	return nil
}

// Перевірка кількості прослуховувань.
func ValidateValues(values []int) error {
	if err := ValidateCount(len(values)); err != nil {
		return err
	}

	for _, v := range values {
		if v < 0 || v > 10000000 {
			return fmt.Errorf("кількість прослуховувань має бути від 0 до 10000000")
		}
	}

	return nil
}

// MusicSeries зберігає дані виконавця.
type MusicSeries struct {
	artist string
	values []PlayCount
}

// Duplicate зберігає інформацію про повторення.
type Duplicate struct {
	Value PlayCount
	Count int
}

// MusicStatistics зберігає результати аналізу.
type MusicStatistics struct {
	Count       int
	Sum         int
	Min         PlayCount
	Max         PlayCount
	Average     float64
	AboveAvg    int
	Low         int
	Medium      int
	High        int
	VeryHigh    int
	RepeatsLoop int
	RepeatsMap  int
	Duplicates  []Duplicate
}

// NewMusicSeries створює перевірений набір даних.
func NewMusicSeries(artist string, values []int) (MusicSeries, error) {
	artist = strings.TrimSpace(artist)

	if err := ValidateArtist(artist); err != nil {
		return MusicSeries{}, err
	}

	if err := ValidateValues(values); err != nil {
		return MusicSeries{}, err
	}

	// Створюємо незалежну копію зрізу.
	copied := make([]PlayCount, len(values))

	for i, v := range values {
		copied[i] = PlayCount(v)
	}

	return MusicSeries{
		artist: artist,
		values: copied,
	}, nil
}

// Artist повертає назву виконавця.
func (m MusicSeries) Artist() string {
	return m.artist
}

// Values повертає копію зрізу прослуховувань.
func (m MusicSeries) Values() []PlayCount {
	result := make([]PlayCount, len(m.values))
	copy(result, m.values)
	return result
}

// Пошук повторів вкладеними циклами.
func countRepeatsLoop(values []PlayCount) int {
	repeats := 0

	for i := 0; i < len(values); i++ {
		for j := 0; j < i; j++ {
			if values[i] == values[j] {
				repeats++
				break
			}
		}
	}

	return repeats
}

// Пошук повторів за допомогою map.
func countRepeatsMap(values []PlayCount) (int, []Duplicate) {
	frequency := make(map[PlayCount]int)
	repeats := 0
	var duplicates []Duplicate

	for _, v := range values {
		if frequency[v] > 0 {
			repeats++
		}
		frequency[v]++
	}

	// Зберігаємо порядок першої появи значень.
	for _, v := range values {
		if frequency[v] > 1 {
			duplicates = append(duplicates, Duplicate{
				Value: v,
				Count: frequency[v],
			})

			delete(frequency, v)
		}
	}

	return repeats, duplicates
}

// Analyze обчислює статистику прослуховувань.
func (m MusicSeries) Analyze() (MusicStatistics, error) {
	if err := ValidateCount(len(m.values)); err != nil {
		return MusicStatistics{}, err
	}

	result := MusicStatistics{
		Count: len(m.values),
		Min:   m.values[0],
		Max:   m.values[0],
	}

	// Обчислення суми, мінімуму та максимуму.
	for _, v := range m.values {
		result.Sum += int(v)

		if v < result.Min {
			result.Min = v
		}

		if v > result.Max {
			result.Max = v
		}

		// Розподіл за категоріями.
		switch v.Category() {
		case "Низька":
			result.Low++
		case "Середня":
			result.Medium++
		case "Висока":
			result.High++
		case "Дуже висока":
			result.VeryHigh++
		}
	}

	// Обчислення середнього значення.
	result.Average = float64(result.Sum) / float64(result.Count)

	// Кількість періодів вище середнього.
	for _, v := range m.values {
		if float64(v) > result.Average {
			result.AboveAvg++
		}
	}

	// Пошук повторів двома способами.
	result.RepeatsLoop = countRepeatsLoop(m.values)

	result.RepeatsMap, result.Duplicates =
		countRepeatsMap(m.values)

	return result, nil
}
