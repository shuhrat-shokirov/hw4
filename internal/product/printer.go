package product

import (
	"fmt"
	"strconv"
	"strings"
)

type Product struct {
	Name    string
	Brand   string
	Price   int
	InStock bool
}

const labelWidth = 9

// formatNumber добавляет пробелы-разделители разрядов: 1234567 -> "1 234 567".
func formatNumber(n int) string {
	neg := n < 0
	if neg {
		n = -n
	}

	s := strconv.Itoa(n)
	var result []byte
	count := 0

	for i := len(s) - 1; i >= 0; i-- {
		result = append([]byte{s[i]}, result...)
		count++
		if count%3 == 0 && i != 0 {
			result = append([]byte{' '}, result...)
		}
	}

	out := string(result)
	if neg {
		out = "-" + out
	}
	return out
}

// formatPrice переводит тийины в сумы: 129901239 -> "1 299 012.39".
func formatPrice(price int) string {
	neg := price < 0
	if neg {
		price = -price
	}

	sums := price / 100
	tiyin := price % 100

	main := formatNumber(sums)

	var res string
	if tiyin == 0 {
		res = main
	} else {
		res = fmt.Sprintf("%s.%02d", main, tiyin)
	}

	if neg {
		res = "-" + res
	}
	return res
}

// line выравнивает лейбл по ширине labelWidth (в рунах) + один пробел перед значением.
// Для лейблов короче labelWidth добавляются пробелы-заполнители,
// для более длинных (напр. "В наличии:") — просто один разделитель.
func line(label, value string) string {
	return fmt.Sprintf("%-*s %s", labelWidth, label, value)
}

func Converter(product Product, firstAmount int) string {
	lines := []string{
		"===== Alifshop =====",
		line("Товар:", product.Name),
		line("Бренд:", product.Brand),
		line("Цена:", formatPrice(product.Price)+" сум"),
		line("В наличии:", strconv.FormatBool(product.InStock)),
		line("Рассрочка:", fmt.Sprintf("12 мес → %s сум/мес", formatPrice(firstAmount))),
		"====================",
	}
	return strings.Join(lines, "\n")
}
