package medidas

import (
	"math"
	"regexp"
	"strconv"
	"strings"
)

const (
	Kilo   = "kg"
	Litro  = "l"
	Unidad = "und"
)

type Medida struct {
	Cantidad float64
	Unidad   string
}

type conversion struct {
	base   string
	factor float64
}

var conversiones = map[string]conversion{
	"kilogramos": {Kilo, 1}, "kilogramo": {Kilo, 1}, "kilos": {Kilo, 1}, "kilo": {Kilo, 1}, "kgs": {Kilo, 1}, "kg": {Kilo, 1},
	"gramos": {Kilo, 0.001}, "gramo": {Kilo, 0.001}, "grms": {Kilo, 0.001}, "grs": {Kilo, 0.001}, "grm": {Kilo, 0.001},
	"gr": {Kilo, 0.001}, "gm": {Kilo, 0.001}, "g": {Kilo, 0.001},
	"libras": {Kilo, 0.5}, "libra": {Kilo, 0.5}, "lbs": {Kilo, 0.5}, "lb": {Kilo, 0.5},
	"litros": {Litro, 1}, "litro": {Litro, 1}, "lts": {Litro, 1}, "lt": {Litro, 1}, "l": {Litro, 1},
	"mililitros": {Litro, 0.001}, "ml": {Litro, 0.001}, "cc": {Litro, 0.001},
	"unidades": {Unidad, 1}, "unidad": {Unidad, 1}, "unid": {Unidad, 1}, "unds": {Unidad, 1}, "und": {Unidad, 1},
	"un": {Unidad, 1}, "rollos": {Unidad, 1}, "rollo": {Unidad, 1},
}

const (
	patronNumero = `(\d+(?:[.,]\d+)?)`
	patronUnidad = `(kilogramos|kilogramo|kilos|kilo|kgs|kg|gramos|gramo|grms|grs|grm|gr|gm|g|libras|libra|lbs|lb|` +
		`litros|litro|lts|lt|l|mililitros|ml|cc|unidades|unidad|unid|unds|und|un|rollos|rollo)`
	finDePalabra = `(?:[^\p{L}\d]|$)`
)

var (
	expPaqueteAntes   = regexp.MustCompile(`(?i)(?:^|[^\p{L}\d])(\d{1,3})\s*[x×]\s*` + patronNumero + `\s*` + patronUnidad + finDePalabra)
	expPaqueteDespues = regexp.MustCompile(`(?i)(?:^|[^\p{L}\d]|x)` + patronNumero + `\s*` + patronUnidad + `\s*[x×]\s*(\d{1,3})(?:\s*(?:unidades|unidad|und|unds|un))?` + finDePalabra)
	expSimple         = regexp.MustCompile(`(?i)(?:^|[^\p{L}\d]|x)` + patronNumero + `\s*` + patronUnidad + finDePalabra)
)

func Extraer(nombre string) (Medida, bool) {
	if partes := expPaqueteAntes.FindStringSubmatch(nombre); partes != nil && esUnidadPequena(partes[3]) {
		if medida, ok := construir(partes[2], partes[3], partes[1]); ok {
			return medida, true
		}
	}
	if partes := expPaqueteDespues.FindStringSubmatch(nombre); partes != nil && esUnidadPequena(partes[2]) {
		if medida, ok := construir(partes[1], partes[2], partes[3]); ok {
			return medida, true
		}
	}
	if partes := expSimple.FindStringSubmatch(nombre); partes != nil {
		if medida, ok := construir(partes[1], partes[2], "1"); ok {
			return medida, true
		}
	}
	return Medida{}, false
}

func esUnidadPequena(textoUnidad string) bool {
	conversion, existe := conversiones[strings.ToLower(textoUnidad)]
	return existe && conversion.base != Unidad && conversion.factor < 1
}

func construir(textoNumero, textoUnidad, textoPaquete string) (Medida, bool) {
	conversion, existe := conversiones[strings.ToLower(textoUnidad)]
	if !existe {
		return Medida{}, false
	}

	numero, ok := convertirNumero(textoNumero, conversion.factor)
	if !ok {
		return Medida{}, false
	}

	paquete, err := strconv.Atoi(textoPaquete)
	if err != nil || paquete < 1 || paquete > 100 {
		return Medida{}, false
	}

	cantidad := math.Round(numero*conversion.factor*float64(paquete)*10000) / 10000
	if !cantidadRazonable(cantidad, conversion.base) {
		return Medida{}, false
	}

	return Medida{Cantidad: cantidad, Unidad: conversion.base}, true
}

func convertirNumero(texto string, factor float64) (float64, bool) {
	if separador := strings.IndexAny(texto, ".,"); separador >= 0 {
		entero, fraccion := texto[:separador], texto[separador+1:]
		if len(fraccion) == 3 && factor < 1 {
			texto = entero + fraccion
		} else {
			texto = entero + "." + fraccion
		}
	}

	numero, err := strconv.ParseFloat(texto, 64)
	if err != nil || numero <= 0 {
		return 0, false
	}
	return numero, true
}

func cantidadRazonable(cantidad float64, base string) bool {
	if base == Unidad {
		return cantidad >= 1 && cantidad <= 1000
	}
	return cantidad >= 0.001 && cantidad <= 200
}
