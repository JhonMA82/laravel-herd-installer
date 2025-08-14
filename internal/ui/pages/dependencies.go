package pages

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/tu-usuario/laravel-herd-installer/internal/checker"
	"github.com/tu-usuario/laravel-herd-installer/internal/models"
	"github.com/tu-usuario/laravel-herd-installer/internal/ui/styles"
)

// DependenciesModel representa el modelo de la página de verificación de dependencias
type DependenciesModel struct {
	title        string
	spinner      models.MainModel
	checker      *checker.DependenciesChecker
	status       models.DependenciesStatus
	checking     bool
	completed    bool
	error        error
	missingDeps  []string
}

// NewDependenciesModel crea un nuevo modelo de verificación de dependencias
func NewDependenciesModel() DependenciesModel {
	return DependenciesModel{
		title:    "Verificación de Dependencias",
		checker:   checker.NewDependenciesChecker(),
		checking:  true,
		completed: false,
		error:     nil,
	}
}

// Init inicializa el modelo
func (m DependenciesModel) Init() tea.Cmd {
	// Iniciar la verificación de dependencias
	return func() tea.Msg {
		status := m.checker.CheckDependencies()
		return models.DependenciesCheckedMsg{Status: status}
	}
}

// Update maneja las actualizaciones del modelo
func (m DependenciesModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
			
		case "enter", " ":
			if m.completed {
				// Si todas las dependencias están instaladas, continuar con la configuración del proyecto
				if m.checker.AreAllDependenciesInstalled(m.status) {
					return m, func() tea.Msg {
						return models.StateChangedMsg{NewState: models.ProjectConfigState}
					}
				}
			}
		}
		
	case models.DependenciesCheckedMsg:
		m.checking = false
		m.completed = true
		m.status = msg.Status
		m.error = msg.Error
		m.missingDeps = m.checker.GetMissingDependencies(m.status)
		return m, nil
		
	case tea.WindowSizeMsg:
		// Manejar cambios en el tamaño de la ventana
		return m, nil
	}
	
	return m, nil
}

// View renderiza la vista del modelo
func (m DependenciesModel) View() string {
	s := ""
	
	// Título
	s += styles.titleStyle.Render(m.title) + "\n\n"
	
	if m.checking {
		// Mostrar spinner mientras se verifica
		s += styles.infoStyle.Render("Verificando dependencias...") + "\n\n"
		s += styles.spinnerStyle.Render("⠋") + "\n\n"
	} else if m.error != nil {
		// Mostrar error si ocurrió alguno
		s += styles.errorStyle.Render("Error al verificar dependencias:") + "\n"
		s += styles.errorStyle.Render(m.error.Error()) + "\n\n"
	} else {
		// Mostrar resultados de la verificación
		s += styles.infoStyle.Render("Resultados de la verificación:") + "\n\n"
		
		// Tabla de dependencias
		table := lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#44475A")).
			Padding(0, 1).
			Render(m.renderDependenciesTable())
		
		s += table + "\n\n"
		
		// Mostrar estado general
		if m.checker.AreAllDependenciesInstalled(m.status) {
			s += styles.successStyle.Render("✓ Todas las dependencias están instaladas") + "\n\n"
			s += styles.infoStyle.Render("Presiona Enter para continuar") + "\n"
		} else {
			s += styles.errorStyle.Render("✗ Faltan algunas dependencias") + "\n\n"
			
			// Mostrar dependencias faltantes
			if len(m.missingDeps) > 0 {
				s += styles.warningStyle.Render("Dependencias faltantes:") + "\n"
				for _, dep := range m.missingDeps {
					s += styles.errorStyle.Render("  • "+dep) + "\n"
				}
				s += "\n"
			}
			
			s += styles.infoStyle.Render("Por favor, instala las dependencias faltantes antes de continuar") + "\n"
			s += styles.infoStyle.Render("Presiona q para salir") + "\n"
		}
	}
	
	// Instrucciones
	s += "\n" + styles.helpDescStyle.Render("q: salir")
	
	return s
}

// renderDependenciesTable renderiza la tabla de dependencias
func (m DependenciesModel) renderDependenciesTable() string {
	header := fmt.Sprintf("%-20s %-10s %-15s", "Dependencia", "Estado", "Versión")
	rows := header + "\n"
	rows += styles.tableHeaderStyle.Render(fmt.Sprintf("%-20s %-10s %-15s", "─────────────", "──────", "─────────────")) + "\n"
	
	// Laravel Herd
	herdStatus := "✗"
	herdVersion := "No instalado"
	if m.status.HerdInstalled {
		herdStatus = "✓"
		herdVersion = m.status.HerdVersion
	}
	herdStyle := styles.GetStatusStyle(herdStatus)
	rows += fmt.Sprintf("%-20s %s %-10s %s %-15s", 
		"Laravel Herd", 
		herdStyle.Render(herdStatus), 
		"", 
		herdStyle.Render(herdVersion)) + "\n"
	
	// Node.js
	nodeStatus := "✗"
	nodeVersion := "No instalado"
	if m.status.NodeJsInstalled {
		nodeStatus = "✓"
		nodeVersion = m.status.NodeJsVersion
	}
	nodeStyle := styles.GetStatusStyle(nodeStatus)
	rows += fmt.Sprintf("%-20s %s %-10s %s %-15s", 
		"Node.js", 
		nodeStyle.Render(nodeStatus), 
		"", 
		nodeStyle.Render(nodeVersion)) + "\n"
	
	// npm
	npmStatus := "✗"
	npmVersion := "No instalado"
	if m.status.NpmInstalled {
		npmStatus = "✓"
		npmVersion = m.status.NpmVersion
	}
	npmStyle := styles.GetStatusStyle(npmStatus)
	rows += fmt.Sprintf("%-20s %s %-10s %s %-15s", 
		"npm", 
		npmStyle.Render(npmStatus), 
		"", 
		npmStyle.Render(npmVersion)) + "\n"
	
	// Laravel Installer
	laravelStatus := "✗"
	laravelVersion := "No instalado"
	if m.status.LaravelInstaller {
		laravelStatus = "✓"
		laravelVersion = "Instalado"
	}
	laravelStyle := styles.GetStatusStyle(laravelStatus)
	rows += fmt.Sprintf("%-20s %s %-10s %s %-15s", 
		"Laravel Installer", 
		laravelStyle.Render(laravelStatus), 
		"", 
		laravelStyle.Render(laravelVersion)) + "\n"
	
	return rows
}