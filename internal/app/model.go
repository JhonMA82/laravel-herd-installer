package app

import (
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/progress"
	"github.com/charmbracelet/bubbles/viewport"
	"github.com/charmbracelet/bubbles/table"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/tu-usuario/laravel-herd-installer/internal/models"
	"github.com/tu-usuario/laravel-herd-installer/internal/ui/pages"
)

// MainModel representa el modelo principal de la aplicación
type MainModel struct {
	state models.AppState
	
	// Páginas de la aplicación
	welcomePage       pages.WelcomeModel
	dependenciesPage  pages.DependenciesModel
	projectConfigPage pages.ProjectConfigModel
	filamentConfigPage pages.FilamentConfigModel
	installationPage  pages.InstallationModel
	completionPage    pages.CompletionModel
	
	// Componentes de UI compartidos
	textInput textinput.Model
	list      list.Model
	spinner   spinner.Model
	progress  progress.Model
	viewport  viewport.Model
	table     table.Model
	
	// Configuración del proyecto
	projectName     string
	starterKit      string
	filamentUser    models.FilamentUser
	
	// Estado de las dependencias
	dependencies    models.DependenciesStatus
	
	// Logs y mensajes
	logs            []string
	currentStep     string
	error           error
	
	// Ancho y alto de la terminal
	width           int
	height          int
}

// NewMainModel crea un nuevo modelo principal
func NewMainModel() MainModel {
	// Inicializar spinner
	sp := spinner.New()
	sp.Spinner = spinner.Dot
	
	// Inicializar barra de progreso
	pr := progress.New(progress.WithDefaultGradient())
	
	// Inicializar viewport
	vp := viewport.New(0, 0)
	
	// Inicializar tabla
	columns := []table.Column{
		{Title: "Dependencia", Width: 20},
		{Title: "Estado", Width: 10},
		{Title: "Versión", Width: 15},
	}
	
	t := table.New(
		columns,
		[]table.Row{}, // Se llenará dinámicamente
		table.WithStyles(table.DefaultStyles()),
		table.WithFocused(true),
		table.WithHeight(4),
	)
	
	return MainModel{
		state:             models.WelcomeState,
		welcomePage:       pages.NewWelcomeModel(),
		dependenciesPage:  pages.NewDependenciesModel(),
		projectConfigPage: pages.NewProjectConfigModel(),
		filamentConfigPage: pages.NewFilamentConfigModel(),
		installationPage:  pages.NewInstallationModel("", "", models.FilamentUser{}),
		completionPage:    pages.NewCompletionModel("", "", ""),
		spinner:           sp,
		progress:          pr,
		viewport:          vp,
		table:             t,
		filamentUser:      models.FilamentUser{},
		dependencies:      models.DependenciesStatus{},
		logs:              []string{},
		currentStep:       "",
		error:             nil,
		width:             80,
		height:            24,
	}
}

// Init inicializa el modelo
func (m MainModel) Init() tea.Cmd {
	// Inicializar según el estado actual
	switch m.state {
	case models.WelcomeState:
		return m.welcomePage.Init()
	case models.CheckDependenciesState:
		return m.dependenciesPage.Init()
	case models.ProjectConfigState:
		return m.projectConfigPage.Init()
	case models.FilamentConfigState:
		return m.filamentConfigPage.Init()
	case models.InstallationState:
		return m.installationPage.Init()
	case models.CompletionState:
		return m.completionPage.Init()
	default:
		return nil
	}
}

// Update maneja las actualizaciones del modelo
func (m MainModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	
	// Manejar cambios de estado
	switch stateMsg := msg.(type) {
	case models.StateChangedMsg:
		m.state = stateMsg.NewState
		return m, m.Init()
	}
	
	// Manejar mensajes específicos de cada estado
	switch m.state {
	case models.WelcomeState:
		newModel, cmd := m.welcomePage.Update(msg)
		if welcomeModel, ok := newModel.(pages.WelcomeModel); ok {
			m.welcomePage = welcomeModel
		}
		return m, cmd
	case models.CheckDependenciesState:
		newModel, cmd := m.dependenciesPage.Update(msg)
		if depsModel, ok := newModel.(pages.DependenciesModel); ok {
			m.dependenciesPage = depsModel
		}
		return m, cmd
	case models.ProjectConfigState:
		newModel, cmd := m.projectConfigPage.Update(msg)
		if configModel, ok := newModel.(pages.ProjectConfigModel); ok {
			m.projectConfigPage = configModel
		}
		if configMsg, ok := msg.(models.ProjectConfiguredMsg); ok {
			m.projectName = configMsg.ProjectName
			m.starterKit = configMsg.StarterKit
			m.state = models.FilamentConfigState
			return m, m.Init()
		}
		return m, cmd
	case models.FilamentConfigState:
		newModel, cmd := m.filamentConfigPage.Update(msg)
		if filamentModel, ok := newModel.(pages.FilamentConfigModel); ok {
			m.filamentConfigPage = filamentModel
		}
		if configMsg, ok := msg.(models.FilamentConfiguredMsg); ok {
			m.filamentUser = configMsg.User
			m.installationPage = pages.NewInstallationModel(m.projectName, m.starterKit, m.filamentUser)
			m.state = models.InstallationState
			return m, m.Init()
		}
		return m, cmd
	case models.InstallationState:
		newModel, cmd := m.installationPage.Update(msg)
		if installModel, ok := newModel.(pages.InstallationModel); ok {
			m.installationPage = installModel
		}
		if completeMsg, ok := msg.(models.InstallationCompletedMsg); ok {
			if completeMsg.Success {
				m.completionPage = pages.NewCompletionModel(m.projectName, completeMsg.ProjectDir, completeMsg.ServerURL)
				m.state = models.CompletionState
				return m, m.Init()
			}
		}
		return m, cmd
	case models.CompletionState:
		newModel, cmd := m.completionPage.Update(msg)
		if completionModel, ok := newModel.(pages.CompletionModel); ok {
			m.completionPage = completionModel
		}
		return m, cmd
	}
	
	// Manejar mensajes comunes
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
		}
		
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
	}
	
	return m, cmd
}

// View renderiza la vista del modelo
func (m MainModel) View() string {
	// Renderizar según el estado actual
	switch m.state {
	case models.WelcomeState:
		return m.welcomePage.View()
	case models.CheckDependenciesState:
		return m.dependenciesPage.View()
	case models.ProjectConfigState:
		return m.projectConfigPage.View()
	case models.FilamentConfigState:
		return m.filamentConfigPage.View()
	case models.InstallationState:
		return m.installationPage.View()
	case models.CompletionState:
		return m.completionPage.View()
	default:
		return "Estado no implementado"
	}
}