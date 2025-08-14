# Define colores
$host.ui.RawUI.BackgroundColor = "Black"
$yellow = "`e[33m"
$green = "`e[32m"
$red = "`e[31m"
$blue = "`e[34m"
$reset = "`e[0m"

# Función para mostrar mensajes coloridos con icono de check
function Show-Message {
    param (
        [string]$Message,
        [string]$Color,
        [bool]$WithCheck = $false
    )
    if ($WithCheck) {
        Write-Host "$($Color)$Message ✓$($reset)"
    }
    else {
        Write-Host "$($Color)$Message$($reset)"
    }
}

# Función para verificar si Laravel Herd está instalado
function Test-HerdInstalled {
    Show-Message "Verificando si Laravel Herd está instalado..." $yellow
    try {
        $herdVersion = herd --version 2>$null
        if ($herdVersion) {
            Show-Message "Laravel Herd está instalado: $herdVersion" $green $true
            return $true
        }
        return $false
    }
    catch {
        return $false
    }
}

# Función para obtener el directorio de Herd
function Get-HerdDirectory {
    $userProfile = $env:USERPROFILE
    $herdDirectory = Join-Path -Path $userProfile -ChildPath "Herd"
    
    if (Test-Path -Path $herdDirectory) {
        return $herdDirectory
    }
    
    # Si no existe, crear el directorio
    try {
        New-Item -ItemType Directory -Path $herdDirectory -Force | Out-Null
        return $herdDirectory
    }
    catch {
        Show-Message "No se pudo crear el directorio de Herd: $herdDirectory" $red
        exit 1
    }
}

# Función para verificar si Node.js y npm están instalados
function Test-NodeJsInstalled {
    Show-Message "Verificando si Node.js y npm están instalados..." $yellow
    try {
        $nodeVersion = node --version 2>$null
        $npmVersion = npm --version 2>$null
        
        if ($nodeVersion -and $npmVersion) {
            Show-Message "Node.js está instalado: $nodeVersion" $green $true
            Show-Message "npm está instalado: $npmVersion" $green $true
            return $true
        }
        return $false
    }
    catch {
        return $false
    }
}

# Función para instalar Vite
function Install-Vite {
    Show-Message "Instalando Vite..." $blue
    
    try {
        # Verificar si package.json existe
        if (-not (Test-Path -Path "package.json")) {
            Show-Message "No se encontró package.json. Inicializando npm..." $yellow
            npm init -y
        }
        
        # Instalar Vite como dependencia de desarrollo
        npm install vite --save-dev
        Show-Message "Vite instalado correctamente." $green $true
        return $true
    }
    catch {
        Show-Message "Error al instalar Vite." $red
        return $false
    }
}

# Función para instalar paquetes Node.js según el starter kit
function Install-NodePackages {
    param (
        [string]$StarterKit
    )
    
    Show-Message "Instalando paquetes Node.js para el starter kit seleccionado..." $blue
    
    try {
        # Instalar dependencias básicas de Laravel
        npm install
        
        # Instalar dependencias específicas según el starter kit
        switch ($StarterKit) {
            "--react" {
                Show-Message "Instalando dependencias adicionales para React..." $blue
                npm install @vitejs/plugin-react --save-dev
            }
            "--vue" {
                Show-Message "Instalando dependencias adicionales para Vue..." $blue
                npm install @vitejs/plugin-vue --save-dev
            }
            "--livewire" {
                Show-Message "Instalando dependencias adicionales para Livewire..." $blue
                npm install alpinejs --save
            }
        }
        
        Show-Message "Paquetes Node.js instalados correctamente." $green $true
        return $true
    }
    catch {
        Show-Message "Error al instalar paquetes Node.js." $red
        return $false
    }
}

# Función para seleccionar el starter kit
function Select-StarterKit {
    Write-Host "$($blue)Selecciona el starter kit que deseas instalar:$($reset)"
    Write-Host "$($yellow)1. React Starter Kit$($reset)"
    Write-Host "$($yellow)2. Vue Starter Kit$($reset)"
    Write-Host "$($yellow)3. Livewire Starter Kit$($reset)"
    
    $selection = $null
    while ($selection -notin @("1", "2", "3")) {
        $selection = Read-Host -Prompt "Introduce el número de tu elección (1-3)"
        
        if ($selection -notin @("1", "2", "3")) {
            Show-Message "Selección no válida. Por favor, introduce 1, 2 o 3." $red
        }
    }
    
    switch ($selection) {
        "1" { 
            Show-Message "Has seleccionado React Starter Kit" $green $true
            return "--react" 
        }
        "2" { 
            Show-Message "Has seleccionado Vue Starter Kit" $green $true
            return "--vue" 
        }
        "3" { 
            Show-Message "Has seleccionado Livewire Starter Kit" $green $true
            return "--livewire" 
        }
    }
}

# Verificar si Laravel Herd está instalado
if (-not (Test-HerdInstalled)) {
    Show-Message "Laravel Herd no está instalado. Por favor, instala Laravel Herd antes de continuar." $red
    exit 1
}

# Obtener el directorio de Herd
$herdDirectory = Get-HerdDirectory
Show-Message "Usando directorio de Herd: $herdDirectory" $blue

# Cambiar al directorio de Herd
Set-Location -Path $herdDirectory

# Solicitar el nombre del proyecto
$projectName = Read-Host -Prompt "Introduce el nombre de tu proyecto Laravel"

# Seleccionar el starter kit
$starterKit = Select-StarterKit

# Solicitar datos del usuario Filament
$filamentUserName = Read-Host -Prompt "Introduce el nombre del usuario Filament"
$filamentUserEmail = Read-Host -Prompt "Introduce el correo electrónico del usuario Filament"
$filamentUserPassword = Read-Host -Prompt "Introduce la contraseña del usuario Filament"

# Verificar si Laravel Installer está instalado
Show-Message "Verificando si Laravel Installer está instalado..." $yellow
$laravelInstaller = Get-Command laravel -ErrorAction SilentlyContinue

if (-not $laravelInstaller) {
    Show-Message "Laravel Installer no está instalado. Instalando Laravel Installer..." $yellow
    try {
        composer global require laravel/installer 
        Show-Message "Laravel Installer instalado correctamente." $green $true
    }
    catch {
        Show-Message "Error al instalar Laravel Installer. Asegúrate de tener Composer instalado." $red
        exit 1
    }
}
else {
    Show-Message "Laravel Installer ya está instalado." $green $true
}

# Crear un nuevo proyecto Laravel con el starter kit seleccionado, soporte para SQLite, Git, Pest y sin interacción
Show-Message "Creando un nuevo proyecto Laravel llamado $projectName con el starter kit seleccionado..." $blue

try {
    laravel new $projectName $starterKit --database=sqlite --git --pest --no-interaction -q
    Show-Message "Proyecto Laravel '$projectName' creado exitosamente." $green $true
}
catch {
    Show-Message "Error al crear el proyecto Laravel." $red
    exit 1
}

# Cambiar al directorio del proyecto
Set-Location -Path $projectName

# Instalar Filament PHP
Show-Message "Instalando Filament PHP con todas sus dependencias..." $blue

try {
    composer require filament/filament --with-all-dependencies --no-interaction -q
    Show-Message "Filament PHP instalado correctamente." $green $true
}
catch {
    Show-Message "Error al instalar Filament PHP." $red
    exit 1
}

# Ejecutar comando de instalación de Filament
Show-Message "Ejecutando la instalación de Filament PHP con paneles..." $blue

try {
    php artisan filament:install --panels -n -q
    Show-Message "Filament PHP configurado correctamente." $green $true
}
catch {
    Show-Message "Error al configurar Filament PHP." $red
    exit 1
}

# Crear el usuario Filament con los datos solicitados
Show-Message "Creando un usuario Filament con los datos proporcionados..." $blue

try {
    php artisan make:filament-user --name="$filamentUserName" --email="$filamentUserEmail" --password="$filamentUserPassword"
    Show-Message "Usuario Filament creado exitosamente: Nombre=$filamentUserName, Email=$filamentUserEmail" $green
}
catch {
    Show-Message "Error al crear el usuario Filament." $red
    exit 1
}

try {
    Show-Message "Creando Resource usuario de Filament..." $blue
    php artisan make:filament-resource User --generate -n -q
    Show-Message "Resource usuario de Filament creado correctamente." $green $true
}
catch {
    Show-Message "No se pudo crear el usuario de Filament. Verifica que PHP esté instalado y configurado correctamente." $red
    exit 1
}

# Instalar herramientas de desarrollo
Show-Message "Instalando herramientas de desarrollo..." $blue

# Instalar Larastan para análisis estático
try {
    Show-Message "Instalando Larastan para análisis estático..." $blue
    composer require larastan/larastan --dev --no-interaction -q
    Show-Message "Larastan instalado correctamente." $green $true
}
catch {
    Show-Message "Error al instalar Larastan." $red
    exit 1
}

# Instalar Laravel Pint para corrección de estilo de código
try {
    Show-Message "Instalando Laravel Pint para corrección de estilo de código..." $blue
    composer require laravel/pint --dev --no-interaction -q
    Show-Message "Laravel Pint instalado correctamente." $green $true
}
catch {
    Show-Message "Error al instalar Laravel Pint." $red
    exit 1
}

# Instalar Rector para refactorización automatizada
try {
    Show-Message "Instalando Rector para refactorización automatizada..." $blue
    composer require rector/rector --dev --no-interaction -q
    Show-Message "Rector instalado correctamente." $green $true
}
catch {
    Show-Message "Error al instalar Rector." $red
    exit 1
}

# Instalar Laravel Debugbar para insights de desarrollo
try {
    Show-Message "Instalando Laravel Debugbar para insights de desarrollo..." $blue
    composer require barryvdh/laravel-debugbar --dev --no-interaction -q
    Show-Message "Laravel Debugbar instalado correctamente." $green $true
}
catch {
    Show-Message "Error al instalar Laravel Debugbar." $red
    exit 1
}

# Instalar Laravel Lang
Show-Message "Instalando Laravel Lang..." $blue

try {
    composer require laravel-lang/common --dev --no-interaction -q
    Show-Message "Laravel Lang instalado correctamente." $green $true
}
catch {
    Show-Message "Error al instalar Laravel Lang." $red
    exit 1
}

# Verificar si Node.js y npm están instalados
if (-not (Test-NodeJsInstalled)) {
    Show-Message "Node.js y/o npm no están instalados. Por favor, instala Node.js y npm antes de continuar." $red
    exit 1
}

# Instalar Vite
if (-not (Install-Vite)) {
    Show-Message "No se pudo instalar Vite. Continuando con el resto del proceso..." $yellow
}

# Instalar paquetes Node.js según el starter kit seleccionado
if (-not (Install-NodePackages -StarterKit $starterKit)) {
    Show-Message "No se pudieron instalar los paquetes Node.js. Continuando con el resto del proceso..." $yellow
}

# Ejecutar npm install y npm run build según la documentación
Show-Message "Ejecutando npm install y npm run build..." $blue

try {
    npm install
    Show-Message "Dependencias Node.js instaladas correctamente." $green $true
    
    npm run build
    Show-Message "Assets compilados correctamente con Vite." $green $true
}
catch {
    Show-Message "Error durante la instalación o compilación de assets. Continuando con el resto del proceso..." $yellow
}

# Agregar el idioma español
Show-Message "Agregando el idioma español..." $blue

try {
    php artisan lang:add es -n -q
    Show-Message "Idioma español agregado correctamente." $green $true
}
catch {
    Show-Message "Error al agregar el idioma español." $red
    exit 1
}

# Actualizar las traducciones
Show-Message "Actualizando las traducciones..." $blue

try {
    php artisan lang:update -q -n
    Show-Message "Traducciones actualizadas correctamente." $green $true
}
catch {
    Show-Message "Error al actualizar las traducciones." $red
    exit 1
}

# Configurar el idioma español en el archivo .env
Show-Message "Configurando el idioma español en el archivo .env..." $blue

try {
    $envContent = Get-Content -Path ".env" -Raw
    $envContent = $envContent -replace "APP_LOCALE=en", "APP_LOCALE=es"
    $envContent | Set-Content -Path ".env"
    Show-Message "Idioma español configurado correctamente en el archivo .env." $green $true
}
catch {
    Show-Message "Error al configurar el idioma español en el archivo .env." $red
    exit 1
}

# Inicializar Git y hacer commit
Show-Message "Inicializando repositorio Git y haciendo commit..." $blue

try {
    git add .
    git commit -m "✨ Filament Instalado: Configuración inicial con starter kit, herramientas de desarrollo, Vite, paquetes Node.js y usuario Filament"
    Show-Message "Commit creado exitosamente en Git." $green $true
}
catch {
    Show-Message "Error al realizar el commit en Git." $red
    exit 1
}

# Ejecutar php artisan serve
Show-Message "Iniciando el servidor con php artisan serve..." $blue

try {
    Start-Process powershell -ArgumentList "php artisan serve" -NoNewWindow
    Show-Message "Servidor Laravel iniciado correctamente." $green $true
}
catch {
    Show-Message "Error al iniciar el servidor Laravel." $red
    exit 1
}

# Contador regresivo de 5 segundos
for ($i = 5; $i -ge 1; $i--) {
    Show-Message "Redirigiendo en $i segundos..." $yellow
    Start-Sleep -Seconds 1
}

# Abrir navegador con la dirección del panel admin
Show-Message "Abriendo el navegador en http://127.0.0.1:8000/admin..." $blue
Start-Process "http://127.0.0.1:8000/admin"