package pages

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/tu-usuario/laravel-herd-installer/internal/models"
	"github.com/tu-usuario/laravel-herd-installer/internal/ui/styles"
)

// WelcomeModel representa el modelo de la página de bienvenida
type WelcomeModel struct {
	title    string
	subtitle string
	options  []string
	cursor   int
}

// NewWelcomeModel crea un nuevo modelo de bienvenida
func NewWelcomeModel() WelcomeModel {
	return WelcomeModel{
		title:    "Laravel Herd Installer",
		subtitle: "Una herramienta para instalar proyectos Laravel con Filament",
		options: []string{
			"Comenzar instalación",
			"Salir",
		},
		cursor: 0,
	}
}

// Init inicializa el modelo
func (m WelcomeModel) Init() tea.Cmd {
	return nil
}

// Update maneja las actualizaciones del modelo
func (m WelcomeModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
			
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
			
		case "down", "j":
			if m.cursor < len(m.options)-1 {
				m.cursor++
			}
			
		case "enter", " ":
			switch m.cursor {
			case 0: // Comenzar instalación
				// Cambiar al estado de verificación de dependencias
				return m, func() tea.Msg {
					return models.StateChangedMsg{NewState: models.CheckDependenciesState}
				}
			case 1: // Salir
				return m, tea.Quit
			}
		}
	}
	
	return m, nil
}

// View renderiza la vista del modelo
func (m WelcomeModel) View() string {
	s := ""
	
	// Título
	s += styles.titleStyle.Render(m.title) + "\n\n"
	
	// Subtítulo
	s += styles.subtitleStyle.Render(m.subtitle) + "\n\n"
	
	// Opciones
	for i, option := range m.options {
		cursor := " "
		if m.cursor == i {
			cursor = ">"
		}
		
		// Aplicar estilo según si está seleccionado
		optionText := fmt.Sprintf("%s %s", cursor, option)
		if m.cursor == i {
			s += styles.listSelectedItemStyle.Render(optionText) + "\n"
		} else {
			s += styles.listItemStyle.Render(optionText) + "\n"
		}
	}
	
	// Instrucciones
	s += "\n\n" + styles.helpDescStyle.Render("Usa las flechas o j/k para navegar, Enter para seleccionar, q para salir")
	
	return s
}