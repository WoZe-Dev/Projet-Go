package main

import (
	"errors"
	"fmt"

	"leboncoin/internal/api"
	"leboncoin/internal/client"
	"leboncoin/internal/ui"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"
	"charm.land/lipgloss/v2"
	"charm.land/lipgloss/v2/table"
)

var (
	createKey  = key.NewBinding(key.WithKeys("n"), key.WithHelp("n", "créer"))
	editKey    = key.NewBinding(key.WithKeys("e"), key.WithHelp("e", "modifier"))
	confirmKey = key.NewBinding(key.WithKeys("c"), key.WithHelp("c", "confirmer"))
	deleteKey  = key.NewBinding(key.WithKeys("x"), key.WithHelp("x", "supprimer"))
)

type usersLoadedMsg struct {
	users []api.User
	err   error
}

// usersScreen est l'onglet "Utilisateurs" : le tableau des comptes et les actions de l'administrateur.
type usersScreen struct {
	server     *client.Client
	adminEmail string // son propre compte ne peut pas être modifié ni supprimé

	loading       bool
	users         []api.User
	cursor        int
	dialog        *ui.Dialog
	err           error
	spinner       spinner.Model
	width, height int
}

func newUsersScreen(server *client.Client, adminEmail string) *usersScreen {
	return &usersScreen{
		server:     server,
		adminEmail: adminEmail,
		spinner:    spinner.New(spinner.WithSpinner(spinner.Dot), spinner.WithStyle(ui.LogoStyle)),
	}
}

func (m *usersScreen) Title() string {
	return "Utilisateurs"
}

// Init recharge les utilisateurs à chaque fois que l'onglet est affiché.
func (m *usersScreen) Init() tea.Cmd {
	m.loading = true
	server := m.server

	return tea.Batch(m.spinner.Tick, func() tea.Msg {
		users, err := server.ListUsers()
		return usersLoadedMsg{users: users, err: err}
	})
}

func (m *usersScreen) Update(msg tea.Msg) tea.Cmd {
	if size, ok := msg.(tea.WindowSizeMsg); ok {
		m.width, m.height = size.Width, size.Height
	}

	// Même principe que l'onglet Commandes : la fenêtre ouverte reçoit tout,
	// et la liste est rechargée quand le serveur a répondu.
	if m.dialog != nil {
		cmd, done := m.dialog.Update(msg)
		if !done {
			return cmd
		}
		m.dialog = nil
		if cmd == nil {
			return nil
		}
		return tea.Batch(cmd, m.Init())
	}

	switch msg := msg.(type) {
	case usersLoadedMsg:
		m.loading = false
		m.err = msg.err
		m.users = msg.users
		m.cursor = max(0, min(m.cursor, len(m.users)-1))

	case spinner.TickMsg:
		if m.loading {
			var cmd tea.Cmd
			m.spinner, cmd = m.spinner.Update(msg)
			return cmd
		}

	case tea.KeyPressMsg:
		if m.loading {
			return nil
		}
		return m.handleKey(msg.String())
	}

	return nil
}

// handleKey réagit aux touches du tableau.
func (m *usersScreen) handleKey(pressed string) tea.Cmd {
	switch pressed {
	case "up", "k":
		m.cursor = max(0, m.cursor-1)
		return nil
	case "down", "j":
		m.cursor = max(0, min(len(m.users)-1, m.cursor+1))
		return nil
	case "r":
		return m.Init()
	case "n":
		return m.open(createUserDialog(m.server))
	}

	if len(m.users) == 0 {
		return nil
	}
	user := m.users[m.cursor]

	switch pressed {
	case "e", "x":
		if user.Email == m.adminEmail {
			return notify(errors.New("Vous ne pouvez pas modifier ou supprimer votre propre compte"))
		}
		if pressed == "e" {
			return m.open(editUserDialog(m.server, user))
		}
		return m.open(deleteUserDialog(m.server, user))

	case "c":
		if user.Confirmed {
			return notify(errors.New(user.Email + " est déjà confirmé"))
		}
		// Pas de formulaire : la confirmation est envoyée tout de suite, puis la liste est rechargée
		server := m.server
		return tea.Batch(func() tea.Msg {
			message, err := server.ConfirmUser(user.ID)
			return ui.Notice(message+" : "+user.Email, err)
		}, m.Init())
	}

	return nil
}

func (m *usersScreen) open(dialog *ui.Dialog) tea.Cmd {
	m.dialog = dialog
	return dialog.Init()
}

func (m *usersScreen) View() string {
	var page string

	switch {
	case m.loading:
		page = m.spinner.View() + ui.MutedStyle.Render(" Chargement des utilisateurs...")
	case m.err != nil:
		page = ui.ErrorStyle.Render("✘ "+m.err.Error()) + "\n\n" + ui.MutedStyle.Render("r pour réessayer")
	default:
		page = m.usersTable()
	}

	if m.dialog != nil {
		return ui.Overlay(page, m.dialog.View(), m.width, m.height)
	}

	return page
}

// usersTable dessine le tableau des utilisateurs (mêmes couleurs que celui des commandes).
func (m *usersScreen) usersTable() string {
	visible := max(1, m.height-4)
	first := max(0, m.cursor-visible+1)
	last := min(len(m.users), first+visible)

	rows := make([][]string, 0, last-first)
	for i := first; i < last; i++ {
		user := m.users[i]
		cursor := " "
		if i == m.cursor {
			cursor = "▸"
		}
		email := user.Email
		if email == m.adminEmail {
			email += " (vous)"
		}
		account := "✔ confirmé"
		if !user.Confirmed {
			account = "… non confirmé"
		}
		rows = append(rows, []string{cursor, email, roleLabel(user.Role), account})
	}

	cell := lipgloss.NewStyle().Padding(0, 1)

	return table.New().
		Border(lipgloss.RoundedBorder()).
		BorderStyle(ui.MutedStyle).
		Headers("", "Email", "Rôle", "Compte").
		Rows(rows...).
		StyleFunc(func(row, col int) lipgloss.Style {
			if row == table.HeaderRow {
				return cell.Foreground(ui.Orange).Bold(true)
			}

			style := cell
			user := m.users[first+row]
			switch {
			case col == 2 && user.Role == api.RoleAdmin:
				style = style.Foreground(ui.Orange)
			case col == 3 && user.Confirmed:
				style = style.Foreground(ui.Green)
			case col == 3:
				style = style.Foreground(ui.Amber)
			}
			if first+row == m.cursor {
				style = style.Bold(true)
				if col < 2 {
					style = style.Foreground(ui.Orange)
				}
			}

			return style
		}).
		String()
}

func (m *usersScreen) Help() []key.Binding {
	if m.dialog != nil {
		return m.dialog.Help()
	}

	return []key.Binding{moveKey, createKey, editKey, confirmKey, deleteKey, refreshKey}
}

func (m *usersScreen) KeepsTab() bool {
	return m.dialog != nil
}

// createUserDialog crée un compte déjà confirmé.
func createUserDialog(server *client.Client) *ui.Dialog {
	var email, password string
	role := api.RoleClient

	form := huh.NewForm(huh.NewGroup(
		huh.NewInput().Title("Email").Value(&email).Validate(required("L'email")),
		huh.NewInput().Title("Mot de passe").Description("8 caractères minimum").
			EchoMode(huh.EchoModePassword).Value(&password),
		huh.NewSelect[string]().Title("Rôle").Options(roleOptions...).Value(&role),
	))

	return ui.NewDialog("Créer un utilisateur", form, func() tea.Msg {
		user, err := server.CreateUser(api.CreateUserRequest{Email: email, Password: password, Role: role})
		if err != nil {
			return ui.Notice("", err)
		}

		return ui.Notice(fmt.Sprintf("Compte %s créé (%s, déjà confirmé)", user.Email, roleLabel(user.Role)), nil)
	})
}

// editUserDialog modifie l'email, le rôle et éventuellement le mot de passe d'un utilisateur.
func editUserDialog(server *client.Client, user api.User) *ui.Dialog {
	// Les champs sont pré-remplis avec les valeurs actuelles
	email := user.Email
	role := user.Role
	password := ""

	form := huh.NewForm(huh.NewGroup(
		huh.NewInput().Title("Email").Value(&email).Validate(required("L'email")),
		huh.NewSelect[string]().Title("Rôle").Options(roleOptions...).Value(&role),
		huh.NewInput().Title("Nouveau mot de passe").
			Description("Laisser vide pour garder le mot de passe actuel").
			EchoMode(huh.EchoModePassword).Value(&password),
	))

	return ui.NewDialog("Modifier "+user.Email, form, func() tea.Msg {
		updated, err := server.UpdateUser(user.ID, api.UpdateUserRequest{Email: email, Role: role, Password: password})
		if err != nil {
			return ui.Notice("", err)
		}

		return ui.Notice(fmt.Sprintf("Compte %s modifié (%s)", updated.Email, roleLabel(updated.Role)), nil)
	})
}

// deleteUserDialog supprime un utilisateur après confirmation.
func deleteUserDialog(server *client.Client, user api.User) *ui.Dialog {
	var confirmed bool

	form := huh.NewForm(huh.NewGroup(
		huh.NewConfirm().Title("Supprimer le compte " + user.Email + " ?").
			Description("Cette action est définitive").
			Affirmative("Supprimer").Negative("Annuler").Value(&confirmed),
	))

	return ui.NewDialog("Supprimer un utilisateur", form, func() tea.Msg {
		if !confirmed {
			return nil
		}

		message, err := server.DeleteUser(user.ID)
		return ui.Notice(message+" : "+user.Email, err)
	})
}
