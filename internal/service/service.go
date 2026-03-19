package service

import (
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

// Converts morse code into string in Russian given the string contains only ".", "-", and " ".
// Otherwise treats string as a Russian text and converts it into morse code.
func ConvertMorse(text string) string {
	nonMorseCodeDetector := func(r rune) bool {
		return !strings.ContainsRune(".- ", r)
	}

	if strings.ContainsFunc(text, nonMorseCodeDetector) {
		return morse.ToMorse(text)
	} else {
		return morse.ToText(text)
	}
}
