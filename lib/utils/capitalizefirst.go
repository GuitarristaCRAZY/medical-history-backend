package utils

import "unicode"

func CapitalizeFirst(s string) string {
	if s == "" {
		return s
	}

	// 1. Convertir la cadena a un slice de 'runes' para manejar caracteres Unicode
	runes := []rune(s)

	// 2. Convertir el primer rune (índice 0) a mayúscula.
	// La función unicode.ToUpper es segura para todos los idiomas.
	runes[0] = unicode.ToUpper(runes[0])

	// 3. Convertir el slice de runes de vuelta a una cadena.
	return string(runes)
}
