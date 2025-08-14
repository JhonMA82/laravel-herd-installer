package installer

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/tu-usuario/laravel-herd-installer/internal/models"
)

// Installer maneja la instalación de Laravel y sus dependencias
type Installer struct {
	projectName  string
	starterKit   string
	filamentUser models.FilamentUser
	herdDir      string
}

// NewInstaller crea un nuevo instalador
func NewInstaller(projectName, starterKit string, filamentUser models.FilamentUser) *Installer {
	return &Installer{
		projectName:  projectName,
		starterKit:   starterKit,
		filamentUser: filamentUser,
		herdDir:      getHerdDirectory(),
	}
}

// InstallProject instala el proyecto Laravel completo
func (i *Installer) InstallProject() error {
	// Cambiar al directorio de Herd
	if err := os.Chdir(i.herdDir); err != nil {
		return fmt.Errorf("error al cambiar al directorio de Herd: %v", err)
	}

	// Verificar e instalar Laravel Installer si es necesario
	if err := i.EnsureLaravelInstaller(); err != nil {
		return fmt.Errorf("error al verificar Laravel Installer: %v", err)
	}

	// Crear proyecto Laravel
	if err := i.CreateLaravelProject(); err != nil {
		return fmt.Errorf("error al crear el proyecto Laravel: %v", err)
	}

	// Cambiar al directorio del proyecto
	projectDir := filepath.Join(i.herdDir, i.projectName)
	if err := os.Chdir(projectDir); err != nil {
		return fmt.Errorf("error al cambiar al directorio del proyecto: %v", err)
	}

	// Instalar Filament
	if err := i.InstallFilament(); err != nil {
		return fmt.Errorf("error al instalar Filament: %v", err)
	}

	// Crear usuario Filament
	if err := i.CreateFilamentUser(); err != nil {
		return fmt.Errorf("error al crear usuario Filament: %v", err)
	}

	// Crear Resource usuario de Filament
	if err := i.CreateFilamentUserResource(); err != nil {
		return fmt.Errorf("error al crear Resource usuario de Filament: %v", err)
	}

	// Instalar herramientas de desarrollo
	if err := i.InstallDevTools(); err != nil {
		return fmt.Errorf("error al instalar herramientas de desarrollo: %v", err)
	}

	// Configurar idioma español
	if err := i.SetupSpanishLanguage(); err != nil {
		return fmt.Errorf("error al configurar idioma español: %v", err)
	}

	// Instalar Node.js y Vite
	if err := i.InstallNodeDependencies(); err != nil {
		return fmt.Errorf("error al instalar dependencias Node.js: %v", err)
	}

	// Compilar assets
	if err := i.CompileAssets(); err != nil {
		return fmt.Errorf("error al compilar assets: %v", err)
	}

	// Inicializar Git y hacer commit
	if err := i.InitializeGit(); err != nil {
		return fmt.Errorf("error al inicializar Git: %v", err)
	}

	return nil
}

// EnsureLaravelInstaller verifica e instala Laravel Installer si es necesario
func (i *Installer) EnsureLaravelInstaller() error {
	cmd := exec.Command("laravel", "--version")
	err := cmd.Run()
	
	if err != nil {
		// Laravel Installer no está instalado, instalarlo
		cmd := exec.Command("composer", "global", "require", "laravel/installer", "--no-interaction")
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("error al instalar Laravel Installer: %v", err)
		}
	}
	
	return nil
}

// CreateLaravelProject crea un nuevo proyecto Laravel
func (i *Installer) CreateLaravelProject() error {
	args := []string{"new", i.projectName, i.starterKit, "--database=sqlite", "--git", "--pest", "--no-interaction", "-q"}
	cmd := exec.Command("laravel", args...)
	
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("error al crear el proyecto Laravel: %v", err)
	}
	
	return nil
}

// InstallFilament instala Filament y sus dependencias
func (i *Installer) InstallFilament() error {
	// Instalar Filament
	cmd := exec.Command("composer", "require", "filament/filament", "--with-all-dependencies", "--no-interaction", "-q")
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("error al instalar Filament: %v", err)
	}
	
	// Ejecutar comando de instalación de Filament
	cmd = exec.Command("php", "artisan", "filament:install", "--panels", "-n", "-q")
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("error al configurar Filament: %v", err)
	}
	
	return nil
}

// CreateFilamentUser crea el usuario de Filament
func (i *Installer) CreateFilamentUser() error {
	args := []string{
		"make:filament-user",
		"--name=" + i.filamentUser.Name,
		"--email=" + i.filamentUser.Email,
		"--password=" + i.filamentUser.Password,
	}
	
	cmd := exec.Command("php", "artisan", args...)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("error al crear usuario Filament: %v", err)
	}
	
	return nil
}

// CreateFilamentUserResource crea el recurso de usuario para Filament
func (i *Installer) CreateFilamentUserResource() error {
	cmd := exec.Command("php", "artisan", "make:filament-resource", "User", "--generate", "-n", "-q")
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("error al crear Resource usuario de Filament: %v", err)
	}
	
	return nil
}

// InstallDevTools instala las herramientas de desarrollo
func (i *Installer) InstallDevTools() error {
	// Instalar Larastan
	cmd := exec.Command("composer", "require", "larastan/larastan", "--dev", "--no-interaction", "-q")
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("error al instalar Larastan: %v", err)
	}
	
	// Instalar Laravel Pint
	cmd = exec.Command("composer", "require", "laravel/pint", "--dev", "--no-interaction", "-q")
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("error al instalar Laravel Pint: %v", err)
	}
	
	// Instalar Rector
	cmd = exec.Command("composer", "require", "rector/rector", "--dev", "--no-interaction", "-q")
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("error al instalar Rector: %v", err)
	}
	
	// Instalar Laravel Debugbar
	cmd = exec.Command("composer", "require", "barryvdh/laravel-debugbar", "--dev", "--no-interaction", "-q")
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("error al instalar Laravel Debugbar: %v", err)
	}
	
	// Instalar Laravel Lang
	cmd = exec.Command("composer", "require", "laravel-lang/common", "--dev", "--no-interaction", "-q")
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("error al instalar Laravel Lang: %v", err)
	}
	
	return nil
}

// SetupSpanishLanguage configura el idioma español
func (i *Installer) SetupSpanishLanguage() error {
	// Agregar idioma español
	cmd := exec.Command("php", "artisan", "lang:add", "es", "-n", "-q")
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("error al agregar idioma español: %v", err)
	}
	
	// Actualizar traducciones
	cmd = exec.Command("php", "artisan", "lang:update", "-q", "-n")
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("error al actualizar traducciones: %v", err)
	}
	
	// Configurar idioma español en .env
	envFile, err := os.ReadFile(".env")
	if err != nil {
		return fmt.Errorf("error al leer archivo .env: %v", err)
	}
	
	envContent := string(envFile)
	envContent = strings.Replace(envContent, "APP_LOCALE=en", "APP_LOCALE=es", -1)
	
	err = os.WriteFile(".env", []byte(envContent), 0644)
	if err != nil {
		return fmt.Errorf("error al escribir archivo .env: %v", err)
	}
	
	return nil
}

// InstallNodeDependencies instala las dependencias de Node.js
func (i *Installer) InstallNodeDependencies() error {
	// Verificar si package.json existe
	if _, err := os.Stat("package.json"); os.IsNotExist(err) {
		// Inicializar npm
		cmd := exec.Command("npm", "init", "-y")
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("error al inicializar npm: %v", err)
		}
	}
	
	// Instalar Vite
	cmd := exec.Command("npm", "install", "vite", "--save-dev")
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("error al instalar Vite: %v", err)
	}
	
	// Instalar dependencias según el starter kit
	switch i.starterKit {
	case "--react":
		cmd = exec.Command("npm", "install", "@vitejs/plugin-react", "--save-dev")
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("error al instalar dependencias React: %v", err)
		}
	case "--vue":
		cmd = exec.Command("npm", "install", "@vitejs/plugin-vue", "--save-dev")
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("error al instalar dependencias Vue: %v", err)
		}
	case "--livewire":
		cmd = exec.Command("npm", "install", "alpinejs", "--save")
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("error al instalar dependencias Livewire: %v", err)
		}
	}
	
	// Instalar dependencias básicas de Laravel
	cmd = exec.Command("npm", "install")
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("error al instalar dependencias básicas: %v", err)
	}
	
	return nil
}

// CompileAssets compila los assets con Vite
func (i *Installer) CompileAssets() error {
	// Ejecutar npm run build
	cmd := exec.Command("npm", "run", "build")
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("error al compilar assets: %v", err)
	}
	
	return nil
}

// InitializeGit inicializa Git y hace commit
func (i *Installer) InitializeGit() error {
	// Inicializar repositorio Git
	cmd := exec.Command("git", "init")
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("error al inicializar Git: %v", err)
	}
	
	// Agregar archivos
	cmd = exec.Command("git", "add", ".")
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("error al agregar archivos a Git: %v", err)
	}
	
	// Hacer commit
	commitMessage := "✨ Filament Instalado: Configuración inicial con starter kit, herramientas de desarrollo, Vite, paquetes Node.js y usuario Filament"
	cmd = exec.Command("git", "commit", "-m", commitMessage)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("error al hacer commit en Git: %v", err)
	}
	
	return nil
}

// StartServer inicia el servidor Laravel
func (i *Installer) StartServer() error {
	// Iniciar servidor en segundo plano
	cmd := exec.Command("php", "artisan", "serve")
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("error al iniciar servidor Laravel: %v", err)
	}
	
	return nil
}

// GetProjectDir obtiene el directorio del proyecto
func (i *Installer) GetProjectDir() string {
	return filepath.Join(i.herdDir, i.projectName)
}

// getHerdDirectory obtiene el directorio de Herd
func getHerdDirectory() string {
	// Obtener directorio de usuario
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "./Herd" // Fallback
	}
	
	// Combinar con directorio de Herd
	herdDir := filepath.Join(homeDir, "Herd")
	
	// Verificar si existe, si no, crearlo
	if _, err := os.Stat(herdDir); os.IsNotExist(err) {
		os.MkdirAll(herdDir, 0755)
	}
	
	return herdDir
}