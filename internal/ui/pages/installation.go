package pages

import (
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/bubbles/progress"
	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/viewport"
	"github.com/tu-usuario/laravel-herd-installer/internal/models"
	"github.com/tu-usuario/laravel-herd-installer/internal/ui/styles"
	"github.com/tu-usuario/laravel-herd-installer/internal/installer"
)

// InstallationModel representa el modelo de la página de instalación
type InstallationModel struct {
	title         string
	spinner       spinner.Model
	progress      progress.Model
	viewport      viewport.Model
	currentStep   string
	steps         []string
	currentIndex  int
	totalSteps    int
	logs          []string
	projectName   string
	starterKit    string
	filamentUser  models.FilamentUser
	projectDir    string
	installer     *installer.Installer
	completed     bool
	error         error
}

// NewInstallationModel crea un nuevo modelo de instalación
func NewInstallationModel(projectName, starterKit string, filamentUser models.FilamentUser) InstallationModel {
	// Inicializar spinner
	sp := spinner.New()
	sp.Spinner = spinner.Dot
	
	// Inicializar barra de progreso
	pr := progress.New(progress.WithDefaultGradient())
	
	// Inicializar viewport
	vp := viewport.New(0, 0)
	
	// Inicializar instalador
	inst := installer.NewInstaller(projectName, starterKit, filamentUser)
	
	// Definir pasos de instalación
	steps := []string{
		"Verificando Laravel Installer",
		"Creando proyecto Laravel",
		"Instalando Filament",
		"Creando usuario Filament",
		"Instalando herramientas de desarrollo",
		"Configurando idioma español",
		"Instalando Node.js y Vite",
		"Compilando assets",
		"Inicializando Git",
		"Iniciando servidor",
	}
	
	return InstallationModel{
		title:        "Instalación del Proyecto",
		spinner:      sp,
		progress:     pr,
		viewport:     vp,
		steps:        steps,
		currentIndex: 0,
		totalSteps:   len(steps),
		logs:         []string{},
		projectName:  projectName,
		starterKit:   starterKit,
		filamentUser: filamentUser,
		installer:    inst,
		completed:    false,
		error:        nil,
	}
}

// Init inicializa el modelo
func (m InstallationModel) Init() tea.Cmd {
	// Iniciar el proceso de instalación
	return tea.Sequence(
		spinner.Tick,
		func() tea.Msg {
			return models.InstallationProgressMsg{
				Step:    m.steps[0],
				Current: 1,
				Total:   m.totalSteps,
				Log:     "Iniciando instalación...",
			}
		},
		func() tea.Msg {
			// Comenzar con el primer paso
			return m.executeStep(0)
		},
	)
}

// Update maneja las actualizaciones del modelo
func (m InstallationModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
			
		case "enter":
			if m.completed {
				// Abrir el navegador en el panel de administración
				return m, func() tea.Msg {
					return models.OpenBrowserCmd{URL: "http://127.0.0.1:8000/admin"}
				}
			}
		}
		
	case tea.WindowSizeMsg:
		m.viewport.Width = msg.Width - 4
		m.viewport.Height = msg.Height - 15
		return m, nil
		
	case models.InstallationProgressMsg:
		// Actualizar el paso actual
		m.currentStep = msg.Step
		m.progress.SetPercent(float64(msg.Current) / float64(msg.Total))
		
		// Agregar log
		if msg.Log != "" {
			logEntry := fmt.Sprintf("[%s] %s", time.Now().Format("15:04:05"), msg.Log)
			m.logs = append(m.logs, logEntry)
			
			// Actualizar el contenido del viewport
			m.viewport.SetContent(strings.Join(m.logs, "\n"))
			m.viewport.GotoBottom()
		}
		
		// Si hay un error, mostrarlo
		if strings.Contains(msg.Log, "Error") {
			m.error = fmt.Errorf(msg.Log)
		}
		
		return m, nil
		
	case models.InstallationCompletedMsg:
		m.completed = true
		if msg.Success {
			m.projectDir = msg.ProjectDir
			m.currentStep = "Instalación completada"
			m.progress.SetPercent(1.0)
			
			// Agregar log de finalización
			logEntry := fmt.Sprintf("[%s] %s", time.Now().Format("15:04:05"), "Instalación completada con éxito")
			m.logs = append(m.logs, logEntry)
			m.viewport.SetContent(strings.Join(m.logs, "\n"))
			m.viewport.GotoBottom()
		}
		return m, nil
	}

	// Actualizar componentes
	m.spinner, cmd = m.spinner.Update(msg)
	m.progress, cmd = m.progress.Update(msg)
	m.viewport, cmd = m.viewport.Update(msg)

	return m, cmd
}

// View renderiza la vista del modelo
func (m InstallationModel) View() string {
	s := ""
	
	// Título
	s += styles.titleStyle.Render(m.title) + "\n\n"
	
	// Proyecto actual
	s += styles.infoStyle.Render(fmt.Sprintf("Proyecto: %s (%s)", m.projectName, m.starterKit)) + "\n\n"
	
	// Paso actual y spinner
	if !m.completed {
		s += styles.infoStyle.Render("Paso actual: ") + styles.spinnerStyle.Render(m.spinner.View()) + " " + styles.infoStyle.Render(m.currentStep) + "\n\n"
	} else {
		s += styles.successStyle.Render("✓ ") + styles.infoStyle.Render(m.currentStep) + "\n\n"
	}
	
	// Barra de progreso
	progressView := fmt.Sprintf(
		"%s %s",
		m.progress.View(),
		styles.progressPercentStyle.Render(fmt.Sprintf("%.0f%%", m.progress.Percent()*100)),
	)
	s += progressView + "\n\n"
	
	// Logs
	s += styles.labelStyle.Render("Logs de instalación:") + "\n"
	s += m.viewport.View() + "\n"
	
	// Mensaje de error si existe
	if m.error != nil {
		s += styles.errorStyle.Render(m.error.Error()) + "\n\n"
	}
	
	// Instrucciones
	if m.completed {
		s += styles.successStyle.Render("✓ Instalación completada con éxito") + "\n"
		s += styles.infoStyle.Render("Presiona Enter para abrir el navegador o q para salir") + "\n"
	} else {
		s += styles.infoStyle.Render("Por favor, espera mientras se completa la instalación...") + "\n"
		s += styles.infoStyle.Render("Presiona q para cancelar") + "\n"
	}
	
	return s
}

// executeStep ejecuta un paso específico de la instalación
func (m InstallationModel) executeStep(index int) tea.Cmd {
	switch index {
	case 0: // Verificando Laravel Installer
		return func() tea.Msg {
			return models.InstallationProgressMsg{
				Step:    m.steps[index],
				Current: index + 1,
				Total:   m.totalSteps,
				Log:     "Verificando Laravel Installer...",
			}
		}
		
	case 1: // Creando proyecto Laravel
		return func() tea.Msg {
			// Ejecutar la instalación de Laravel
			err := m.installer.EnsureLaravelInstaller()
			if err != nil {
				return models.InstallationProgressMsg{
					Step:    m.steps[index],
					Current: index + 1,
					Total:   m.totalSteps,
					Log:     fmt.Sprintf("Error: %v", err),
				}
			}
			
			err = m.installer.CreateLaravelProject()
			if err != nil {
				return models.InstallationProgressMsg{
					Step:    m.steps[index],
					Current: index + 1,
					Total:   m.totalSteps,
					Log:     fmt.Sprintf("Error: %v", err),
				}
			}
			
			return models.InstallationProgressMsg{
				Step:    m.steps[index],
				Current: index + 1,
				Total:   m.totalSteps,
				Log:     "Proyecto Laravel creado correctamente",
			}
		}
		
	case 2: // Instalando Filament
		return func() tea.Msg {
			err := m.installer.InstallFilament()
			if err != nil {
				return models.InstallationProgressMsg{
					Step:    m.steps[index],
					Current: index + 1,
					Total:   m.totalSteps,
					Log:     fmt.Sprintf("Error: %v", err),
				}
			}
			
			return models.InstallationProgressMsg{
				Step:    m.steps[index],
				Current: index + 1,
				Total:   m.totalSteps,
				Log:     "Filament instalado correctamente",
			}
		}
		
	case 3: // Creando usuario Filament
		return func() tea.Msg {
			err := m.installer.CreateFilamentUser()
			if err != nil {
				return models.InstallationProgressMsg{
					Step:    m.steps[index],
					Current: index + 1,
					Total:   m.totalSteps,
					Log:     fmt.Sprintf("Error: %v", err),
				}
			}
			
			err = m.installer.CreateFilamentUserResource()
			if err != nil {
				return models.InstallationProgressMsg{
					Step:    m.steps[index],
					Current: index + 1,
					Total:   m.totalSteps,
					Log:     fmt.Sprintf("Error: %v", err),
				}
			}
			
			return models.InstallationProgressMsg{
				Step:    m.steps[index],
				Current: index + 1,
				Total:   m.totalSteps,
				Log:     fmt.Sprintf("Usuario Filament creado: %s (%s)", m.filamentUser.Name, m.filamentUser.Email),
			}
		}
		
	case 4: // Instalando herramientas de desarrollo
		return func() tea.Msg {
			err := m.installer.InstallDevTools()
			if err != nil {
				return models.InstallationProgressMsg{
					Step:    m.steps[index],
					Current: index + 1,
					Total:   m.totalSteps,
					Log:     fmt.Sprintf("Error: %v", err),
				}
			}
			
			return models.InstallationProgressMsg{
				Step:    m.steps[index],
				Current: index + 1,
				Total:   m.totalSteps,
				Log:     "Herramientas de desarrollo instaladas correctamente",
			}
		}
		
	case 5: // Configurando idioma español
		return func() tea.Msg {
			err := m.installer.SetupSpanishLanguage()
			if err != nil {
				return models.InstallationProgressMsg{
					Step:    m.steps[index],
					Current: index + 1,
					Total:   m.totalSteps,
					Log:     fmt.Sprintf("Error: %v", err),
				}
			}
			
			return models.InstallationProgressMsg{
				Step:    m.steps[index],
				Current: index + 1,
				Total:   m.totalSteps,
				Log:     "Idioma español configurado correctamente",
			}
		}
		
	case 6: // Instalando Node.js y Vite
		return func() tea.Msg {
			err := m.installer.InstallNodeDependencies()
			if err != nil {
				return models.InstallationProgressMsg{
					Step:    m.steps[index],
					Current: index + 1,
					Total:   m.totalSteps,
					Log:     fmt.Sprintf("Error: %v", err),
				}
			}
			
			return models.InstallationProgressMsg{
				Step:    m.steps[index],
				Current: index + 1,
				Total:   m.totalSteps,
				Log:     "Node.js y Vite instalados correctamente",
			}
		}
		
	case 7: // Compilando assets
		return func() tea.Msg {
			err := m.installer.CompileAssets()
			if err != nil {
				return models.InstallationProgressMsg{
					Step:    m.steps[index],
					Current: index + 1,
					Total:   m.totalSteps,
					Log:     fmt.Sprintf("Error: %v", err),
				}
			}
			
			return models.InstallationProgressMsg{
				Step:    m.steps[index],
				Current: index + 1,
				Total:   m.totalSteps,
				Log:     "Assets compilados correctamente",
			}
		}
		
	case 8: // Inicializando Git
		return func() tea.Msg {
			err := m.installer.InitializeGit()
			if err != nil {
				return models.InstallationProgressMsg{
					Step:    m.steps[index],
					Current: index + 1,
					Total:   m.totalSteps,
					Log:     fmt.Sprintf("Error: %v", err),
				}
			}
			
			return models.InstallationProgressMsg{
				Step:    m.steps[index],
				Current: index + 1,
				Total:   m.totalSteps,
				Log:     "Git inicializado y commit creado correctamente",
			}
		}
		
	case 9: // Iniciando servidor
		return func() tea.Msg {
			err := m.installer.StartServer()
			if err != nil {
				return models.InstallationProgressMsg{
					Step:    m.steps[index],
					Current: index + 1,
					Total:   m.totalSteps,
					Log:     fmt.Sprintf("Error: %v", err),
				}
			}
			
			return tea.Sequence(
				func() tea.Msg {
					return models.InstallationProgressMsg{
						Step:    m.steps[index],
						Current: index + 1,
						Total:   m.totalSteps,
						Log:     "Servidor Laravel iniciado correctamente",
					}
				},
				func() tea.Msg {
					return models.InstallationCompletedMsg{
						Success:    true,
						ProjectDir: m.installer.GetProjectDir(),
						ServerURL:  "http://127.0.0.1:8000",
					}
				},
			)
		}
		
	default:
		return func() tea.Msg {
			return models.InstallationCompletedMsg{
				Success:    true,
				ProjectDir: m.installer.GetProjectDir(),
				ServerURL:  "http://127.0.0.1:8000",
			}
		}
	}
}