package main

import (
	"errors"
	"fmt"
	"os"
	// Hors cours : strings contient des fonctions pour manipuler du texte (TrimSpace, ToLower).
	"strings"

	"leboncoin/internal/api"
	"leboncoin/internal/client"
	"leboncoin/internal/ui"

	// Hors cours : huh (Charmbracelet, imposé par le sujet) affiche des formulaires dans le terminal.
	"charm.land/huh/v2"
)

// Hors cours : huh.Option[string] utilise les generics : [string] est le type de la valeur choisie.
var (
	visitorOptions = []huh.Option[string]{
		huh.NewOption("Se connecter", "login"),
		huh.NewOption("Quitter", "quit"),
	}
	adminOptions = []huh.Option[string]{
		huh.NewOption("Gérer les utilisateurs", "users"),
		huh.NewOption("Se déconnecter", "logout"),
		huh.NewOption("Quitter", "quit"),
	}
	roleOptions = []huh.Option[string]{
		huh.NewOption("Client", api.RoleClient),
		huh.NewOption("Administrateur", api.RoleAdmin),
	}
)

func main() {
	server := client.New(os.Getenv("SERVER_URL"))
	connectedEmail := ""

	ui.Logo("leboncoin - administration")

	for {
		var choice string
		var err error

		if connectedEmail == "" {
			choice, err = ui.Choose("Administration", visitorOptions)
		} else {
			choice, err = ui.Choose("Administrateur : "+connectedEmail, adminOptions)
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
		case "users":
			manageUsers(server, connectedEmail)
		case "logout":
			logout(server)
			connectedEmail = ""
		}
	}
}

// login connecte un administrateur. Retourne son email si la connexion réussit, "" sinon.
// Un compte client est refusé : il n'a pas accès à l'administration.
func login(server *client.Client) string {
	var email, password string

	err := huh.NewForm(huh.NewGroup(
		huh.NewInput().Title("Email").Value(&email),
		huh.NewInput().Title("Mot de passe").EchoMode(huh.EchoModePassword).Value(&password),
	)).Run()
	if err != nil {
		return ""
	}

	role, err := server.Login(email, password)
	if err != nil {
		ui.Error(err)
		return ""
	}

	if role != api.RoleAdmin {
		// On ferme tout de suite la session qui vient d'être ouverte
		if _, err := server.Logout(); err != nil {
			ui.Error(err)
		}
		ui.Error(errors.New("Ce compte n'est pas un compte administrateur"))
		return ""
	}

	ui.Success("Connexion réussie")

	// Même écriture que sur le serveur, pour reconnaître son propre compte dans la liste
	return strings.ToLower(strings.TrimSpace(email))
}

// manageUsers affiche la liste des utilisateurs : on en choisit un pour le gérer, ou on en crée un nouveau.
func manageUsers(server *client.Client, adminEmail string) {
	for {
		users, err := server.ListUsers()
		if err != nil {
			ui.Error(err)
			return
		}

		// La valeur de chaque option est l'email de l'utilisateur (unique), ou "create" / "back".
		// Un email contient toujours un @ : il ne peut pas être confondu avec "create" ou "back".
		usersByEmail := make(map[string]api.User)
		options := []huh.Option[string]{huh.NewOption("+ Créer un utilisateur", "create")}

		for _, user := range users {
			usersByEmail[user.Email] = user
			options = append(options, huh.NewOption(describeUser(user, adminEmail), user.Email))
		}

		options = append(options, huh.NewOption("Retour", "back"))

		choice, err := ui.Choose(fmt.Sprintf("Utilisateurs (%d)", len(users)), options)
		if err != nil || choice == "back" {
			return
		}

		if choice == "create" {
			createUser(server)
			continue
		}

		if choice == adminEmail {
			ui.Error(errors.New("Vous ne pouvez pas modifier ou supprimer votre propre compte"))
			continue
		}

		manageUser(server, usersByEmail[choice])
	}
}

// manageUser affiche les actions possibles sur un utilisateur.
func manageUser(server *client.Client, user api.User) {
	options := []huh.Option[string]{huh.NewOption("Modifier", "edit")}
	if !user.Confirmed {
		options = append(options, huh.NewOption("Confirmer le compte", "confirm"))
	}
	options = append(options, huh.NewOption("Supprimer", "delete"), huh.NewOption("Retour", "back"))

	choice, err := ui.Choose(user.Email, options)
	if err != nil {
		return
	}

	switch choice {
	case "edit":
		editUser(server, user)
	case "confirm":
		confirmUser(server, user)
	case "delete":
		deleteUser(server, user)
	}
}

// createUser crée un compte déjà confirmé.
func createUser(server *client.Client) {
	var email, password string
	role := api.RoleClient

	err := huh.NewForm(huh.NewGroup(
		huh.NewInput().Title("Email").Value(&email),
		huh.NewInput().Title("Mot de passe").Description("8 caractères minimum").EchoMode(huh.EchoModePassword).Value(&password),
		huh.NewSelect[string]().Title("Rôle").Options(roleOptions...).Value(&role),
	)).Run()
	if err != nil {
		return
	}

	user, err := server.CreateUser(api.CreateUserRequest{Email: email, Password: password, Role: role})
	if err != nil {
		ui.Error(err)
		return
	}

	ui.Success(fmt.Sprintf("Compte %s créé (%s, déjà confirmé)", user.Email, roleLabel(user.Role)))
}

// editUser modifie l'email, le rôle et éventuellement le mot de passe d'un utilisateur.
func editUser(server *client.Client, user api.User) {
	// Les champs sont pré-remplis avec les valeurs actuelles
	email := user.Email
	role := user.Role
	password := ""

	err := huh.NewForm(huh.NewGroup(
		huh.NewInput().Title("Email").Value(&email),
		huh.NewSelect[string]().Title("Rôle").Options(roleOptions...).Value(&role),
		huh.NewInput().
			Title("Nouveau mot de passe").
			Description("Laisser vide pour garder le mot de passe actuel").
			EchoMode(huh.EchoModePassword).
			Value(&password),
	)).Run()
	if err != nil {
		return
	}

	updated, err := server.UpdateUser(user.ID, api.UpdateUserRequest{Email: email, Role: role, Password: password})
	if err != nil {
		ui.Error(err)
		return
	}

	ui.Success(fmt.Sprintf("Compte %s modifié (%s)", updated.Email, roleLabel(updated.Role)))
}

// confirmUser confirme le compte à la place de l'utilisateur.
func confirmUser(server *client.Client, user api.User) {
	message, err := server.ConfirmUser(user.ID)
	if err != nil {
		ui.Error(err)
		return
	}

	ui.Success(message + " : " + user.Email)
}

// deleteUser supprime un utilisateur après confirmation.
func deleteUser(server *client.Client, user api.User) {
	var confirmed bool

	err := huh.NewForm(huh.NewGroup(
		huh.NewConfirm().
			Title("Supprimer le compte " + user.Email + " ?").
			Description("Cette action est définitive").
			Affirmative("Supprimer").
			Negative("Annuler").
			Value(&confirmed),
	)).Run()
	if err != nil || !confirmed {
		return
	}

	message, err := server.DeleteUser(user.ID)
	if err != nil {
		ui.Error(err)
		return
	}

	ui.Success(message + " : " + user.Email)
}

// describeUser retourne la ligne affichée dans la liste, par exemple "alice@test.fr   Client   non confirmé".
func describeUser(user api.User, adminEmail string) string {
	status := "confirmé"
	if !user.Confirmed {
		status = "non confirmé"
	}

	// %-32s : texte complété avec des espaces jusqu'à 32 caractères, pour aligner les colonnes
	line := fmt.Sprintf("%-32s %-14s %s", user.Email, roleLabel(user.Role), status)
	if user.Email == adminEmail {
		line += "  (vous)"
	}

	return line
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

// logout ferme la session sur le serveur.
func logout(server *client.Client) {
	message, err := server.Logout()
	if err != nil {
		ui.Error(err)
		return
	}

	ui.Success(message)
}
