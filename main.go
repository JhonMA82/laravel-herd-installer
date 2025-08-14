package main

import (
	"fmt"
	"os"

	"github.com/tu-usuario/laravel-herd-installer/internal/app"
	"github.com/charmbracelet/log"
)

func main() {
	// Configurar logging
	log.SetOutput(os.Stderr)
	log.SetLevel(log.InfoLevel)

	// Crear y ejecutar la aplicación
	p := app.New()
	if _, err := p.Run(); err != nil {
		fmt.Printf("Error al ejecutar la aplicación: %v\n", err)
		os.Exit(1)
	}
}