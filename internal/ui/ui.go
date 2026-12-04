// Package ui contient l'affichage commun aux applications en ligne de commande (client et administration) :
// couleurs et styles (theme.go), formulaires et messages (ce fichier).
package ui

import (
	// Hors cours : huh (Charmbracelet, imposé par le sujet) affiche des formulaires dans le terminal.
	"charm.land/huh/v2"
	// Hors cours : lipgloss (Charmbracelet) met le texte en forme (couleurs, cadres).
	"charm.land/lipgloss/v2"
)

// Banner affiche le titre de l'application dans un cadre orange, suivi d'un sous-titre en gris.
func Banner(title, subtitle string) {
	lipgloss.Println(BannerStyle.Render(LogoStyle.Render(title) + "  " + MutedStyle.Render(subtitle)))
}

// Success affiche un message en vert.
func Success(message string) {
	lipgloss.Println(SuccessStyle.Render("✔ " + message))
}

// Error affiche une erreur en rouge.
func Error(err error) {
	lipgloss.Println(ErrorStyle.Render("✘ " + err.Error()))
}

// RunForm affiche un formulaire huh avec le thème leboncoin et attend que l'utilisateur le valide.
// Chaque groupe est une page du formulaire.
func RunForm(groups ...*huh.Group) error {
	return huh.NewForm(groups...).WithTheme(Theme()).Run()
}

// Choose affiche un menu et retourne la valeur de l'option choisie.
// Hors cours : huh.Option[string] utilise les generics : [string] est le type de la valeur choisie.
func Choose(title string, options []huh.Option[string]) (string, error) {
	var choice string

	err := RunForm(huh.NewGroup(
		huh.NewSelect[string]().Title(title).Options(options...).Value(&choice),
	))

	return choice, err
}
