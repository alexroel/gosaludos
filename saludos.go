package gosaludos

import (
	"fmt"
	"math/rand"
)

// Saluda devuelve un saludo genérico.
func Saluda() string {
	return "👋 ¡Hola!, Ahora ya eres un Gopher 🙂"
}

// SaludaA devuelve un saludo para la persona especificada.
func SaludaA(nombre string) string {
	if nombre == "" {
		nombre = "Amigo"
	}
	// Devuelve un saludo que incluye el nombre en un mensaje.
	return fmt.Sprintf(formatoAleatorio(), nombre)
}

// SaludosPara devuelve saludos para una lista de nombres.
func SaludosPara(nombres []string) map[string]string {
	mensajes := make(map[string]string)

	for _, nombre := range nombres {
		mensaje := SaludaA(nombre)
		mensajes[nombre] = mensaje
	}

	return mensajes
}

// Adios devuelve un mensaje de despedida genérico.
func Adios() string {
	return "👋 ¡Adiós!, ¡Hasta la próxima! 😉"
}

// DespedidaA devuelve un mensaje de despedida para la persona especificada.
func DespedidaA(nombre string) string {
	if nombre == "" {
		nombre = "Gopher"
	}
	return fmt.Sprintf(formatoAleatorioDespedida(), nombre)
}

// DespedidasPara devuelve mensajes de despedida para una lista de nombres.
func DespedidasPara(nombres []string) map[string]string {
	mensajes := make(map[string]string)

	for _, nombre := range nombres {
		mensaje := DespedidaA(nombre)
		mensajes[nombre] = mensaje
	}

	return mensajes
}

// formatoAleatorio devuelve uno de varios formatos de mensajes de saludo. El mensaje devuelto
// se selecciona de forma aleatoria.
func formatoAleatorio() string {
	formatos := []string{
		"🐹 ¡Hola %v! ¡Listo para codificar en GO!",
		"⚡ ¡Bienvenido al mundo de Go, %v!",
		"🏗️ ¡A construir software robusto hoy, %v!",
		"💻 ¡Hola %v! El Garbage Collector te saluda.",
		"🌐 ¡Saludos, %v! ¡A conquistar la web con Go!",
		"🔧 ¡Hola %v! ¡Hora de optimizar ese código!",
		"📦 ¡Bienvenido, %v! ¡A gestionar esos paquetes!",
		"🚀 ¡Hola %v! ¡A desplegar aplicaciones rápidas con Go!",
		"🛠️ ¡Hola %v! ¡A construir herramientas geniales con Go!",
		"📈 ¡Hola %v! ¡A escalar nuevas alturas con Go!",
		"🎉 ¡Bienvenido, %v! ¡A celebrar el poder de Go!",
		"🧩 ¡Hola %v! ¡A encajar las piezas del código con Go!",
		"🔍 ¡Hola %v! ¡A depurar y perfeccionar con Go!",
		"🌟 ¡Hola %v! ¡A brillar en el mundo del desarrollo con Go!",
		"🕹️ ¡Hola %v! ¡A jugar con concurrencia en Go!",
		"📚 ¡Hola %v! ¡A aprender y crecer con Go!",
		"🎯 ¡Hola %v! ¡A alcanzar tus objetivos de codificación con Go!",
		"💡 ¡Hola %v! ¡A innovar con Go!",
		"🛡️ ¡Hola %v! ¡A construir software seguro con Go!",
		"🌍 ¡Hola %v! ¡A construir APIs RESTful con Go!",
	}
	return formatos[rand.Intn(len(formatos))]
}

func formatoAleatorioDespedida() string {
	formatos := []string{
		"👋 ¡Adiós, %v! ¡Vuelve pronto!",
		"🚪 %v ha salido del edificio. ¡Hasta luego!",
		"🌙 ¡Buenas noches, %v!",
		"✨ ¡Nos vemos en el próximo commit, %v!",
		"🔌 ¡Desconectando a %v... Adiós!",
		"🤖 ¡Apagando sistemas... hasta luego %v!",
		"🚀 %v ha despegado hacia nuevas aventuras. ¡Adiós!",
		"☕ ¡Es hora de un descanso, %v! ¡Nos vemos!",
		"👾 ¡Game Over por hoy, %v! ¡Inténtalo de nuevo mañana!",
		"📝 ¡Git push y a dormir! ¡Hasta mañana, %v!",
		"💾 ¡Guardando cambios y cerrando sesión... Adiós %v!",
		"🎉 ¡Gran trabajo hoy, %v! ¡Disfruta tu descanso!",
		"🔒 ¡Cerrando conexión segura con %v!",
		"🏃‍♂️ ¡%v se va corriendo! ¡Hasta la vista!",
	}
	return formatos[rand.Intn(len(formatos))]
}
