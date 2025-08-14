package styles

import (
	"github.com/charmbracelet/lipgloss"
)

// Estilos generales
var (
	// Título principal
	titleStyle = lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#FAFAFA")).
		Background(lipgloss.Color("#7D56F4")).
		Padding(0, 2).
		Margin(1, 0)

	// Subtítulo
	subtitleStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#DFDFDF")).
		Italic(true)

	// Mensajes de error
	errorStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#FF5555")).
		Bold(true)

	// Mensajes de éxito
	successStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#50FA7B")).
		Bold(true)

	// Mensajes informativos
	infoStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#8BE9FD"))

	// Mensajes de advertencia
	warningStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#FFB86C")).
		Bold(true)
)

// Estilos para componentes de entrada
var (
	// Campo de entrada de texto
	inputStyle = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("#7D56F4")).
		Padding(0, 1)

	// Campo de entrada de texto enfocado
	inputFocusedStyle = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("#BD93F9")).
		Padding(0, 1)

	// Etiqueta para campos de entrada
	labelStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#F8F8F2")).
		Bold(true)
)

// Estilos para listas
var (
	// Título de lista
	listTitleStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#F8F8F2")).
		Bold(true).
		MarginBottom(1)

	// Item de lista seleccionado
	listSelectedItemStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#50FA7B")).
		Bold(true)

	// Item de lista no seleccionado
	listItemStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#F8F8F2"))
)

// Estilos para spinner y progreso
var (
	// Spinner
	spinnerStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#BD93F9"))

	// Barra de progreso
	progressStyle = lipgloss.NewStyle().
		Width(40).
		Foreground(lipgloss.Color("#BD93F9"))

	// Porcentaje de progreso
	progressPercentStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#F8F8F2"))
)

// Estilos para tablas
var (
	// Encabezado de tabla
	tableHeaderStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#BD93F9")).
		Bold(true)

	// Celda de tabla
	tableCellStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#F8F8F2"))

	// Celda de tabla seleccionada
	tableSelectedCellStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#50FA7B")).
		Bold(true)
)

// Estilos para botones
var (
	// Botón normal
	buttonStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#F8F8F2")).
		Background(lipgloss.Color("#6272A4")).
		Padding(0, 2).
		Margin(0, 1)

	// Botón enfocado
	buttonFocusedStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#282A36")).
		Background(lipgloss.Color("#50FA7B")).
		Padding(0, 2).
		Margin(0, 1)

	// Botón deshabilitado
	buttonDisabledStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#6272A4")).
		Background(lipgloss.Color("#44475A")).
		Padding(0, 2).
		Margin(0, 1)
)

// Estilos para ayuda
var (
	// Tecla de ayuda
	helpKeyStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#BD93F9")).
		Bold(true)

	// Descripción de ayuda
	helpDescStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#6272A4"))
)

// Estilos para logs
var (
	// Log de información
	logInfoStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#8BE9FD"))

	// Log de éxito
	logSuccessStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#50FA7B"))

	// Log de advertencia
	logWarningStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#FFB86C"))

	// Log de error
	logErrorStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#FF5555"))
)

// Estilos para paginación
var (
	// Página actual
	paginationCurrentStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#50FA7B")).
		Bold(true)

	// Página no actual
	paginationPageStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#6272A4"))
)

// Estilos para viewport
var (
	// Viewport
	viewportStyle = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("#44475A")).
		Padding(0, 1)
)

// Funciones auxiliares para estilos

// GetStatusStyle devuelve el estilo según el estado
func GetStatusStyle(status string) lipgloss.Style {
	switch status {
	case "✓", "OK", "INSTALADO":
		return successStyle
	case "✗", "ERROR", "NO INSTALADO":
		return errorStyle
	case "⚠", "ADVERTENCIA":
		return warningStyle
	default:
		return infoStyle
	}
}

// GetInputStyle devuelve el estilo para el input según si está enfocado
func GetInputStyle(focused bool) lipgloss.Style {
	if focused {
		return inputFocusedStyle
	}
	return inputStyle
}

// GetButtonStyle devuelve el estilo para el botón según su estado
func GetButtonStyle(focused, enabled bool) lipgloss.Style {
	if !enabled {
		return buttonDisabledStyle
	}
	if focused {
		return buttonFocusedStyle
	}
	return buttonStyle
}

// GetLogStyle devuelve el estilo para el log según su tipo
func GetLogStyle(logType string) lipgloss.Style {
	switch logType {
	case "INFO":
		return logInfoStyle
	case "SUCCESS":
		return logSuccessStyle
	case "WARNING":
		return logWarningStyle
	case "ERROR":
		return logErrorStyle
	default:
		return lipgloss.NewStyle()
	}
}