package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"reflect"
	"strconv"
	"strings"
)

const complex64Bits = 64

func getTypeName(v any) string {
	return reflect.TypeOf(v).String()
}

func convertToString(decimal, octal, hexNum int, pi float64, name string, active bool, complexNum complex64) string {
	var sb strings.Builder
	sb.WriteString(strconv.Itoa(decimal))
	sb.WriteString(strconv.Itoa(octal))
	sb.WriteString(strconv.Itoa(hexNum))
	sb.WriteString(strconv.FormatFloat(pi, 'f', -1, complex64Bits))
	sb.WriteString(name)
	sb.WriteString(strconv.FormatBool(active))
	sb.WriteString(strconv.FormatComplex(complex128(complexNum), 'f', -1, complex64Bits))
	return sb.String()
}

func StringtoRuneSlice(s string) []rune {
	return []rune(s)
}

func hashWithSalt(runes []rune, salt string) string {
	mid := len(runes) / 2 //nolint:mnd // делим пополам чтобы вставить соль в середину
	salted := make([]rune, 0, len(runes)+len(salt))
	salted = append(salted, runes[:mid]...)
	salted = append(salted, []rune(salt)...)
	salted = append(salted, runes[mid:]...)
	sum := sha256.Sum256([]byte(string(salted)))
	return hex.EncodeToString(sum[:])
}

func main() {
	numDecimal := 42
	numOctal := 052
	numHexadecimal := 0x2A
	pi := 3.14
	name := "Golang"
	isActive := true
	var complexNum complex64 = 1 + 2i

	fmt.Printf("numDecimal     = %v \t тип: %s\n", numDecimal, getTypeName(numDecimal))
	fmt.Printf("numOctal       = %v \t тип: %s\n", numOctal, getTypeName(numOctal))
	fmt.Printf("numHexadecimal = %v \t тип: %s\n", numHexadecimal, getTypeName(numHexadecimal))
	fmt.Printf("pi             = %v \t тип: %s\n", pi, getTypeName(pi))
	fmt.Printf("name           = %v \t тип: %s\n", name, getTypeName(name))
	fmt.Printf("isActive       = %v \t тип: %s\n", isActive, getTypeName(isActive))
	fmt.Printf("complexNum     = %v \t тип: %s\n", complexNum, getTypeName(complexNum))

	joined := convertToString(numDecimal, numOctal, numHexadecimal, pi, name, isActive, complexNum)
	fmt.Println(joined)

	runes := StringtoRuneSlice(joined)
	fmt.Println(runes)

	hash := hashWithSalt(runes, "go-2024")
	fmt.Println(hash)
}
