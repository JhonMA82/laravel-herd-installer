package checker

import (
	"os/exec"
	"strings"

	"github.com/tu-usuario/laravel-herd-installer/internal/models"
)

// DependenciesChecker verifica las dependencias necesarias
type DependenciesChecker struct{}

// NewDependenciesChecker crea un nuevo verificador de dependencias
func NewDependenciesChecker() *DependenciesChecker {
	return &DependenciesChecker{}
}

// CheckDependencies verifica todas las dependencias necesarias
func (dc *DependenciesChecker) CheckDependencies() models.DependenciesStatus {
	status := models.DependenciesStatus{}
	
	// Verificar Laravel Herd
	if installed, version := dc.CheckHerd(); installed {
		status.HerdInstalled = true
		status.HerdVersion = version
	}
	
	// Verificar Node.js
	if installed, version := dc.CheckNode(); installed {
		status.NodeJsInstalled = true
		status.NodeJsVersion = version
	}
	
	// Verificar npm
	if installed, version := dc.CheckNpm(); installed {
		status.NpmInstalled = true
		status.NpmVersion = version
	}
	
	// Verificar Laravel Installer
	if installed := dc.CheckLaravelInstaller(); installed {
		status.LaravelInstaller = true
	}
	
	return status
}

// CheckHerd verifica si Laravel Herd está instalado
func (dc *DependenciesChecker) CheckHerd() (bool, string) {
	cmd := exec.Command("herd", "--version")
	output, err := cmd.Output()
	if err != nil {
		return false, ""
	}
	
	version := strings.TrimSpace(string(output))
	return true, version
}

// CheckNode verifica si Node.js está instalado
func (dc *DependenciesChecker) CheckNode() (bool, string) {
	cmd := exec.Command("node", "--version")
	output, err := cmd.Output()
	if err != nil {
		return false, ""
	}
	
	version := strings.TrimSpace(string(output))
	return true, version
}

// CheckNpm verifica si npm está instalado
func (dc *DependenciesChecker) CheckNpm() (bool, string) {
	cmd := exec.Command("npm", "--version")
	output, err := cmd.Output()
	if err != nil {
		return false, ""
	}
	
	version := strings.TrimSpace(string(output))
	return true, version
}

// CheckLaravelInstaller verifica si Laravel Installer está instalado
func (dc *DependenciesChecker) CheckLaravelInstaller() bool {
	cmd := exec.Command("laravel", "--version")
	err := cmd.Run()
	return err == nil
}

// CheckComposer verifica si Composer está instalado
func (dc *DependenciesChecker) CheckComposer() (bool, string) {
	cmd := exec.Command("composer", "--version")
	output, err := cmd.Output()
	if err != nil {
		return false, ""
	}
	
	// Extraer la versión del output
	parts := strings.Split(string(output), " ")
	if len(parts) > 2 {
		version := strings.TrimSpace(parts[2])
		return true, version
	}
	
	return true, strings.TrimSpace(string(output))
}

// CheckPHP verifica si PHP está instalado
func (dc *DependenciesChecker) CheckPHP() (bool, string) {
	cmd := exec.Command("php", "--version")
	output, err := cmd.Output()
	if err != nil {
		return false, ""
	}
	
	// Extraer la versión del output
	parts := strings.Split(string(output), " ")
	if len(parts) > 1 {
		version := strings.TrimSpace(parts[1])
		return true, version
	}
	
	return true, strings.TrimSpace(string(output))
}

// CheckGit verifica si Git está instalado
func (dc *DependenciesChecker) CheckGit() (bool, string) {
	cmd := exec.Command("git", "--version")
	output, err := cmd.Output()
	if err != nil {
		return false, ""
	}
	
	// Extraer la versión del output
	parts := strings.Split(string(output), " ")
	if len(parts) > 2 {
		version := strings.TrimSpace(parts[2])
		return true, version
	}
	
	return true, strings.TrimSpace(string(output))
}

// GetMissingDependencies devuelve una lista de las dependencias faltantes
func (dc *DependenciesChecker) GetMissingDependencies(status models.DependenciesStatus) []string {
	var missing []string
	
	if !status.HerdInstalled {
		missing = append(missing, "Laravel Herd")
	}
	
	if !status.NodeJsInstalled {
		missing = append(missing, "Node.js")
	}
	
	if !status.NpmInstalled {
		missing = append(missing, "npm")
	}
	
	if !status.LaravelInstaller {
		missing = append(missing, "Laravel Installer")
	}
	
	return missing
}

// AreAllDependenciesInstalled verifica si todas las dependencias están instaladas
func (dc *DependenciesChecker) AreAllDependenciesInstalled(status models.DependenciesStatus) bool {
	return status.HerdInstalled && 
		status.NodeJsInstalled && 
		status.NpmInstalled && 
		status.LaravelInstaller
}