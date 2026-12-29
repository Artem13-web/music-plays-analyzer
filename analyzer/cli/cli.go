// Package cli handles command-line arguments and displays music statistics.
package cli

import (
	"errors"
	"flag"
	"fmt"
	"github.com/Artem13-web/music-plays-analyzer/analyzer/dataset"
	"github.com/Artem13-web/music-plays-analyzer/analyzer/report"
	"github.com/Artem13-web/music-plays-analyzer/analyzer/storage"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/Artem13-web/music-plays-analyzer/analyzer"
	"github.com/compilyator/VNTU_GoLang/labs/Lab2Data/musicplays"
)

const version = "0.4.0"
const help = `Music Plays Analyzer • Варіант 26. Музична популярність
  analyze [--mode online] --count N --subject "Виконавець" [--seed S] [--save PATH]
  analyze --mode offline [--input PATH] [--changes-report PATH]
  help | analyze -h | version

online (типово) генерує 5–100 значень. Назва має містити 1–100 символів.
--seed фіксує вибірку, зокрема для числа 0. --save створює JSON.
offline читає JSON з --input або dataset.json у поточному каталозі.
--changes-report PATH зберігає JSON зі змінами відносно попереднього періоду (лише offline).
В offline заборонено --count, --subject, --seed і --save. В online заборонено --input.
Для обох режимів: --report PATH створює HTML, --no-color вимикає кольори.
Файли не перезаписуються. Вказуйте нові різні імена й наявні каталоги.
Команда summary приймає ті самі прапорці й скорочує консольний вивід.

go run . -- analyze --count 12 --subject "Лінія Сходу" --seed 42 --save sample.json
go run . -- analyze --mode offline --input sample.json --changes-report changes.json --report new.html`

// nil означає, що користувач пропустив --seed.
type source interface {
	Plays(count int, artist string, seed *int64) ([]int, error)
}

type musicSource struct{}

func (musicSource) Plays(n int, artist string, seed *int64) ([]int, error) {
	if seed == nil {
		return musicplays.Generate(n, artist)
	}
	return musicplays.GenerateWithSeed(n, artist, *seed)
}

// Run executes the selected command and returns the process exit code.
func Run(args []string, out, diag io.Writer) int {
	return run(args, out, diag, musicSource{})
}

func run(args []string, out, diag io.Writer, src source) int {
	return execute(args, out, diag, src, time.Now, report.Render)
}

type renderer func(report.View) ([]byte, error)

func execute(args []string, out, diag io.Writer, src source, now func() time.Time, render renderer) int {
	if len(args) > 0 && args[0] == "--" {
		args = args[1:]
	}
	if len(args) == 0 {
		fmt.Fprintln(diag, "Вкажіть команду. Для довідки виконайте help.")
		return 2
	}
	cmd, rest := args[0], args[1:]
	switch cmd {
	case "help", "version":
		if len(rest) > 0 {
			fmt.Fprintln(diag, "Зайві аргументи для", cmd)
			return 2
		}
		if cmd == "version" {
			fmt.Fprintln(out, "Music Plays Analyzer", version)
		} else {
			fmt.Fprintln(out, help)
		}
		return 0
	case "analyze", "summary":
		if len(rest) == 1 && (rest[0] == "-h" || rest[0] == "--help") {
			fmt.Fprintln(out, help)
			return 0
		}
	default:
		fmt.Fprintf(diag, "Невідома команда %q. Доступні команди наведено в help.\n", cmd)
		return 2
	}

	opt, err := parseOptions(cmd, rest)
	if err != nil {
		fmt.Fprintln(diag, "Помилка аргументів:", err)
		return 2
	}
	data, err := obtain(opt, src, now)
	if err != nil {
		fmt.Fprintln(diag, err)
		return 1
	}
	series, err := data.Series()
	if err != nil {
		fmt.Fprintln(diag, "Помилка даних:", err)
		return 1
	}
	result, err := series.Analyze()
	if err != nil {
		fmt.Fprintln(diag, "Помилка аналізу:", err)
		return 1
	}
	if err := export(opt, data, series, result, now, render); err != nil {
		fmt.Fprintln(diag, err)
		return 1
	}
	printResults(out, series, result, cmd == "summary", opt.noColor)
	return 0
}

func obtain(o options, src source, now func() time.Time) (dataset.Dataset, error) {
	if o.mode == "offline" {
		return storage.Load(o.input)
	}
	values, err := src.Plays(o.count, o.artist, o.seed)
	if err != nil {
		return dataset.Dataset{}, fmt.Errorf("Помилка генератора: %w", err)
	}
	if len(values) != o.count {
		return dataset.Dataset{}, fmt.Errorf("Генератор повернув %d значень, очікувалося %d",
			len(values), o.count)
	}
	return dataset.New(o.artist, values, o.seed, now()), nil
}

// Prepare both documents before creating either file. JSON is written first.
func export(o options, d dataset.Dataset, s analyzer.MusicSeries, r analyzer.MusicStatistics,
	now func() time.Time, render renderer) error {
	_, jsonPath := o.jsonOutput()
	var raw, page []byte
	var err error
	if o.save != "" {
		raw, err = dataset.Encode(d)
	} else if o.changes != "" {
		raw, err = encodeChanges(s)
	}
	if err != nil {
		return fmt.Errorf("формування JSON: %w", err)
	}
	if o.report != "" {
		page, err = render(report.New(d, s, r, o.mode, now()))
		if err != nil {
			return fmt.Errorf("формування HTML для %q: %w", o.report, err)
		}
	}
	if jsonPath != "" {
		if err = storage.WriteNew(jsonPath, raw); err != nil {
			return fmt.Errorf("збереження JSON: %w", err)
		}
	}
	if o.report != "" {
		if err = storage.WriteNew(o.report, page); err != nil {
			if jsonPath != "" {
				return fmt.Errorf("JSON уже збережено у %q, запис HTML не вдався: %w", jsonPath, err)
			}
			return fmt.Errorf("запис HTML: %w", err)
		}
	}
	return nil
}

type options struct {
	mode, input, save, report, changes string

	count   int
	artist  string
	seed    *int64
	noColor bool
}

func (o options) jsonOutput() (flagName, path string) {
	if o.mode == "offline" {
		return "changes-report", o.changes
	}
	return "save", o.save
}

func parseOptions(cmd string, args []string) (options, error) {
	var opt options
	fs := flag.NewFlagSet(cmd, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	// Розбираємо числа у десятковій системі й відхиляємо повторні прапорці.
	seen := make(map[string]bool)
	once := func(name string, set func(string) error) func(string) error {
		return func(s string) error {
			if seen[name] {
				return fmt.Errorf("прапорець --%s задано двічі", name)
			}
			seen[name] = true
			return set(s)
		}
	}
	opt.mode = "online"
	opt.input = "dataset.json"
	for name, dest := range map[string]*string{
		"mode": &opt.mode, "input": &opt.input,
		"report": &opt.report, "save": &opt.save,
		"changes-report": &opt.changes,
	} {
		fs.Func(name, "режим або шлях", once(name, func(s string) error {
			if strings.TrimSpace(s) == "" {
				return fmt.Errorf("--%s не може бути порожнім", name)
			}
			*dest = s
			return nil
		}))
	}
	fs.Func("count", "кількість періодів", once("count", func(s string) error {
		n, err := strconv.Atoi(s)
		if err != nil {
			return errors.New("потрібне ціле число від 5 до 100")
		}
		opt.count = n
		return nil
	}))
	fs.Func("subject", "виконавець", once("subject", func(s string) error {
		opt.artist = strings.TrimSpace(s)
		return nil
	}))
	fs.Func("seed", "початкове число", once("seed", func(s string) error {
		n, err := strconv.ParseInt(s, 10, 64)
		if err != nil {
			return errors.New("потрібне ціле число int64")
		}
		opt.seed = &n
		return nil
	}))
	fs.BoolFunc("no-color", "вимкнути кольори", once("no-color", func(s string) error {
		b, err := strconv.ParseBool(s)
		opt.noColor = b
		return err
	}))
	if err := fs.Parse(args); err != nil {
		return opt, err
	}
	if fs.NArg() != 0 {
		return opt, fmt.Errorf("зайвий аргумент %q", fs.Arg(0))
	}
	switch opt.mode {
	case "offline":
		for _, name := range []string{"count", "subject", "seed", "save"} {
			if seen[name] {
				return opt, fmt.Errorf("--%s заборонено в offline", name)
			}
		}
	case "online":
		for _, name := range []string{"input", "changes-report"} {
			if seen[name] {
				return opt, fmt.Errorf("--%s заборонено в online", name)
			}
		}
	default:
		return opt, fmt.Errorf("невідомий режим %q", opt.mode)
	}
	jsonFlag, jsonPath := opt.jsonOutput()
	if jsonPath != "" && seen["report"] {
		same, err := storage.SamePath(jsonPath, opt.report)
		if err != nil {
			return opt, err
		}
		if same {
			return opt, fmt.Errorf("--%s і --report потребують різних шляхів", jsonFlag)
		}
	}
	if opt.mode == "offline" {
		return opt, nil
	}
	for _, name := range []string{"count", "subject"} {
		if !seen[name] {
			return opt, fmt.Errorf("не вказано --%s", name)
		}
	}
	if err := analyzer.ValidateCount(opt.count); err != nil {
		return opt, err
	}
	return opt, analyzer.ValidateArtist(opt.artist)
}

func printResults(out io.Writer, s analyzer.MusicSeries, r analyzer.MusicStatistics,
	short, noColor bool) {
	colors := map[string]string{
		"Низька": "\x1b[31m", "Середня": "\x1b[33m",
		"Висока": "\x1b[36m", "Дуже висока": "\x1b[32m",
	}
	label := func(name string) string {
		if noColor {
			return name
		}
		return colors[name] + name + "\x1b[0m"
	}
	fmt.Fprintln(out, "Музична популярність. Варіант 26")
	fmt.Fprintln(out, "Виконавець:", s.Artist())
	fmt.Fprintln(out, "Кількість періодів:", r.Count)
	if !short {
		values := s.Values()
		fmt.Fprintln(out, "Прослуховування за періодами:", values)
		for i, v := range values {
			fmt.Fprintf(out, "%3d. %8d — %s\n", i+1, v, label(v.Category()))
		}
	}
	fmt.Fprintln(out, "\nСтатистика прослуховувань")
	fmt.Fprintln(out, "Сума:", r.Sum)
	fmt.Fprintln(out, "Мінімум:", r.Min)
	fmt.Fprintln(out, "Максимум:", r.Max)
	fmt.Fprintf(out, "Середнє: %.2f\n", r.Average)
	fmt.Fprintln(out, "Вище середнього:", r.AboveAvg)
	fmt.Fprintln(out, "\nКількість періодів за категоріями")
	fmt.Fprintln(out, label("Низька"), r.Low)
	fmt.Fprintln(out, label("Середня"), r.Medium)
	fmt.Fprintln(out, label("Висока"), r.High)
	fmt.Fprintln(out, label("Дуже висока"), r.VeryHigh)
	fmt.Fprintln(out, "\nПовторні входження")
	fmt.Fprintln(out, "Вкладені цикли:", r.RepeatsLoop)
	fmt.Fprintln(out, "За допомогою map:", r.RepeatsMap)
	if len(r.Duplicates) == 0 {
		fmt.Fprintln(out, "Повторів немає")
	}
	for _, d := range r.Duplicates {
		fmt.Fprintf(out, "Значення %d, частота %d\n", d.Value, d.Count)
	}
}
