package models

// OpenBrowserCmd es un comando para abrir el navegador
type OpenBrowserCmd struct {
	URL string
}

// InstallLaravelCmd es un comando para instalar Laravel
type InstallLaravelCmd struct {
	ProjectName  string
	StarterKit   string
	FilamentUser FilamentUser
}

// CheckDependenciesCmd es un comando para verificar las dependencias
type CheckDependenciesCmd struct{}

// CreateProjectCmd es un comando para crear un proyecto
type CreateProjectCmd struct {
	Name        string
	StarterKit  string
	FilamentUser FilamentUser
}

// InstallFilamentCmd es un comando para instalar Filament
type InstallFilamentCmd struct{}

// InstallDevToolsCmd es un comando para instalar herramientas de desarrollo
type InstallDevToolsCmd struct{}

// SetupLanguageCmd es un comando para configurar el idioma
type SetupLanguageCmd struct {
	Language string
}

// InstallNodePackagesCmd es un comando para instalar paquetes de Node.js
type InstallNodePackagesCmd struct {
	StarterKit string
}

// CompileAssetsCmd es un comando para compilar assets
type CompileAssetsCmd struct{}

// InitializeGitCmd es un comando para inicializar Git
type InitializeGitCmd struct{}

// StartServerCmd es un comando para iniciar el servidor
type StartServerCmd struct{}