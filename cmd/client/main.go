package main

import (
	"fmt"
	"os"

	"leboncoin/internal/api"
	"leboncoin/internal/client"
	"leboncoin/internal/sshserver"
	"leboncoin/internal/ui"
)

// L'application client est une seule application plein écran (bubbletea) avec des onglets.
// Les écrans sont dans les autres fichiers du dossier :
//   - products_tui.go : l'onglet "Annonces" (liste, fiche produit et résultats d'une recherche)
//   - search.go       : l'onglet "Rechercher" (nom, description, catégorie, prix HT et prix TTC)
//   - basket.go       : l'onglet "Panier" (quantités, retrait d'un produit et total TTC)
//   - orders.go       : l'onglet "Mes commandes" (tableau, avancement et contenu d'une commande)
//   - account.go      : connexion, inscription, mot de passe oublié et déconnexion
// Les produits sont ajoutés par les administrateurs (application d'administration), pas par les clients.
// Les couleurs, les styles et l'application elle-même sont dans internal/ui.

func main() {
	var err error

	// Avec SSH_ADDRESS (exemple : ":2222"), l'application est servie en SSH : chaque connexion
	// (ssh -p 2222 localhost) reçoit sa propre application. Sinon, elle s'affiche dans ce terminal.
	if address := os.Getenv("SSH_ADDRESS"); address != "" {
		err = sshserver.Serve("client", address, newApp)
	} else {
		err = ui.Run(newApp())
	}

	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// newApp crée une application client. Elle a son propre client HTTP, donc sa propre session de connexion :
// en SSH, chaque utilisateur connecté a la sienne.
func newApp() ui.App {
	server := client.New(os.Getenv("SERVER_URL"))

	return ui.NewApp("boutique en ligne", visitorTabs(server))
}

// visitorTabs retourne les onglets affichés quand personne n'est connecté.
func visitorTabs(server *client.Client) []ui.Screen {
	return []ui.Screen{
		newProductsModel(server, ""),
		searchScreen(server, ""),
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
		searchScreen(server, email),
		newBasketModel(server),
		newOrdersModel(server),
		logoutScreen(server),
	}
}

func formatPrice(price float64) string {
	if price == 0 {
		return "Gratuit"
	}

	return fmt.Sprintf("%.2f €", price)
}

// formatProductPrice affiche le prix HT et le prix TTC d'un produit, par exemple « 100.00 € HT (120.00 € TTC) ».
func formatProductPrice(p api.Product) string {
	if p.Price == 0 {
		return "Gratuit"
	}

	return fmt.Sprintf("%.2f € HT (%.2f € TTC)", p.Price, p.PriceTTC)
}
