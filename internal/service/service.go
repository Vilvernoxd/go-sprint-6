package service

import (
	"errors"
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

func MorseConvert(input string) (string, error) {
	cleanInput := strings.TrimSpace(input)

	if cleanInput == "" {
		return "", errors.New("input is empty")
	}

	if isMorseCode(cleanInput) {
		result := morse.ToText(cleanInput)
		return result, nil
	} else {
		result := morse.ToMorse(cleanInput)
		return result, nil
	}
}

func isMorseCode(s string) bool {
	for _, char := range s {
		if char != '.' && char != '-' && char != ' ' {
			return false
		}
	}
	return true
}
