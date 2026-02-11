package main

import (
	"fmt"

	"github.com/shopspring/decimal"
)

func main() {
	inputs := []decimal.Decimal{
		decimal.NewFromFloat(1234),
		decimal.NewFromFloat(33333.75),
	}

	for _, input := range inputs {
		result, err := BahtText(input)
		if err != nil {
			fmt.Println("error:", err)
			continue
		}
		fmt.Println(input, "->", result)
	}
}
