package ui

import (
	"charm.land/huh/v2"
	"charm.land/lipgloss/v2"
)

// Couleurs de l'application, partagées par le client et l'administration.
// Hors cours : lipgloss.Color accepte un code hexadécimal ("#EC5A13") ou un numéro de couleur du terminal ("10").
var (
	Orange = lipgloss.Color("#EC5A13") // orange leboncoin
	Amber  = lipgloss.Color("#FF8A4C") // orange clair
	Green  = lipgloss.Color("10")
	Red    = lipgloss.Color("9")
	Gray   = lipgloss.Color("8")
	White  = lipgloss.Color("#FFFFFF")
)

// Styles de texte communs. Un style lipgloss ne modifie pas le texte : Render retourne le texte mis en forme.
var (
	LogoStyle    = lipgloss.NewStyle().Bold(true).Foreground(Orange)
	MutedStyle   = lipgloss.NewStyle().Foreground(Gray)
	PriceStyle   = lipgloss.NewStyle().Bold(true).Foreground(Green)
	SuccessStyle = lipgloss.NewStyle().Foreground(Green)
	ErrorStyle   = lipgloss.NewStyle().Foreground(Red)

	// BadgeStyle : texte blanc sur fond orange, pour une référence ou un titre court
	BadgeStyle = lipgloss.NewStyle().Foreground(White).Background(Orange).Bold(true).Padding(0, 1)

	// TagStyle : petite étiquette encadrée (catégorie, état, lieu...)
	TagStyle = lipgloss.NewStyle().
			Foreground(Amber).
			Border(lipgloss.RoundedBorder()).
			BorderForeground(Gray).
			Padding(0, 1)

	// CardStyle : cadre orange autour d'une fiche (produit, commande...)
	CardStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(Orange).
			Padding(1, 2).
			Margin(1, 0)

	// BannerStyle : cadre orange du titre affiché au lancement de l'application
	BannerStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(Orange).
			Padding(0, 2).
			MarginBottom(1)
)

// Theme retourne le thème des formulaires huh aux couleurs de leboncoin.
// On part du thème "Charm" fourni par huh et on remplace ses couleurs par l'orange.
func Theme() huh.Theme {
	// Hors cours : huh.ThemeFunc transforme une fonction en thème. huh l'appelle avec isDark
	// pour savoir si le terminal a un fond sombre ou clair.
	return huh.ThemeFunc(func(isDark bool) *huh.Styles {
		styles := huh.ThemeCharm(isDark)

		styles.Focused.Base = styles.Focused.Base.BorderForeground(Orange)
		styles.Focused.Title = styles.Focused.Title.Foreground(Orange).Bold(true)
		styles.Focused.SelectSelector = styles.Focused.SelectSelector.Foreground(Orange)
		styles.Focused.SelectedOption = styles.Focused.SelectedOption.Foreground(Orange).Bold(true)
		styles.Focused.TextInput.Cursor = styles.Focused.TextInput.Cursor.Foreground(Orange)
		styles.Focused.TextInput.Prompt = styles.Focused.TextInput.Prompt.Foreground(Amber)
		styles.Focused.FocusedButton = styles.Focused.FocusedButton.Background(Orange)

		return styles
	})
}
