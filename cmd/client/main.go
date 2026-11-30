package main

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"leboncoin/internal/api"
	"leboncoin/internal/client"
	"leboncoin/internal/ui"

	// Hors cours : huh (Charmbracelet, imposé par le sujet) affiche des formulaires dans le terminal.
	"leboncoin/internal/product"

	"charm.land/huh/v2"

	// Hors cours : lipgloss (Charmbracelet) met le texte en forme (couleurs).
	"charm.land/lipgloss/v2"
)

var (
	logoStyle   = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color(leboncoinOrange)) // orange leboncoin
	bannerStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color(leboncoinOrange)).
			Padding(0, 2).
			MarginBottom(1)
	successStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("10"))            // vert
	errorStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("9"))             // rouge
	mutedStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("8"))             // gris
	priceStyle   = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("10")) // prix en vert gras
	cardStyle    = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color(leboncoinOrange)).
			Padding(1, 2).
			Margin(1, 0)
)

// Hors cours : huh.Option[string] utilise les generics : [string] est le type de la valeur choisie.
var (
	visitorOptions = []huh.Option[string]{
		huh.NewOption("Parcourir les annonces", "browse"),
		huh.NewOption("Se connecter", "login"),
		huh.NewOption("Créer un compte", "register"),
		huh.NewOption("Confirmer mon inscription", "confirm"),
		huh.NewOption("Mot de passe oublié", "forgot"),
		huh.NewOption("Quitter", "quit"),
	}
	memberOptions = []huh.Option[string]{
		huh.NewOption("Parcourir les annonces", "browse"),
		huh.NewOption("Déposer une annonce", "create_product"),
		huh.NewOption("Se déconnecter", "logout"),
		huh.NewOption("Quitter", "quit"),
	}
)

func main() {
	server := client.New(os.Getenv("SERVER_URL"))
	connectedEmail := ""

	ui.Logo("leboncoin")
	lipgloss.Println(bannerStyle.Render(
		logoStyle.Render("leboncoin") + "  " + mutedStyle.Render("plateforme d'annonces en ligne de commande"),
	))

	for {
		var choice string
		var err error

		if connectedEmail == "" {
			choice, err = ui.Choose("Bienvenue sur leboncoin", visitorOptions)
		} else {
			choice, err = ui.Choose("Connecté en tant que "+connectedEmail, memberOptions)
		}

		if err != nil {
			// Ctrl+C n'est pas une vraie erreur : on quitte simplement
			if !errors.Is(err, huh.ErrUserAborted) {
				ui.Error(err)
			}
			return
		}

		if choice == "quit" {
			return
		}

		switch choice {
		case "browse":
			browseProducts(server, connectedEmail)
			runProductsBrowser(server, connectedEmail)
		case "create_product":
			createProduct(server)
		case "login":
			connectedEmail = login(server)
		case "register":
			register(server)
		case "confirm":
			confirm(server, "")
		case "forgot":
			forgotPassword(server)
		case "logout":
			logout(server)
			connectedEmail = ""
		}
	}
}

// leboncoinTheme personnalise les couleurs des formulaires huh aux couleurs de leboncoin.
func leboncoinTheme() huh.Theme {
	return huh.ThemeFunc(func(isDark bool) *huh.Styles {
		s := huh.ThemeCharm(isDark)
		orange := lipgloss.Color(leboncoinOrange)
		amber := lipgloss.Color(leboncoinAmber)

		s.Focused.Base = s.Focused.Base.BorderForeground(orange)
		s.Focused.Title = s.Focused.Title.Foreground(orange).Bold(true)
		s.Focused.SelectSelector = s.Focused.SelectSelector.Foreground(orange)
		s.Focused.SelectedOption = s.Focused.SelectedOption.Foreground(orange).Bold(true)
		s.Focused.TextInput.Cursor = s.Focused.TextInput.Cursor.Foreground(orange)
		s.Focused.TextInput.Prompt = s.Focused.TextInput.Prompt.Foreground(amber)
		s.Focused.FocusedButton = s.Focused.FocusedButton.Background(orange)

		return s
	})
}

// runForm exécute un formulaire huh avec le thème personnalisé leboncoin.
func runForm(groups ...*huh.Group) error {
	return huh.NewForm(groups...).WithTheme(leboncoinTheme()).Run()
}

// choose affiche un menu et retourne la valeur de l'option choisie.
func choose(title string, options []huh.Option[string]) (string, error) {
	var choice string

	err := runForm(huh.NewGroup(
		huh.NewSelect[string]().Title(title).Options(options...).Value(&choice),
	))

	return choice, err
}

// login demande l'email et le mot de passe. Retourne l'email si la connexion réussit, "" sinon.
func login(server *client.Client) string {
	var email, password string

	err := runForm(huh.NewGroup(
		huh.NewInput().Title("Email").Value(&email),
		huh.NewInput().Title("Mot de passe").EchoMode(huh.EchoModePassword).Value(&password),
	))
	if err != nil {
		return ""
	}

	if _, err := server.Login(email, password); err != nil {
		ui.Error(err)
		return ""
	}

	ui.Success("Connexion réussie")

	return email
}

// register crée un compte puis enchaîne sur la saisie du code de confirmation.
func register(server *client.Client) {
	var email, password string

	err := runForm(huh.NewGroup(
		huh.NewInput().Title("Email").Value(&email),
		huh.NewInput().Title("Mot de passe").Description("8 caractères minimum").EchoMode(huh.EchoModePassword).Value(&password),
	))
	if err != nil {
		return
	}

	message, err := server.Register(email, password)
	if err != nil {
		ui.Error(err)
		return
	}

	ui.Success(message)
	confirm(server, email)
}

// confirm demande le code reçu par email. L'email est pré-rempli s'il est déjà connu.
func confirm(server *client.Client, email string) {
	var code string

	err := runForm(huh.NewGroup(
		huh.NewInput().Title("Email").Value(&email),
		huh.NewInput().Title("Code de confirmation").Description("Reçu par email").Value(&code),
	))
	if err != nil {
		return
	}

	message, err := server.Confirm(email, code)
	if err != nil {
		ui.Error(err)
		return
	}

	ui.Success(message)
}

// forgotPassword demande l'envoi d'un code par email puis enchaîne sur le nouveau mot de passe.
func forgotPassword(server *client.Client) {
	var email string

	err := runForm(huh.NewGroup(
		huh.NewInput().Title("Email du compte").Value(&email),
	))
	if err != nil {
		return
	}

	message, err := server.ForgotPassword(email)
	if err != nil {
		ui.Error(err)
		return
	}

	ui.Success(message)
	resetPassword(server, email)
}

// resetPassword change le mot de passe avec le code reçu par email.
func resetPassword(server *client.Client, email string) {
	var code, password string

	err := runForm(huh.NewGroup(
		huh.NewInput().Title("Email").Value(&email),
		huh.NewInput().Title("Code de réinitialisation").Description("Reçu par email, valable 15 minutes").Value(&code),
		huh.NewInput().Title("Nouveau mot de passe").Description("8 caractères minimum").EchoMode(huh.EchoModePassword).Value(&password),
	))
	if err != nil {
		return
	}

	message, err := server.ResetPassword(email, code, password)
	if err != nil {
		ui.Error(err)
		return
	}

	ui.Success(message)
}

// logout ferme la session sur le serveur.
func logout(server *client.Client) {
	message, err := server.Logout()
	if err != nil {
		ui.Error(err)
		return
	}

	ui.Success(message)
	showSuccess(message)
}

// browseProducts affiche la liste des annonces puis la fiche produit sélectionnée.
func browseProducts(apiClient *client.Client, connectedEmail string) {
	products, err := apiClient.ListProducts()
	if err != nil {
		showError(err)
		return
	}

	if len(products) == 0 {
		lipgloss.Println(mutedStyle.Render("Aucune annonce pour le moment."))
		return
	}

	options := make([]huh.Option[int], 0, len(products)+1)
	for _, p := range products {
		label := fmt.Sprintf("[%s] %s — %s (%s)", p.Reference, p.Title, formatPrice(p.Price), p.Location)
		options = append(options, huh.NewOption(label, p.ID))
	}
	options = append(options, huh.NewOption("← Retour", 0))

	var selectedID int
	err = huh.NewForm(huh.NewGroup(
		huh.NewSelect[int]().Title("Annonces disponibles").Options(options...).Value(&selectedID),
	)).Run()
	if err != nil || selectedID == 0 {
		return
	}

	p, err := apiClient.GetProduct(selectedID)
	if err != nil {
		showError(err)
		return
	}

	showProductCard(p)

	if connectedEmail != "" && strings.EqualFold(connectedEmail, p.SellerEmail) {
		action, err := ui.Choose("Actions sur votre annonce", []huh.Option[string]{
			huh.NewOption("← Retour", "back"),
			huh.NewOption("Supprimer cette annonce", "delete"),
		})
		if err == nil && action == "delete" {
			message, err := apiClient.DeleteProduct(p.ID)
			if err != nil {
				showError(err)
				return
			}
			showSuccess(message)
		}
	}
}

// createProduct affiche un formulaire pour déposer une nouvelle annonce puis montre la fiche créée.
func createProduct(apiClient *client.Client) {
	var title, priceInput, category, condition, location, description string

	categoryOptions := make([]huh.Option[string], 0, len(product.Categories))
	for _, c := range product.Categories {
		categoryOptions = append(categoryOptions, huh.NewOption(c, c))
	}

	conditionOptions := make([]huh.Option[string], 0, len(product.Conditions))
	for _, c := range product.Conditions {
		conditionOptions = append(conditionOptions, huh.NewOption(c, c))
	}

	err := runForm(
		huh.NewGroup(
			huh.NewInput().Title("Titre de l'annonce").Placeholder("Ex : Vélo de ville").Value(&title),
			huh.NewInput().Title("Prix (€)").Placeholder("Ex : 120 ou 0 pour gratuit").Value(&priceInput),
			huh.NewInput().Title("Localisation").Placeholder("Ex : Lyon 69003").Value(&location),
		),
		huh.NewGroup(
			huh.NewSelect[string]().
				Title("Catégorie").
				Description("Utilisez ↑/↓ puis Entrée").
				Options(categoryOptions...).
				Value(&category),
		),
		huh.NewGroup(
			huh.NewSelect[string]().
				Title("État").
				Description("Utilisez ↑/↓ puis Entrée").
				Options(conditionOptions...).
				Value(&condition),
		),
		huh.NewGroup(
			huh.NewText().Title("Description").Placeholder("Décrivez votre produit...").Value(&description),
		),
	)
	if err != nil {
		return
	}

	price, err := parsePrice(priceInput)
	if err != nil {
		showError(err)
		return
	}

	created, err := apiClient.CreateProduct(api.CreateProductRequest{
		Title:       title,
		Description: description,
		Price:       price,
		Category:    category,
		Condition:   condition,
		Location:    location,
	})
	if err != nil {
		showError(err)
		return
	}

	showSuccess("Annonce publiée")
	showProductCard(created)
}

// showProductCard affiche une fiche produit simple et lisible dans le terminal.
func showProductCard(p api.Product) {
	content := fmt.Sprintf(
		"%s  %s\n%s\n\n%s\n\n%s\n\n%s",
		logoStyle.Render(p.Title),
		mutedStyle.Render("("+p.Reference+")"),
		priceStyle.Render(formatPrice(p.Price)),
		mutedStyle.Render(fmt.Sprintf("Catégorie : %s  •  État : %s  •  Lieu : %s", p.Category, p.Condition, p.Location)),
		p.Description,
		mutedStyle.Render(fmt.Sprintf("Vendeur : %s  •  Publiée le %s", p.SellerEmail, p.CreatedAt.Local().Format("02/01/2006 à 15:04"))),
	)

	lipgloss.Println(cardStyle.Render(content))
}

func formatPrice(price float64) string {
	if price == 0 {
		return "Gratuit"
	}

	return fmt.Sprintf("%.2f €", price)
}

func parsePrice(input string) (float64, error) {
	cleaned := strings.ReplaceAll(strings.TrimSpace(input), ",", ".")
	price, err := strconv.ParseFloat(cleaned, 64)
	if err != nil || price < 0 {
		return 0, errors.New("prix invalide (entrez un nombre positif, ex : 49.90)")
	}

	return price, nil
}

// showSuccess affiche un message en vert.
func showSuccess(message string) {
	lipgloss.Println(successStyle.Render("✔ " + message))
}

// showError affiche une erreur en rouge.
func showError(err error) {
	lipgloss.Println(errorStyle.Render("✘ " + err.Error()))
}
