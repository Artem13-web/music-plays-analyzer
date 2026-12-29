// Package cli handles command-line arguments and displays music statistics.
package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/Artem13-web/music-plays-analyzer/analyzer"
	"github.com/compilyator/VNTU_GoLang/labs/Lab2Data/musicplays"
)

const version = "0.3.0"
const help = `Music Plays Analyzer • Варіант 26. Музична популярність
  analyze --count N --subject "Виконавець" [--seed S] [--min-plays N] [--no-color]
  summary --count N --subject "Виконавець" [--seed S] [--no-color]
  help | analyze -h | version

analyze показує періоди, summary — лише підсумки.
--min-plays мінімум прослуховувань у списку analyze (ціле число від 0 до 10000000)
            Статистика завжди охоплює всі періоди.
--count     кількість періодів від 5 до 100 включно
--subject   назва виконавця від 1 до 100 символів
--seed      ціле число для відтворення даних (зокрема 0)
--no-color  вимкнути кольори

Приклад запуску
go run . -- analyze --count 5 --subject "The Beatles" --seed 42`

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
	values, err := src.Plays(opt.count, opt.artist, opt.seed)
	if err != nil {
		fmt.Fprintln(diag, "Помилка генератора:", err)
		return 1
	}
	if len(values) != opt.count {
		fmt.Fprintf(diag, "Генератор повернув %d значень, очікувалося %d\n", len(values), opt.count)
		return 1
	}
	series, err := analyzer.NewMusicSeries(opt.artist, values)
	if err != nil {
		fmt.Fprintln(diag, "Помилка даних:", err)
		return 1
	}
	result, err := series.Analyze()
	if err != nil {
		fmt.Fprintln(diag, "Помилка аналізу:", err)
		return 1
	}
	printResults(out, series, result, cmd == "summary", opt)
	return 0
}

type options struct {
	minPlays analyzer.PlayCount
	count    int
	artist   string
	seed     *int64
	noColor  bool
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
	if cmd == "analyze" {
		fs.Func("min-plays", "мінімум прослуховувань", once("min-plays", func(s string) error {
			n, err := strconv.Atoi(s)
			if err != nil || n < 0 || n > 10_000_000 {
				return errors.New("потрібне ціле число від 0 до 10000000")
			}
			opt.minPlays = analyzer.PlayCount(n)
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

func printResults(out io.Writer, s analyzer.MusicSeries, r analyzer.MusicStatistics, short bool, opt options) {
	colors := map[string]string{
		"Низька": "\x1b[31m", "Середня": "\x1b[33m",
		"Висока": "\x1b[36m", "Дуже висока": "\x1b[32m",
	}
	label := func(name string) string {
		if opt.noColor {
			return name
		}
		return colors[name] + name + "\x1b[0m"
	}
	fmt.Fprintln(out, "Музична популярність. Варіант 26")
	fmt.Fprintln(out, "Виконавець:", s.Artist())
	fmt.Fprintln(out, "Кількість періодів:", r.Count)
	if !short {
		values := s.Values()
		if opt.minPlays == 0 {
			fmt.Fprintln(out, "Прослуховування за періодами:", values)
		} else {
			fmt.Fprintf(out, "Прослуховування за періодами (від %d):\n", opt.minPlays)
		}
		for i, v := range values {
			if v < opt.minPlays {
				continue
			}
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
