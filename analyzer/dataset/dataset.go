// Package dataset defines the portable, versioned input to the music analyzer.
package dataset

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/Artem13-web/music-plays-analyzer/analyzer"
)

const MaxBytes = 1 << 20

// Dataset stores observations, not computed statistics.
type Dataset struct {
	Schema   int    `json:"schema"`
	Variant  int    `json:"variant"`
	Artist   string `json:"artist"`
	Values   []int  `json:"values"`
	Unit     string `json:"unit"`
	Origin   string `json:"origin"`
	Acquired string `json:"acquired_at"`
	Seed     *int64 `json:"seed,omitempty"`
}

func New(artist string, values []int, seed *int64, now time.Time) Dataset {
	return Dataset{Schema: 1, Variant: 26, Artist: strings.TrimSpace(artist),
		Values: values, Unit: "plays", Origin: "generator",
		Acquired: now.UTC().Format(time.RFC3339), Seed: seed}
}

// Series is the common validation boundary for both sources.
func (d Dataset) Series() (analyzer.MusicSeries, error) {
	var empty analyzer.MusicSeries
	switch {
	case d.Schema != 1:
		return empty, errors.New("підтримується лише схема 1")
	case d.Variant != 26:
		return empty, errors.New("очікується варіант 26")
	case d.Unit != "plays":
		return empty, errors.New("одиниця вимірювання має бути plays")
	case d.Origin != "generator":
		return empty, errors.New("походження має бути generator")
	}
	if _, err := time.Parse(time.RFC3339, d.Acquired); err != nil {
		return empty, fmt.Errorf("acquired_at має містити час RFC 3339 із часовим поясом: %w", err)
	}
	return analyzer.NewMusicSeries(d.Artist, d.Values)
}

func Encode(d Dataset) ([]byte, error) {
	if _, err := d.Series(); err != nil {
		return nil, err
	}
	data, err := json.MarshalIndent(d, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(data, '\n'), nil
}

// Decode bounds the actual bytes read, even when the file size is unknown.
func Decode(r io.Reader) (Dataset, error) {
	var d Dataset
	data, err := io.ReadAll(io.LimitReader(r, MaxBytes+1))
	if err != nil {
		return d, err
	}
	if len(data) > MaxBytes {
		return d, errors.New("JSON перевищує 1 MiB")
	}
	if !utf8.Valid(data) {
		return d, errors.New("очікується UTF-8")
	}
	if err := checkObject(data); err != nil {
		return d, err
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&d); err != nil {
		return Dataset{}, fmt.Errorf("JSON: %w", err)
	}
	if _, err := d.Series(); err != nil {
		return Dataset{}, err
	}
	return d, nil
}

// encoding/json accepts duplicate keys, case variants and null for integers.
// Check the flat contract before decoding into ordinary Go fields.
func checkObject(data []byte) error {
	dec := json.NewDecoder(bytes.NewReader(data))
	tok, err := dec.Token()
	if err != nil || tok != json.Delim('{') {
		return errors.New("потрібен один JSON-об’єкт")
	}
	seen := make(map[string]bool)
	for dec.More() {
		key, err := dec.Token()
		if err != nil {
			return err
		}
		name, ok := key.(string)
		if !ok || seen[name] {
			return fmt.Errorf("некоректне або повторне поле %q", name)
		}
		seen[name] = true
		switch name {
		case "schema", "variant", "artist", "unit", "origin", "acquired_at", "seed", "values":
		default:
			return fmt.Errorf("невідоме поле %q", name)
		}
		var value any
		if err := dec.Decode(&value); err != nil {
			return err
		}
		if value == nil {
			return fmt.Errorf("поле %s не може бути null", name)
		}
		if name == "values" {
			items, ok := value.([]any)
			if !ok || len(items) < 5 || len(items) > 100 {
				return errors.New("values має містити від 5 до 100 чисел")
			}
			for _, v := range items {
				if v == nil {
					return errors.New("значення null у values")
				}
			}
		}
	}
	if _, err = dec.Token(); err != nil {
		return err
	}
	if err = dec.Decode(new(json.RawMessage)); err != io.EOF {
		return errors.New("зайві дані після JSON-об’єкта")
	}
	return nil
}
