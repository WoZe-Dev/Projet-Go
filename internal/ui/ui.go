// Package ui contient l'affichage commun aux applications en ligne de commande (client et administration).
package ui

import (
	// Hors cours : huh (Charmbracelet, imposé par le sujet) affiche des formulaires dans le terminal.
	"charm.land/huh/v2"
	// Hors cours : lipgloss (Charmbracelet) met le texte en forme (couleurs).
	"charm.land/lipgloss/v2"
)

var (
	logoStyle    = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#EC5A13")) // orange leboncoin
	successStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("10"))                 // vert
	errorStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("9"))                  // rouge
)

// Logo affiche le titre de l'application en orange.
func Logo(title string) {
	lipgloss.Println(logoStyle.Render(title))
}

// Success affiche un message en vert.
func Success(message string) {
	lipgloss.Println(successStyle.Render("✔ " + message))
}

// Error affiche une erreur en rouge.
func Error(err error) {
	lipgloss.Println(errorStyle.Render("✘ " + err.Error()))
}

// Choose affiche un menu et retourne la valeur de l'option choisie.
// Hors cours : huh.Option[string] utilise les generics : [string] est le type de la valeur choisie.
func Choose(title string, options []huh.Option[string]) (string, error) {
	var choice string

	err := huh.NewForm(huh.NewGroup(
		huh.NewSelect[string]().Title(title).Options(options...).Value(&choice),
	)).Run()

	return choice, err
}
