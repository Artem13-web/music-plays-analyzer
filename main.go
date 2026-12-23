package main

import (
	"fmt"

	"github.com/compilyator/VNTU_GoLang/labs/Lab2Data/musicplays"
)

func main() {
	// Кольори для виведення в терміналі.
	green := "\x1b[32m"
	blue := "\x1b[36m"
	yellow := "\x1b[33m"
	red := "\x1b[31m"
	reset := "\x1b[0m"

	fmt.Println("Лабораторна робота № 2. Варіант 26. Музична популярність")

	// Вводимо кількість значень.
	var count int
	fmt.Print("\nВведіть кількість значень (від 5 до 100): ")
	_, err := fmt.Scanln(&count)

	if err != nil {
		fmt.Println("Помилка: введіть ціле число.")
		return
	}

	if count < 5 || count > 100 {
		fmt.Println("Помилка: кількість значень має бути від 5 до 100.")
		return
	}

	// Читаємо назву виконавця до натискання Enter.
	var artist string
	hasName := false

	fmt.Print("Введіть назву виконавця: ")
	for {
		var symbol rune
		_, err := fmt.Scanf("%c", &symbol)

		if err != nil || symbol == '\n' {
			break
		}
		if symbol == '\r' {
			continue
		}

		artist += string(symbol)
		if symbol != ' ' && symbol != '\t' {
			hasName = true
		}
	}

	if !hasName {
		fmt.Println("Помилка: назва виконавця не може бути порожньою.")
		return
	}

	// Отримуємо кількість прослуховувань за кожен період.
	values, err := musicplays.Generate(count, artist)
	if err != nil {
		fmt.Println("Помилка генератора:", err)
		return
	}

	if len(values) != count {
		fmt.Println("Помилка: отримано неправильну кількість значень.")
		return
	}

	for _, v := range values {
		if v < 0 || v > 10000000 {
			fmt.Println("Помилка: кількість прослуховувань має бути від 0 до 10000000.")
			return
		}
	}

	fmt.Println("\nВиконавець:", artist)
	fmt.Println("Кількість періодів:", count)
	fmt.Println("Отримані значення (прослуховування):", values)

	fmt.Println("\nКатегорії популярності")
	fmt.Println(red + "Низька: 0–9999" + reset)
	fmt.Println(yellow + "Середня: 10000–199999" + reset)
	fmt.Println(blue + "Висока: 200000–1999999" + reset)
	fmt.Println(green + "Дуже висока: 2000000–10000000" + reset)

	// Знаходимо мінімум, максимум і суму.
	min := values[0]
	max := values[0]
	sum := 0

	for _, v := range values {
		if v < min {
			min = v
		}
		if v > max {
			max = v
		}
		sum += v
	}

	avg := float64(sum) / float64(len(values))
	aboveAvg := 0
	for _, v := range values {
		if float64(v) > avg {
			aboveAvg++
		}
	}

	// Визначаємо категорію кожного значення.
	low := 0
	medium := 0
	high := 0
	veryHigh := 0

	fmt.Println("\nРезультат кожного періоду")
	for i, v := range values {
		if v < 10000 {
			low++
			fmt.Printf("%d. %s%d — Низька%s\n", i+1, red, v, reset)
		} else if v < 200000 {
			medium++
			fmt.Printf("%d. %s%d — Середня%s\n", i+1, yellow, v, reset)
		} else if v < 2000000 {
			high++
			fmt.Printf("%d. %s%d — Висока%s\n", i+1, blue, v, reset)
		} else {
			veryHigh++
			fmt.Printf("%d. %s%d — Дуже висока%s\n", i+1, green, v, reset)
		}
	}

	fmt.Println("\nЗагальна кількість прослуховувань:", sum)
	fmt.Println("Найменша кількість за період:", min)
	fmt.Println("Найбільша кількість за період:", max)
	fmt.Printf("Середня кількість за період: %.2f\n", avg)
	fmt.Println("Кількість періодів, більших за середнє:", aboveAvg)

	fmt.Println("\nКількість періодів за категоріями")
	fmt.Printf("%sНизька: %d%s\n", red, low, reset)
	fmt.Printf("%sСередня: %d%s\n", yellow, medium, reset)
	fmt.Printf("%sВисока: %d%s\n", blue, high, reset)
	fmt.Printf("%sДуже висока: %d%s\n", green, veryHigh, reset)

	// Перший спосіб: шукаємо повтори вкладеними циклами.
	repeatsLoop := 0
	for i := 0; i < len(values); i++ {
		for j := 0; j < i; j++ {
			if values[i] == values[j] {
				repeatsLoop++
				break
			}
		}
	}

	// Другий спосіб: рахуємо появи кожного значення за допомогою map.
	frequency := make(map[int]int)
	repeatsMap := 0

	for _, v := range values {
		if frequency[v] > 0 {
			repeatsMap++
		}
		frequency[v]++
	}

	fmt.Println("\nПовторні входження")
	fmt.Println("За вкладеними циклами:", repeatsLoop)
	fmt.Println("За допомогою map:", repeatsMap)
}
