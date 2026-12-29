package dataset

import (
	"bytes"
	"reflect"
	"strings"
	"testing"
	"time"
)

const example = `{"schema":1,"variant":26,"artist":"Лінія","values":[5,1,5,2,2],
"unit":"plays","origin":"generator","acquired_at":"2026-02-03T10:00:00+02:00"}`

func TestRoundTrip(t *testing.T) {
	zero := int64(0)
	for _, seed := range []*int64{nil, &zero} {
		d := New("Лінія", []int{90000, 7, 90000, 7, 7}, seed, time.Unix(100, 0))
		raw, err := Encode(d)
		if err != nil {
			t.Fatal(err)
		}
		if bytes.Contains(raw, []byte(`"seed"`)) != (seed != nil) {
			t.Fatalf("seed: %s", raw)
		}
		back, err := Decode(bytes.NewReader(raw))
		if err != nil || !reflect.DeepEqual(back, d) {
			t.Fatalf("want %+v, got %+v, %v", d, back, err)
		}
		a, _ := d.Series()
		b, _ := back.Series()
		x, err1 := a.Analyze()
		y, err2 := b.Analyze()
		if err1 != nil || err2 != nil || !reflect.DeepEqual(x, y) || y.Sum != 180021 || y.RepeatsMap != 3 {
			t.Errorf("statistics changed: %+v, %+v", x, y)
		}
	}
}

func TestDecode(t *testing.T) {
	change := func(a, b string) string { return strings.Replace(example, a, b, 1) }
	size := example + strings.Repeat(" ", MaxBytes-len(example))
	for _, tc := range []struct {
		name, body string
		ok         bool
	}{
		{"whitespace", example + " \n", true},
		{"exact limit", size, true}, {"over limit", size + " ", false},
		{"empty", "", false}, {"broken", "{", false}, {"second", example + "{}", false},
		{"trailing", example + " x", false}, {"array", "[]", false},
		{"unknown", change("{", `{"avg":4,`), false},
		{"duplicate", change("{", `{"schema":1,`), false},
		{"case", change("schema", "Schema"), false},
		{"schema", change("schema\":1", "schema\":2"), false},
		{"variant", change("26,", "25,"), false},
		{"missing", change(`"unit":"plays",`, ""), false},
		{"origin", change("generator", "offline"), false},
		{"time", change("10:00:00+02:00", "10:00:00"), false},
		{"date", change("02-03", "02-31"), false},
		{"blank", change("Лінія", "   "), false},
		{"long", change("Лінія", strings.Repeat("Ї", 101)), false},
		{"type", change("[5,", `["5",`), false},
		{"decimal", change("[5,", "[5.5,"), false},
		{"null", change("[5,", "[null,"), false},
		{"seed null", change("{", `{"seed":null,`), false},
		{"negative", change("[5,", "[-1,"), false},
		{"high", change("[5,", "[10000001,"), false},
		{"four", change("[5,", "["), false},
		{"hundred", change("[5,", "["+strings.Repeat("0,", 96)), true},
		{"hundred one", change("[5,", "["+strings.Repeat("0,", 97)), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d, err := Decode(strings.NewReader(tc.body))
			if (err == nil) != tc.ok {
				t.Fatalf("want success=%t, got %v", tc.ok, err)
			}
			if tc.ok && d.Acquired != "2026-02-03T10:00:00+02:00" {
				t.Fatal("time changed")
			}
		})
	}
}
