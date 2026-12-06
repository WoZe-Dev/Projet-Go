package main

import (
	"errors"
	"fmt"
	"os"
	// Hors cours : strings contient des fonctions pour manipuler du texte (TrimSpace, ToLower).
	"strings"

	"leboncoin/internal/api"
	"leboncoin/internal/client"
	"leboncoin/internal/sshserver"
	"leboncoin/internal/ui"

	tea "charm.land/bubbletea/v2"
	// Hors cours : huh (Charmbracelet, imposé par le sujet) affiche des formulaires dans le terminal.
	"charm.land/huh/v2"
)

// L'application d'administration est, comme le client, une application plein écran avec des onglets
// (l'application elle-même est dans internal/ui). Les écrans sont dans les autres fichiers du dossier :
//   - products.go : l'onglet "Produits" (liste, fiche, création, modification, suppression)
//   - orders.go   : l'onglet "Commandes" (statuts, création d'une commande pour un client)
//   - users.go    : l'onglet "Utilisateurs" (création, modification, confirmation, suppression)

// Hors cours : huh.Option[string] utilise les generics : [string] est le type de la valeur choisie.
var roleOptions = []huh.Option[string]{
	huh.NewOption("Client", api.RoleClient),
	huh.NewOption("Administrateur", api.RoleAdmin),
}

func main() {
	var err error

	// Avec SSH_ADDRESS (exemple : ":2223"), l'application est servie en SSH : chaque connexion
	// (ssh -p 2223 localhost) reçoit sa propre application. Sinon, elle s'affiche dans ce terminal.
	if address := os.Getenv("SSH_ADDRESS"); address != "" {
		err = sshserver.Serve("admin", address, newApp)
	} else {
		err = ui.Run(newApp())
	}

	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// newApp crée une application d'administration. Elle a son propre client HTTP, donc sa propre session :
// en SSH, chaque administrateur connecté a la sienne.
func newApp() ui.App {
	server := client.New(os.Getenv("SERVER_URL"))

	return ui.NewApp("administration", visitorTabs(server))
}

// visitorTabs retourne les onglets affichés tant que l'administrateur n'est pas connecté.
func visitorTabs(server *client.Client) []ui.Screen {
	return []ui.Screen{loginScreen(server)}
}

// adminTabs retourne les onglets affichés une fois l'administrateur connecté.
func adminTabs(server *client.Client, adminEmail string) []ui.Screen {
	return []ui.Screen{
		newProductsScreen(server),
		newOrdersScreen(server),
		newUsersScreen(server, adminEmail),
		logoutScreen(server),
	}
}

// loginScreen connecte un administrateur. Un compte client est refusé : il n'a pas accès à l'administration.
func loginScreen(server *client.Client) ui.Screen {
	var email, password string

	return ui.NewFormScreen("Connexion",
		func() *huh.Form {
			return huh.NewForm(huh.NewGroup(
				huh.NewInput().Title("Email").Value(&email),
				huh.NewInput().Title("Mot de passe").EchoMode(huh.EchoModePassword).Value(&password),
			).Title("Administration").Description("Réservé aux comptes administrateurs"))
		},
		func() tea.Msg {
			role, err := server.Login(email, password)
			if err != nil {
				return ui.Notice("", err)
			}

			if role != api.RoleAdmin {
				// On ferme tout de suite la session qui vient d'être ouverte
				server.Logout()
				return ui.Notice("", errors.New("Ce compte n'est pas un compte administrateur"))
			}

			// Même écriture que sur le serveur, pour reconnaître son propre compte dans la liste
			connected := strings.ToLower(strings.TrimSpace(email))

			return ui.SetTabsMsg{User: connected, Tabs: adminTabs(server, connected), Notice: "Connexion réussie"}
		},
	)
}

// logoutScreen est l'onglet "Déconnexion" : il demande une confirmation puis ferme la session.
func logoutScreen(server *client.Client) ui.Screen {
	var confirmed bool

	return ui.NewFormScreen("Déconnexion",
		func() *huh.Form {
			return huh.NewForm(huh.NewGroup(
				huh.NewConfirm().Title("Se déconnecter ?").
					Description("←/→ pour choisir, entrée pour valider").
					Affirmative("Oui").Negative("Non").Value(&confirmed),
			))
		},
		func() tea.Msg {
			if !confirmed {
				return nil
			}

			message, err := server.Logout()
			if err != nil {
				return ui.Notice("", err)
			}

			return ui.SetTabsMsg{Tabs: visitorTabs(server), Notice: message}
		},
	)
}

// roleLabel retourne le nom d'un rôle à afficher.
func roleLabel(role string) string {
	switch role {
	case api.RoleAdmin:
		return "Administrateur"
	case api.RoleClient:
		return "Client"
	default:
		return role
	}
}

// required vérifie qu'un champ texte n'est pas vide.
func required(name string) func(string) error {
	return func(value string) error {
		if strings.TrimSpace(value) == "" {
			return errors.New(name + " est obligatoire")
		}
		return nil
	}
}
