package models

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/progress"
	"github.com/charmbracelet/bubbles/viewport"
	"github.com/charmbracelet/bubbles/table"
	"github.com/tu-usuario/laravel-herd-installer/internal/ui/styles"
)

type AppState int

const (
	WelcomeState AppState = iota
	CheckDependenciesState
	ProjectConfigState
	FilamentConfigState
	InstallationState
	CompletionState
)

type MainModel struct {
	state AppState
	
	// Componentes de UI
	textInput textinput.Model
	list      list.Model
	spinner   spinner.Model
	progress  progress.Model
	viewport  viewport.Model
	table     table.Model
	
	// Configuración del proyecto
	projectName     string
	starterKit      string
	filamentUser    FilamentUser
	
	// Estado de las dependencias
	dependencies    DependenciesStatus
	
	// Logs y mensajes
	logs            []string
	currentStep     string
	error           error
	
	// Ancho y alto de la terminal
	width           int
	height          int
}

type FilamentUser struct {
	Name     string
	Email    string
	Password string
}

type DependenciesStatus struct {
	HerdInstalled    bool
	HerdVersion      string
	NodeJsInstalled  bool
	NodeJsVersion    string
	NpmInstalled     bool
	NpmVersion       string
	LaravelInstaller bool
}

// StarterKitItem representa un item en la lista de starter kits
type StarterKitItem struct {
	name        string
	description string
}

func (i StarterKitItem) Title() string       { return i.name }
func (i StarterKitItem) Description() string { return i.description }
func (i StarterKitItem) FilterValue() string { return i.name }

// InitialModel crea y devuelve el modelo inicial de la aplicación
func InitialModel() MainModel {
	// Inicializar spinner
	sp := spinner.New()
	sp.Spinner = spinner.Dot
	sp.Style = styles.SpinnerStyle
	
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
		state:         WelcomeState,
		spinner:       sp,
		progress:      pr,
		viewport:      vp,
		table:         t,
		filamentUser:  FilamentUser{},
		dependencies:  DependenciesStatus{},
		logs:          []string{},
		currentStep:   "",
		error:         nil,
		width:         80,
		height:        24,
	}
}