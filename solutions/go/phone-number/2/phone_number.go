package phonenumber

import (
	"errors"
	"fmt"
	"strings"
)

func Number(phoneNumber string) (string, error) {
	var sb strings.Builder
	sb.Grow(11)
	for _, r := range phoneNumber {
		switch {
		case r >= '0' && r <= '9':
			sb.WriteRune(r)
		case strings.ContainsRune("+.-() ", r):
			continue
		default:
			return "", errors.New("Numero no valido!")
		}
	}
	numbers := sb.String()
	if len(numbers) == 11 && numbers[0] == '1' {
		numbers = numbers[1:]
	}

	if len(numbers) != 10 {
		return "", errors.New("Cantidad no valida!")
	}

	if numbers[0] < '2' || numbers[3] < '2' {
		return "", errors.New("Numero no valido!")
	}
	return numbers, nil
}

func AreaCode(phoneNumber string) (string, error) {
	number, err := Number(phoneNumber)
	if err != nil {
		return "", err
	}

	return number[:3], nil
}

func Format(phoneNumber string) (string, error) {
	number, err := Number(phoneNumber)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("(%s) %s-%s", number[:3], number[3:6], number[6:]), nil
}