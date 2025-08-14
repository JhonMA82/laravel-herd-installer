package pages

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/tu-usuario/laravel-herd-installer/internal/models"
	"github.com/tu-usuario/laravel-herd-installer/internal/ui/styles"
	"github.com/badoux/checkmail"
)

// FilamentConfigModel representa el modelo de la página de configuración de Filament
type FilamentConfigModel struct {
	title       string
	nameInput   textinput.Model
	emailInput  textinput.Model
	passInput   textinput.Model
	step        int // 0: nombre, 1: email, 2: contraseña
	error       string
}

// NewFilamentConfigModel crea un nuevo modelo de configuración de Filament
func NewFilamentConfigModel() FilamentConfigModel {
	// Inicializar input para el nombre
	nameInput := textinput.New()
	nameInput.Placeholder = "Nombre del usuario"
	nameInput.Focus()
	nameInput.CharLimit = 50
	nameInput.Width = 40

	// Inicializar input para el email
	emailInput := textinput.New()
	emailInput.Placeholder = "usuario@ejemplo.com"
	emailInput.CharLimit = 100
	emailInput.Width = 40

	// Inicializar input para la contraseña
	passInput := textinput.New()
	passInput.Placeholder = "Contraseña"
	passInput.EchoMode = textinput.EchoPassword
	passInput.EchoCharacter = '•'
	passInput.CharLimit = 50
	passInput.Width = 40

	return FilamentConfigModel{
		title:      "Configuración de Usuario Filament",
		nameInput:  nameInput,
		emailInput: emailInput,
		passInput:  passInput,
		step:       0,
		error:      "",
	}
}

// Init inicializa el modelo
func (m FilamentConfigModel) Init() tea.Cmd {
	return textinput.Blink
}

// Update maneja las actualizaciones del modelo
func (m FilamentConfigModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
			
		case "esc":
			// Volver a la página anterior
			return m, func() tea.Msg {
				return models.StateChangedMsg{NewState: models.ProjectConfigState}
			}
		}

		// Manejar teclas según el paso actual
		switch m.step {
		case 0: // Nombre
			switch msg.String() {
			case "enter", "tab":
				if m.nameInput.Value() != "" {
					m.step = 1
					m.nameInput.Blur()
					m.emailInput.Focus()
					m.error = ""
					return m, nil
				} else {
					m.error = "El nombre no puede estar vacío"
				}
			}
			
		case 1: // Email
			switch msg.String() {
			case "enter", "tab":
				if m.emailInput.Value() != "" {
					// Validar email
					if err := checkmail.ValidateFormat(m.emailInput.Value()); err != nil {
						m.error = "El email no es válido"
						return m, nil
					}
					
					m.step = 2
					m.emailInput.Blur()
					m.passInput.Focus()
					m.error = ""
					return m, nil
				} else {
					m.error = "El email no puede estar vacío"
				}
			case "shift+tab":
				m.step = 0
				m.emailInput.Blur()
				m.nameInput.Focus()
				m.error = ""
				return m, nil
			}
			
		case 2: // Contraseña
			switch msg.String() {
			case "enter":
				if m.passInput.Value() != "" {
					if len(m.passInput.Value()) < 8 {
						m.error = "La contraseña debe tener al menos 8 caracteres"
						return m, nil
					}
					
					// Enviar mensaje de configuración completada
					return m, func() tea.Msg {
						return models.FilamentConfiguredMsg{
							User: models.FilamentUser{
								Name:     m.nameInput.Value(),
								Email:    m.emailInput.Value(),
								Password: m.passInput.Value(),
							},
						}
					}
				} else {
					m.error = "La contraseña no puede estar vacía"
				}
			case "shift+tab":
				m.step = 1
				m.passInput.Blur()
				m.emailInput.Focus()
				m.error = ""
				return m, nil
			}
		}
	}

	// Actualizar componentes según el paso actual
	switch m.step {
	case 0:
		m.nameInput, cmd = m.nameInput.Update(msg)
	case 1:
		m.emailInput, cmd = m.emailInput.Update(msg)
	case 2:
		m.passInput, cmd = m.passInput.Update(msg)
	}

	return m, cmd
}

// View renderiza la vista del modelo
func (m FilamentConfigModel) View() string {
	s := ""
	
	// Título
	s += styles.titleStyle.Render(m.title) + "\n\n"
	
	// Mostrar contenido según el paso actual
	switch m.step {
	case 0: // Nombre
		s += styles.labelStyle.Render("Nombre del usuario Filament:") + "\n"
		s += styles.GetInputStyle(m.nameInput.Focused()).Render(m.nameInput.View()) + "\n\n"
		s += styles.infoStyle.Render("Presiona Enter para continuar o Esc para volver") + "\n"
		
	case 1: // Email
		s += styles.labelStyle.Render("Nombre: ") + styles.successStyle.Render(m.nameInput.Value()) + "\n\n"
		s += styles.labelStyle.Render("Email del usuario Filament:") + "\n"
		s += styles.GetInputStyle(m.emailInput.Focused()).Render(m.emailInput.View()) + "\n\n"
		s += styles.infoStyle.Render("Presiona Enter para continuar o Tab para volver") + "\n"
		
	case 2: // Contraseña
		s += styles.labelStyle.Render("Nombre: ") + styles.successStyle.Render(m.nameInput.Value()) + "\n"
		s += styles.labelStyle.Render("Email: ") + styles.successStyle.Render(m.emailInput.Value()) + "\n\n"
		s += styles.labelStyle.Render("Contraseña del usuario Filament:") + "\n"
		s += styles.GetInputStyle(m.passInput.Focused()).Render(m.passInput.View()) + "\n\n"
		s += styles.infoStyle.Render("Presiona Enter para continuar o Tab para volver") + "\n"
	}
	
	// Mostrar error si existe
	if m.error != "" {
		s += "\n" + styles.errorStyle.Render(m.error) + "\n"
	}
	
	// Instrucciones generales
	s += "\n" + styles.helpDescStyle.Render("q: salir | esc: volver")
	
	return s
}