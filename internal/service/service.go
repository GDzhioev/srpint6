package service

import (
	"errors"
	"strings"
	"unicode"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

func ConvertData(data string) (string, error) {
	trimmed := strings.TrimSpace(data)
	if trimmed == "" {
		return "", errors.New("input data is empty")
	}

	if isMorse(trimmed) {
		return morse.ToText(trimmed), nil
	}

	return morse.ToMorse(trimmed), nil
}

func isMorse(s string) bool {
	return strings.IndexFunc(s, func(r rune) bool {
		return r != '.' && r != '-' && !unicode.IsSpace(r)
	}) == -1
}
