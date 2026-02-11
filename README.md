# Thai Baht Text Converter (Decimal -> Thai Text)

A Go implementation for converting `decimal.Decimal` values into Thai Baht text with currency suffix.

- If the value has no fractional part, the output ends with `บาทถ้วน`
- If the value has a fractional part, the fractional part is converted to `สตางค์`

This project uses `github.com/shopspring/decimal` for financial precision (avoids floating-point rounding issues).

## Project Structure

- `baht_text.go` - core conversion logic (`BahtText`)
- `main.go` - example runner (prints results for sample inputs)
- `baht_text_test.go` - unit tests
- `go.mod`, `go.sum` - Go module dependencies

## Requirements

- Go 1.22+ (Recommended: Go 1.25.0 / Go 1.26.0)

## Run

go mod tidy

go run .

## Test

go test .

## Deailed Test

go test -v .

## Build .exe File

go build

## Running .exe File (CLI)

thai-baht-text.exe

## Example

Input: 1234
Output: หนึ่งพันสองร้อยสามสิบสี่บาทถ้วน

Input: 33333.75
Output: สามหมื่นสามพันสามร้อยสามสิบสามบาทเจ็ดสิบห้าสตางค์