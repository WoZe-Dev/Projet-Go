package main

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"leboncoin/internal/client"
	"leboncoin/internal/ui"
)

// L'application client est une seule application plein écran (bubbletea) avec des onglets.
// Les écrans sont dans les autres fichiers du dossier :
//   - products_tui.go : l'onglet "Annonces" (liste et fiche produit)
//   - account.go      : connexion, inscription, mot de passe oublié et déconnexion
//   - sell.go         : l'onglet "Vendre" pour déposer une annonce
// Les couleurs, les styles et l'application elle-même sont dans internal/ui.

func main() {
	server := client.New(os.Getenv("SERVER_URL"))

	app := ui.NewApp("plateforme d'annonces", visitorTabs(server))
	if err := ui.Run(app); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// visitorTabs retourne les onglets affichés quand personne n'est connecté.
func visitorTabs(server *client.Client) []ui.Screen {
	return []ui.Screen{
		newProductsModel(server, ""),
		loginScreen(server),
		registerScreen(server),
		confirmScreen(server, ""),
		forgotPasswordScreen(server),
	}
}

// memberTabs retourne les onglets affichés une fois connecté.
func memberTabs(server *client.Client, email string) []ui.Screen {
	return []ui.Screen{
		newProductsModel(server, email),
		sellScreen(server),
		logoutScreen(server),
	}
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
