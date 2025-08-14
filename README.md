# Laravel Herd Installer

Una aplicación de terminal (TUI) construida con Go y BubbleTea para instalar proyectos Laravel con Filament de manera automatizada.

## Características

- ✅ Verificación automática de dependencias (Laravel Herd, Node.js, npm, Laravel Installer)
- ✅ Interfaz de usuario interactiva y amigable
- ✅ Soporte para múltiples starter kits (React, Vue, Livewire)
- ✅ Instalación automatizada de Laravel y Filament
- ✅ Configuración de usuario Filament
- ✅ Instalación de herramientas de desarrollo (Larastan, Laravel Pint, Rector, Laravel Debugbar, Laravel Lang)
- ✅ Configuración de idioma español
- ✅ Inicialización de Git con commit inicial
- ✅ Inicio automático del servidor Laravel
- ✅ Apertura automática del navegador en el panel de administración

## Requisitos

- Go 1.21 o superior
- Laravel Herd instalado
- Node.js y npm instalados
- Laravel Installer instalado

## Instalación

### Clonar el repositorio

```bash
git clone https://github.com/tu-usuario/laravel-herd-installer.git
cd laravel-herd-installer
```

### Instalar dependencias

```bash
go mod tidy
```

### Compilar la aplicación

```bash
make build
```

### Instalar la aplicación (opcional)

```bash
make install
```

## Uso

### Ejecutar la aplicación

```bash
make run
```

O si lo instalaste:

```bash
laravel-herd-installer
```

### Navegación

- **Flechas arriba/abajo** o **j/k**: Navegar entre opciones
- **Enter**: Seleccionar opción o continuar
- **q** o **Ctrl+C**: Salir de la aplicación

## Desarrollo

### Estructura del proyecto

```
laravel-herd-installer/
├── go.mod
├── go.sum
├── main.go
├── Makefile
├── README.md
├── .gitignore
├── internal/
│   ├── app/           # Lógica principal de la aplicación
│   ├── config/        # Configuración de la aplicación
│   ├── ui/            # Componentes de la interfaz de usuario
│   ├── installer/     # Lógica de instalación
│   ├── checker/       # Lógica de verificación de dependencias
│   ├── utils/         # Funciones utilitarias
│   └── models/        # Modelos y mensajes de la aplicación
├── pkg/               # Paquetes públicos
├── assets/            # Recursos estáticos
├── scripts/           # Scripts de construcción e instalación
├── test/              # Pruebas
└── docs/              # Documentación
```

### Comandos de desarrollo

```bash
# Ejecutar la aplicación en modo desarrollo
make dev

# Formatear el código
make format

# Ejecutar pruebas
make test

# Ejecutar linter
make lint

# Limpiar archivos de construcción
make clean
```

## Construir para diferentes sistemas operativos

```bash
# Windows
make build-windows

# Linux
make build-linux

# macOS
make build-macos

# Todos los sistemas operativos
make build-all
```

## Contribuir

1. Haz un fork del proyecto
2. Crea una rama para tu feature (`git checkout -b feature/amazing-feature`)
3. Haz commit de tus cambios (`git commit -m 'Add some amazing feature'`)
4. Haz push a la rama (`git push origin feature/amazing-feature`)
5. Abre un Pull Request

## Licencia

Este proyecto está bajo la Licencia MIT - mira el archivo [LICENSE](LICENSE) para detalles.

## Agradecimientos

- [BubbleTea](https://github.com/charmbracelet/bubbletea) - Un framework para construir aplicaciones de terminal en Go
- [Laravel](https://laravel.com/) - El framework PHP para artesanos web
- [Filament](https://filamentphp.com/) - Un elegante conjunto de herramientas para Laravel