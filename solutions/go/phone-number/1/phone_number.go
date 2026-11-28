package phonenumber

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
)

var re = regexp.MustCompile(`^[0-9.+() -]+$`)
func Number(phoneNumber string) (string, error) {
	if !re.MatchString(phoneNumber) {
		return "", errors.New("Numero no valido!")
	}
	var numbers string
	for _, r := range phoneNumber {
		if strings.ContainsRune(".+() -", r) {
			continue
		}
		numbers += string(r)
	}

	if len(numbers) > 10 && numbers[0] == '1' {
		numbers = numbers[1:]
	}

	if len(numbers) != 10 {
		return "", errors.New("Cantidad no valida!")
	} else {
		vIndices := (numbers[0] >= '2' && numbers[0] <= '9') && (numbers[3] >= '2' && numbers[3] <= '9')
		if vIndices {
			return numbers, nil
		} else {
			return "", errors.New("Numero no valido!")
		}
	}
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