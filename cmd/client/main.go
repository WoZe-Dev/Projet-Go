package main

import (
	"errors"
	"os"

	"leboncoin/internal/client"
	"leboncoin/internal/ui"

	// Hors cours : huh (Charmbracelet, imposé par le sujet) affiche des formulaires dans le terminal.
	"charm.land/huh/v2"
)

// Hors cours : huh.Option[string] utilise les generics : [string] est le type de la valeur choisie.
var (
	visitorOptions = []huh.Option[string]{
		huh.NewOption("Se connecter", "login"),
		huh.NewOption("Créer un compte", "register"),
		huh.NewOption("Confirmer mon inscription", "confirm"),
		huh.NewOption("Mot de passe oublié", "forgot"),
		huh.NewOption("Quitter", "quit"),
	}
	memberOptions = []huh.Option[string]{
		huh.NewOption("Se déconnecter", "logout"),
		huh.NewOption("Quitter", "quit"),
	}
)

func main() {
	server := client.New(os.Getenv("SERVER_URL"))
	connectedEmail := ""

	ui.Logo("leboncoin")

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

// login demande l'email et le mot de passe. Retourne l'email si la connexion réussit, "" sinon.
func login(server *client.Client) string {
	var email, password string

	err := huh.NewForm(huh.NewGroup(
		huh.NewInput().Title("Email").Value(&email),
		huh.NewInput().Title("Mot de passe").EchoMode(huh.EchoModePassword).Value(&password),
	)).Run()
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

	err := huh.NewForm(huh.NewGroup(
		huh.NewInput().Title("Email").Value(&email),
		huh.NewInput().Title("Mot de passe").Description("8 caractères minimum").EchoMode(huh.EchoModePassword).Value(&password),
	)).Run()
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

	err := huh.NewForm(huh.NewGroup(
		huh.NewInput().Title("Email").Value(&email),
		huh.NewInput().Title("Code de confirmation").Description("Reçu par email").Value(&code),
	)).Run()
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

	err := huh.NewForm(huh.NewGroup(
		huh.NewInput().Title("Email du compte").Value(&email),
	)).Run()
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

	err := huh.NewForm(huh.NewGroup(
		huh.NewInput().Title("Email").Value(&email),
		huh.NewInput().Title("Code de réinitialisation").Description("Reçu par email, valable 15 minutes").Value(&code),
		huh.NewInput().Title("Nouveau mot de passe").Description("8 caractères minimum").EchoMode(huh.EchoModePassword).Value(&password),
	)).Run()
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
}
