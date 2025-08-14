package pages

import (
	"fmt"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/tu-usuario/laravel-herd-installer/internal/models"
	"github.com/tu-usuario/laravel-herd-installer/internal/ui/styles"
)

// CompletionModel representa el modelo de la página de finalización
type CompletionModel struct {
	title        string
	projectName  string
	projectDir   string
	serverURL    string
	countdown    int
	shouldExit   bool
}

// NewCompletionModel crea un nuevo modelo de finalización
func NewCompletionModel(projectName, projectDir, serverURL string) CompletionModel {
	return CompletionModel{
		title:       "Instalación Completada",
		projectName: projectName,
		projectDir:  projectDir,
		serverURL:   serverURL,
		countdown:   5,
		shouldExit:  false,
	}
}

// Init inicializa el modelo
func (m CompletionModel) Init() tea.Cmd {
	// Iniciar el contador regresivo
	return tea.Tick(time.Second, func(t time.Time) tea.Msg {
		return models.InstallationProgressMsg{
			Step:    "Redirigiendo",
			Current: 0,
			Total:   0,
			Log:     fmt.Sprintf("Redirigiendo en %d segundos...", m.countdown),
		}
	})
}

// Update maneja las actualizaciones del modelo
func (m CompletionModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
			
		case "enter":
			// Abrir el navegador y salir
			return m, tea.Sequence(
				func() tea.Msg {
					return models.OpenBrowserCmd{URL: m.serverURL + "/admin"}
				},
				tea.Quit,
			)
		}
		
	case models.InstallationProgressMsg:
		// Actualizar el contador
		if msg.Step == "Redirigiendo" {
			m.countdown--
			
			if m.countdown <= 0 {
				// Abrir el navegador y salir
				return m, tea.Sequence(
					func() tea.Msg {
						return models.OpenBrowserCmd{URL: m.serverURL + "/admin"}
					},
					tea.Quit,
				)
			}
			
			// Continuar con el contador
			return m, tea.Tick(time.Second, func(t time.Time) tea.Msg {
				return models.InstallationProgressMsg{
					Step:    "Redirigiendo",
					Current: 0,
					Total:   0,
					Log:     fmt.Sprintf("Redirigiendo en %d segundos...", m.countdown),
				}
			})
		}
	}
	
	return m, nil
}

// View renderiza la vista del modelo
func (m CompletionModel) View() string {
	s := ""
	
	// Título
	s += styles.titleStyle.Render(m.title) + "\n\n"
	
	// Mensaje de éxito
	s += styles.successStyle.Render("✓ ¡Proyecto Laravel instalado con éxito!") + "\n\n"
	
	// Información del proyecto
	s += styles.labelStyle.Render("Detalles del proyecto:") + "\n"
	s += styles.infoStyle.Render(fmt.Sprintf("  • Nombre: %s", m.projectName)) + "\n"
	s += styles.infoStyle.Render(fmt.Sprintf("  • Directorio: %s", m.projectDir)) + "\n"
	s += styles.infoStyle.Render(fmt.Sprintf("  • URL del servidor: %s", m.serverURL)) + "\n\n"
	
	// URL del panel de administración
	s += styles.successStyle.Render("Panel de administración de Filament:") + "\n"
	s += styles.infoStyle.Render(fmt.Sprintf("  • %s/admin", m.serverURL)) + "\n\n"
	
	// Contador regresivo
	s += styles.warningStyle.Render(fmt.Sprintf("Redirigiendo al navegador en %d segundos...", m.countdown)) + "\n\n"
	
	// Instrucciones
	s += styles.infoStyle.Render("Presiona Enter para abrir el navegador ahora o q para salir") + "\n"
	
	return s
}