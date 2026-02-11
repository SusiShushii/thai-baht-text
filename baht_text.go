package main

import (
	"errors"

	"github.com/shopspring/decimal"
)

var numberText = []string{
	"ศูนย์", "หนึ่ง", "สอง", "สาม", "สี่",
	"ห้า", "หก", "เจ็ด", "แปด", "เก้า",
}

var positionText = []string{
	"", "สิบ", "ร้อย", "พัน", "หมื่น", "แสน",
}

func BahtText(d decimal.Decimal) (string, error) {
	if d.IsNegative() {
		return "", errors.New("negative values not supported")
	}

	d = d.Round(2)

	bahtPart := d.Truncate(0)
	satangPart := d.Sub(bahtPart).Mul(decimal.NewFromInt(100)).IntPart()

	bahtText := convertInteger(bahtPart.String())

	if bahtText == "" {
		bahtText = "ศูนย์"
	}

	if satangPart == 0 {
		return bahtText + "บาทถ้วน", nil
	}

	satangText := convertInteger(decimal.NewFromInt(satangPart).String())
	return bahtText + "บาท" + satangText + "สตางค์", nil
}

func convertInteger(numStr string) string {
	if numStr == "0" {
		return ""
	}

	result := ""
	length := len(numStr)

	groupCount := 0

	for length > 0 {
		start := length - 6
		if start < 0 {
			start = 0
		}

		group := numStr[start:length]
		groupText := convertBelowMillion(group)

		if groupText != "" {
			if groupCount > 0 {
				result = groupText + "ล้าน" + result
			} else {
				result = groupText + result
			}
		}

		length = start
		groupCount++
	}

	return result
}

func convertBelowMillion(numStr string) string {
	result := ""
	length := len(numStr)

	for i := 0; i < length; i++ {
		digit := int(numStr[i] - '0')
		pos := length - i - 1

		if digit == 0 {
			continue
		}

		if pos == 0 {
			if digit == 1 && length > 1 {
				result += "เอ็ด"
			} else {
				result += numberText[digit]
			}
		} else if pos == 1 {
			if digit == 1 {
				result += "สิบ"
			} else if digit == 2 {
				result += "ยี่สิบ"
			} else {
				result += numberText[digit] + "สิบ"
			}
		} else {
			result += numberText[digit] + positionText[pos]
		}
	}

	return result
}
