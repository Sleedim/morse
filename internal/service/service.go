package service

import (
	"errors"
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

func Convert(input string) (string, error) {
	input = strings.TrimSpace(input)
	if input == "" {
		return "", errors.New("empty input")
	}

	// Если есть точки или тире — считаем, что это Морзе
	if strings.ContainsAny(input, ".-") {
		return morse.ToText(input), nil
	}

	// Иначе обычный текст
	return morse.ToMorse(input), nil
}