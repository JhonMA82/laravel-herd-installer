package models

// StateChangedMsg se envía cuando cambia el estado de la aplicación
type StateChangedMsg struct {
	NewState AppState
}

// DependenciesCheckedMsg se envía cuando se completó la verificación de dependencias
type DependenciesCheckedMsg struct {
	Status DependenciesStatus
	Error  error
}

// ProjectConfiguredMsg se envía cuando se completó la configuración del proyecto
type ProjectConfiguredMsg struct {
	ProjectName string
	StarterKit  string
	Error       error
}

// FilamentConfiguredMsg se envía cuando se completó la configuración de Filament
type FilamentConfiguredMsg struct {
	User  FilamentUser
	Error error
}

// InstallationProgressMsg se envía durante el proceso de instalación
type InstallationProgressMsg struct {
	Step    string
	Current int
	Total   int
	Log     string
}

// InstallationCompletedMsg se envía cuando se completó la instalación
type InstallationCompletedMsg struct {
	Success    bool
	Error      error
	ProjectDir string
	ServerURL  string
}
