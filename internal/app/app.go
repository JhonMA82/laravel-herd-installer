package app

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/tu-usuario/laravel-herd-installer/internal/app"
)

// New crea y devuelve un nuevo programa BubbleTea
func New() *tea.Program {
	model := app.NewMainModel()
	return tea.NewProgram(model, tea.WithAltScreen())
}