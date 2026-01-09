# GoSaludos 🐹

¡Bienvenido a **GoSaludos**! Una librería divertida y reutilizable para generar saludos y despedidas aleatorios, perfecta para dar un toque amigable y "Gopher" a tus aplicaciones en Go.

Este módulo ha sido diseñado para ser fácil de usar y extender, ¡y está completamente en español! 🇪🇸

## 📦 Instalación

Para instalar este módulo en tu proyecto de Go, ejecuta el siguiente comando en tu terminal:

```bash
go get -u github.com/alexroel/gosaludos@latest
```

Asegúrate de importar el paquete en tu código:

```go
import "github.com/alexroel/gosaludos"
```

## 🚀 Uso

Aquí tienes un ejemplo rápido de cómo usar las funciones principales de `gosaludos`:

```go
package main

import (
	"fmt"

	"github.com/alexroel/gosaludos"
)

func main() {
	// 1. Saludo genérico
	fmt.Println(gosaludos.Saluda())

	// 2. Saludo a una persona específica
	mensaje := gosaludos.SaludaA("Alex")
	fmt.Println(mensaje)

	// 3. Saludos a varias personas
	nombres := []string{"Alex", "Pedro", "Luis"}
	mensajes := gosaludos.SaludosPara(nombres)
	for nombre, msj := range mensajes {
		fmt.Printf("Para %s: %s\n", nombre, msj)
	}

	// 4. Despedida genérica
	fmt.Println(gosaludos.Adios())

	// 5. Despedida a una persona específica
	despedida := gosaludos.DespedidaA("Alex")
	fmt.Println(despedida)

    // 6. Despedidas a varias personas
    nombresDespedida := []string{"Alex", "Pedro", "Luis"}
    mensajesDespedida := gosaludos.DespedidasPara(nombresDespedida)
    for nombre, msj := range mensajesDespedida {
        fmt.Printf("Para %s: %s\n", nombre, msj)
    }
}
```

## 🛠️ Funciones Disponibles

### Saludos

- **`Saluda() string`**
  Devuelve un saludo genérico y amigable, dándote la bienvenida como un nuevo Gopher.

* **`SaludaA(nombre string) string`**
  Genera un saludo aleatorio personalizado para el `nombre` proporcionado.

  - Si el nombre está vacío, usa "Amigo" por defecto.
  - Incluye frases temáticas de Go y programación.

* **`SaludosPara(nombres []string) map[string]string`**
  Toma una lista de nombres y devuelve un mapa donde la clave es el nombre y el valor es el saludo generado.
  - Útil para procesar grupos de usuarios.

### Despedidas

- **`Adios() string`**
  Devuelve un mensaje de despedida genérico.

- **`DespedidaA(nombre string) string`**
  Genera una despedida aleatoria personalizada para el `nombre` especificado.

  - Si el nombre está vacío, usa "Amigo" por defecto.
  - ¡Incluye referencias a commits, git push y más!

- **`DespedidasPara(nombres []string) map[string]string`**
  Similar a `SaludosPara`, pero para despedidas.
  - Devuelve un mapa con nombres y sus respectivas despedidas.

---

¡Disfruta programando en Go! ʕ •ᴥ•ʔ
