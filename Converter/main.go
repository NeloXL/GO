package main

import (
	"context"
	"fmt"
	"time"

	"github.com/ivangurin/cbrf-go"
	"github.com/ivangurin/cbrf-go/pkg/model"
)

func main() {
	var mes string
	ctx := context.Background()
	fmt.Println("\nКонвертер валют")
	for mes != "0" {
		fmt.Println("----------------------------------------------------------------------")
		fmt.Println("1.Курс рубля к доллару на данный момент\n2.Курс рубля к евро на данный момент\n3.Конвертация валюты\n0.Выйти")
		fmt.Print("Введите номер операции: ")
		_, err := fmt.Scanln(&mes)
		if err != nil {
			panic(err)
		}
		switch mes {
		case "1":
			rate, err := cbrf.GetExchangeRate(ctx, model.CurrencyUSD, time.Now())
			if err != nil {
				panic(err)
			}
			fmt.Printf("Сейчас доллар стоит %f рублей\n", rate)
		case "2":
			rate, err := cbrf.GetExchangeRate(ctx, model.CurrencyEUR, time.Now())
			if err != nil {
				panic(err)
			}
			fmt.Printf("Сейчас доллар стоит %f рублей\n", rate)
		case "3":
			Converter(ctx)
		default:
			fmt.Println("Введен неправильный номер операции")
		}
	}

}

func Converter(ctx context.Context) {
	fmt.Println("----------------------------------------------------------------------")
	fmt.Println("1.Российский рубль\n2.Американский доллар\n3.Евро\n4.Гонконгский доллар\n5.Китайский юань\n0.Вернуться")
	fmt.Print("Выберите валюту ИЗ которой хотите конвертировать: ")
	var currencyInput int
	_, err := fmt.Scanln(&currencyInput)
	if err != nil {
		panic(err)
	}
	var currencyFrom string
	switch currencyInput {
	case 0:
		return
	case 1:
		currencyFrom = model.CurrencyRUB
	case 2:
		currencyFrom = model.CurrencyUSD
	case 3:
		currencyFrom = model.CurrencyEUR
	case 4:
		currencyFrom = model.CurrencyHKD
	case 5:
		currencyFrom = model.CurrencyCNY
	}
	fmt.Println("----------------------------------------------------------------------")
	var amount float64
	fmt.Print("Введите количество выбранной валюты для конвертации (0 - Вернуться): ")
	_, err = fmt.Scanln(&amount)
	if err != nil {
		panic(err)
	}
	if amount == 0 {
		return
	}
	fmt.Println("----------------------------------------------------------------------")
	fmt.Println("1.Российский рубль\n2.Американский доллар\n3.Евро\n4.Гонконгский доллар\n5.Китайский юань\n0.Вернуться")
	fmt.Print("Выберите валюту В которую хотите конвертировать: ")

	_, err = fmt.Scanln(&currencyInput)
	if err != nil {
		panic(err)
	}

	var currencyTo string
	switch currencyInput {
	case 0:
		return
	case 1:
		currencyTo = model.CurrencyRUB
	case 2:
		currencyTo = model.CurrencyUSD
	case 3:
		currencyTo = model.CurrencyEUR
	case 4:
		currencyTo = model.CurrencyHKD
	case 5:
		currencyTo = model.CurrencyCNY
	}

	value, err := cbrf.Convert(ctx, currencyFrom, currencyTo, amount, time.Now())

	if err != nil {
		panic(err)
	}
	fmt.Println("----------------------------------------------------------------------")
	fmt.Printf("%f %s равны %f %s\n", amount, currencyFrom, value, currencyTo)
	fmt.Println("----------------------------------------------------------------------")
}
