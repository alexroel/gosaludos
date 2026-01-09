package gosaludos

import (
	"regexp"
	"testing"
)

// TestSaludoNombre llama a gosaludos.Saludo con un nombre, comprobando
// un valor de retorno válido.
func TestSaludoNombre(t *testing.T) {
	nombre := "Juan"
	esperado := regexp.MustCompile(`\b` + nombre + `\b`)
	mensaje := SaludaA(nombre)
	if !esperado.MatchString(mensaje) {
		t.Fatalf(`SaludaA("Juan") = %q, quiere coincidencia para %#q`, mensaje, esperado)
	}
}

// TestSaludoVacio llama a gosaludos.Saludo con una cadena vacía,
// para comprobar si devuelve un saludo por defecto.
func TestSaludoVacio(t *testing.T) {
	mensaje := SaludaA("")
	esperado := "Amigo"
	match := regexp.MustCompile(`\b` + esperado + `\b`)
	if !match.MatchString(mensaje) {
		t.Fatalf(`SaludaA("") = %q, quiere coincidencia para %#q`, mensaje, esperado)
	}
}

// TestDespedida comprueba que devuelva una despedida válida.
func TestDespedida(t *testing.T) {
	nombre := "Visitante"
	esperado := regexp.MustCompile(`\b` + nombre + `\b`)
	mensaje := DespedidaA(nombre)
	if !esperado.MatchString(mensaje) {
		t.Fatalf(`DespedidaA("Visitante") = %q, quiere coincidencia para %#q`, mensaje, esperado)
	}
}
