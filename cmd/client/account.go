package main

import (
	"strings"

	"leboncoin/internal/client"
	"leboncoin/internal/ui"

	tea "charm.land/bubbletea/v2"
	// Hors cours : huh (Charmbracelet, imposé par le sujet) affiche des formulaires dans le terminal.
	"charm.land/huh/v2"
)

// Chaque écran de ce fichier est un formulaire (ui.FormScreen) :
//   - la première fonction crée le formulaire, avec ses champs liés aux variables (Value(&email)...) ;
//   - la seconde envoie ces variables au serveur et retourne ce que l'application doit faire ensuite.
// Hors cours : les deux fonctions sont des closures : elles utilisent les variables déclarées
// au début de l'écran (email, password...), qui restent en mémoire tant que l'écran existe.

// loginScreen est l'onglet "Connexion". Une fois connecté, les onglets du membre remplacent ceux du visiteur.
func loginScreen(server *client.Client) ui.Screen {
	var email, password string

	return ui.NewFormScreen("Connexion",
		func() *huh.Form {
			return huh.NewForm(huh.NewGroup(
				huh.NewInput().Title("Email").Value(&email),
				huh.NewInput().Title("Mot de passe").EchoMode(huh.EchoModePassword).Value(&password),
			).Title("Se connecter"))
		},
		func() tea.Msg {
			if _, err := server.Login(email, password); err != nil {
				return ui.Notice("", err)
			}

			// Même écriture que sur le serveur, pour reconnaître ses propres annonces
			connected := strings.ToLower(strings.TrimSpace(email))

			return ui.SetTabsMsg{User: connected, Tabs: memberTabs(server, connected), Notice: "Connexion réussie"}
		},
	)
}

// registerScreen est l'onglet "Inscription". Après l'inscription, l'onglet "Confirmer" s'ouvre avec l'email rempli.
func registerScreen(server *client.Client) ui.Screen {
	var email, password string

	return ui.NewFormScreen("Inscription",
		func() *huh.Form {
			return huh.NewForm(huh.NewGroup(
				huh.NewInput().Title("Email").Value(&email),
				huh.NewInput().Title("Mot de passe").Description("8 caractères minimum").
					EchoMode(huh.EchoModePassword).Value(&password),
			).Title("Créer un compte").Description("Un code de confirmation vous sera envoyé par email"))
		},
		func() tea.Msg {
			message, err := server.Register(email, password)
			if err != nil {
				return ui.Notice("", err)
			}

			registered := email
			email, password = "", ""

			return ui.OpenScreenMsg{Screen: confirmScreen(server, registered), Notice: message}
		},
	)
}

// confirmScreen est l'onglet "Confirmer" : saisie du code reçu par email. L'email peut être déjà rempli.
func confirmScreen(server *client.Client, email string) ui.Screen {
	var code string

	return ui.NewFormScreen("Confirmer",
		func() *huh.Form {
			return huh.NewForm(huh.NewGroup(
				huh.NewInput().Title("Email").Value(&email),
				huh.NewInput().Title("Code de confirmation").Description("Reçu par email").Value(&code),
			).Title("Confirmer mon inscription"))
		},
		func() tea.Msg {
			message, err := server.Confirm(email, code)
			if err != nil {
				return ui.Notice("", err)
			}

			email, code = "", ""

			return ui.Notice(message+" : vous pouvez vous connecter", nil)
		},
	)
}

// forgotPasswordScreen est l'onglet "Mot de passe" : demande d'un code de réinitialisation.
// Quand le code est envoyé, le même onglet affiche le formulaire du nouveau mot de passe.
func forgotPasswordScreen(server *client.Client) ui.Screen {
	var email string

	return ui.NewFormScreen("Mot de passe",
		func() *huh.Form {
			return huh.NewForm(huh.NewGroup(
				huh.NewInput().Title("Email du compte").Value(&email),
			).Title("Mot de passe oublié").Description("Un code de réinitialisation vous sera envoyé par email"))
		},
		func() tea.Msg {
			message, err := server.ForgotPassword(email)
			if err != nil {
				return ui.Notice("", err)
			}

			return ui.OpenScreenMsg{Screen: resetPasswordScreen(server, email), Notice: message}
		},
	)
}

// resetPasswordScreen change le mot de passe avec le code reçu par email.
// Il a le même titre que forgotPasswordScreen : il prend sa place dans l'onglet "Mot de passe".
func resetPasswordScreen(server *client.Client, email string) ui.Screen {
	var code, password string

	return ui.NewFormScreen("Mot de passe",
		func() *huh.Form {
			return huh.NewForm(huh.NewGroup(
				huh.NewInput().Title("Email").Value(&email),
				huh.NewInput().Title("Code de réinitialisation").Description("Reçu par email, valable 15 minutes").Value(&code),
				huh.NewInput().Title("Nouveau mot de passe").Description("8 caractères minimum").
					EchoMode(huh.EchoModePassword).Value(&password),
			).Title("Nouveau mot de passe"))
		},
		func() tea.Msg {
			message, err := server.ResetPassword(email, code, password)
			if err != nil {
				return ui.Notice("", err)
			}

			// On revient au premier formulaire de l'onglet
			return ui.OpenScreenMsg{Screen: forgotPasswordScreen(server), Notice: message}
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
