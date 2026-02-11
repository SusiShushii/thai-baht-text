package main

import (
	"testing"

	"github.com/shopspring/decimal"
)

func TestBahtText(t *testing.T) {
	tests := []struct {
		input  decimal.Decimal
		expect string
	}{
		{decimal.NewFromFloat(1234), "หนึ่งพันสองร้อยสามสิบสี่บาทถ้วน"},
		{decimal.NewFromFloat(33333.75), "สามหมื่นสามพันสามร้อยสามสิบสามบาทเจ็ดสิบห้าสตางค์"},
		{decimal.NewFromFloat(0), "ศูนย์บาทถ้วน"},
		{decimal.NewFromFloat(21), "ยี่สิบเอ็ดบาทถ้วน"},
	}

	for _, tt := range tests {
		result, _ := BahtText(tt.input)
		if result != tt.expect {
			t.Errorf("expected %s but got %s", tt.expect, result)
		}
	}
}
