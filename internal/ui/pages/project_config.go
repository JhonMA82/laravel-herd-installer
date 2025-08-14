package pages

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/tu-usuario/laravel-herd-installer/internal/models"
	"github.com/tu-usuario/laravel-herd-installer/internal/ui/styles"
)

// ProjectConfigModel representa el modelo de la página de configuración del proyecto
type ProjectConfigModel struct {
	title        string
	projectName  textinput.Model
	starterKits  list.Model
	step         int // 0: nombre del proyecto, 1: starter kit
	error        error
}

// NewProjectConfigModel crea un nuevo modelo de configuración del proyecto
func NewProjectConfigModel() ProjectConfigModel {
	// Inicializar input para el nombre del proyecto
	projectName := textinput.New()
	projectName.Placeholder = "mi-proyecto-laravel"
	projectName.Focus()
	projectName.CharLimit = 50
	projectName.Width = 40

	// Inicializar lista de starter kits
	items := []list.Item{
		models.StarterKitItem{name: "React Starter Kit", description: "Incluye configuración para React con Vite"},
		models.StarterKitItem{name: "Vue Starter Kit", description: "Incluye configuración para Vue con Vite"},
		models.StarterKitItem{name: "Livewire Starter Kit", description: "Incluye configuración para Livewire con Alpine.js"},
	}

	starterKits := list.New(items, list.NewDefaultDelegate(), 0, 0)
	starterKits.Title = "Selecciona un Starter Kit"
	starterKits.SetShowHelp(false)

	return ProjectConfigModel{
		title:       "Configuración del Proyecto",
		projectName: projectName,
		starterKits: starterKits,
		step:        0,
		error:       nil,
	}
}

// Init inicializa el modelo
func (m ProjectConfigModel) Init() tea.Cmd {
	return textinput.Blink
}

// Update maneja las actualizaciones del modelo
func (m ProjectConfigModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
			
		case "esc":
			// Volver a la página anterior
			return m, func() tea.Msg {
				return models.StateChangedMsg{NewState: models.CheckDependenciesState}
			}
		}

		// Manejar teclas según el paso actual
		if m.step == 0 {
			// Paso 0: Nombre del proyecto
			switch msg.String() {
			case "enter", "tab":
				if m.projectName.Value() != "" {
					m.step = 1
					m.projectName.Blur()
					return m, nil
				}
			}
		} else if m.step == 1 {
			// Paso 1: Starter kit
			switch msg.String() {
			case "enter":
				// Obtener el starter kit seleccionado
				if selectedItem, ok := m.starterKits.SelectedItem().(models.StarterKitItem); ok {
					// Determinar el argumento para el starter kit
					starterKitArg := ""
					switch selectedItem.name {
					case "React Starter Kit":
						starterKitArg = "--react"
					case "Vue Starter Kit":
						starterKitArg = "--vue"
					case "Livewire Starter Kit":
						starterKitArg = "--livewire"
					}
					
					// Enviar mensaje de configuración completada
					return m, func() tea.Msg {
						return models.ProjectConfiguredMsg{
							ProjectName: m.projectName.Value(),
							StarterKit:  starterKitArg,
						}
					}
				}
			case "tab", "shift+tab":
				// Volver al paso anterior
				m.step = 0
				m.projectName.Focus()
				return m, nil
			}
		}
	}

	// Actualizar componentes según el paso actual
	if m.step == 0 {
		m.projectName, cmd = m.projectName.Update(msg)
	} else if m.step == 1 {
		m.starterKits, cmd = m.starterKits.Update(msg)
	}

	return m, cmd
}

// View renderiza la vista del modelo
func (m ProjectConfigModel) View() string {
	s := ""
	
	// Título
	s += styles.titleStyle.Render(m.title) + "\n\n"
	
	// Mostrar contenido según el paso actual
	if m.step == 0 {
		// Paso 0: Nombre del proyecto
		s += styles.labelStyle.Render("Nombre del proyecto:") + "\n"
		s += styles.GetInputStyle(m.projectName.Focused()).Render(m.projectName.View()) + "\n\n"
		s += styles.infoStyle.Render("Presiona Enter para continuar o Esc para volver") + "\n"
	} else if m.step == 1 {
		// Paso 1: Starter kit
		s += styles.labelStyle.Render("Nombre del proyecto: ") + styles.successStyle.Render(m.projectName.Value()) + "\n\n"
		s += styles.labelStyle.Render("Selecciona un starter kit:") + "\n"
		s += m.starterKits.View() + "\n"
		s += styles.infoStyle.Render("Presiona Enter para seleccionar o Tab para volver") + "\n"
	}
	
	// Mostrar error si existe
	if m.error != nil {
		s += "\n" + styles.errorStyle.Render(m.error.Error()) + "\n"
	}
	
	// Instrucciones generales
	s += "\n" + styles.helpDescStyle.Render("q: salir | esc: volver")
	
	return s
}