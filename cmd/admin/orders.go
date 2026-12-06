package main

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"leboncoin/internal/api"
	"leboncoin/internal/client"
	"leboncoin/internal/ui"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"
	"charm.land/lipgloss/v2"
)

// Ce que l'onglet affiche
type screenState int

const (
	stateLoading screenState = iota
	stateList
	stateDetail
)

// Raccourcis affichés en bas de l'écran (communs aux onglets Commandes et Utilisateurs)
var (
	moveKey    = key.NewBinding(key.WithKeys("up", "down"), key.WithHelp("↑/↓", "choisir"))
	detailKey  = key.NewBinding(key.WithKeys("enter"), key.WithHelp("entrée", "détail"))
	statusKey  = key.NewBinding(key.WithKeys("s"), key.WithHelp("s", "statut"))
	newKey     = key.NewBinding(key.WithKeys("n"), key.WithHelp("n", "nouvelle"))
	refreshKey = key.NewBinding(key.WithKeys("r"), key.WithHelp("r", "actualiser"))
	backKey    = key.NewBinding(key.WithKeys("esc"), key.WithHelp("échap", "retour"))
)

// Messages envoyés par les requêtes au serveur
type (
	ordersLoadedMsg struct {
		orders []api.Order
		err    error
	}

	// orderFormDataMsg contient les clients et les produits proposés dans le formulaire "nouvelle commande"
	orderFormDataMsg struct {
		users    []api.User
		products []api.Product
		err      error
	}

	// orderProductsMsg : le client et les produits sont choisis, il reste à saisir les quantités
	orderProductsMsg struct {
		userID   int
		products []api.Product
	}
)

// ordersScreen est l'onglet "Commandes" : toutes les commandes, le détail d'une commande,
// le changement de statut et la création d'une commande pour un client.
type ordersScreen struct {
	server *client.Client

	state screenState
	// after est l'état à retrouver une fois les commandes rechargées (la liste, ou le détail après un changement de statut)
	after         screenState
	table         ui.OrderTable
	dialog        *ui.Dialog // fenêtre ouverte par-dessus l'onglet (nil : aucune)
	err           error
	spinner       spinner.Model
	width, height int
}

func newOrdersScreen(server *client.Client) *ordersScreen {
	return &ordersScreen{
		server:  server,
		after:   stateList,
		table:   ui.OrderTable{ShowClient: true},
		spinner: spinner.New(spinner.WithSpinner(spinner.Dot), spinner.WithStyle(ui.LogoStyle)),
	}
}

func (m *ordersScreen) Title() string {
	return "Commandes"
}

// Init recharge les commandes à chaque fois que l'onglet est affiché.
func (m *ordersScreen) Init() tea.Cmd {
	m.after = stateList
	return m.reload()
}

// reload demande les commandes au serveur. L'onglet reste ensuite dans l'état m.after.
func (m *ordersScreen) reload() tea.Cmd {
	m.state = stateLoading
	server := m.server

	return tea.Batch(m.spinner.Tick, func() tea.Msg {
		orders, err := server.ListAllOrders()
		return ordersLoadedMsg{orders: orders, err: err}
	})
}

func (m *ordersScreen) Update(msg tea.Msg) tea.Cmd {
	if size, ok := msg.(tea.WindowSizeMsg); ok {
		m.width, m.height = size.Width, size.Height
	}

	// Quand une fenêtre est ouverte, elle reçoit tout. Une fois fermée, on recharge les commandes
	// si le serveur a répondu (cmd contient alors sa réponse).
	if m.dialog != nil {
		cmd, done := m.dialog.Update(msg)
		if !done {
			return cmd
		}
		m.dialog = nil
		if cmd == nil {
			return nil
		}
		// La première fenêtre de "nouvelle commande" n'envoie rien au serveur : elle ouvre la fenêtre des quantités
		if next, ok := cmd().(orderProductsMsg); ok {
			return m.open(quantitiesDialog(m.server, next.userID, next.products))
		}
		return tea.Batch(cmd, m.reload())
	}

	switch msg := msg.(type) {
	case ordersLoadedMsg:
		m.err = msg.err
		m.table.Orders = msg.orders
		m.table.Move(0)
		m.state = m.after
		if len(msg.orders) == 0 {
			m.state = stateList
		}

	case orderFormDataMsg:
		if msg.err != nil {
			return notify(msg.err)
		}
		return m.open(newOrderDialog(msg.users, msg.products))

	case spinner.TickMsg:
		if m.state == stateLoading {
			var cmd tea.Cmd
			m.spinner, cmd = m.spinner.Update(msg)
			return cmd
		}

	case tea.KeyPressMsg:
		return m.handleKey(msg.String())
	}

	return nil
}

// handleKey réagit aux touches de la liste et du détail.
func (m *ordersScreen) handleKey(pressed string) tea.Cmd {
	if m.state == stateLoading {
		return nil
	}

	switch pressed {
	case "esc", "backspace":
		m.state = stateList
		m.after = stateList
	case "up", "k":
		if m.state == stateList {
			m.table.Move(-1)
		}
	case "down", "j":
		if m.state == stateList {
			m.table.Move(1)
		}
	case "enter":
		if _, ok := m.table.Selected(); ok {
			m.state = stateDetail
			m.after = stateDetail
		}
	case "r":
		return m.reload()
	case "s":
		order, ok := m.table.Selected()
		if !ok {
			return nil
		}
		if order.Status == api.StatusDelivered || order.Status == api.StatusCancelled {
			return notify(errors.New("Une commande livrée ou annulée ne peut plus changer de statut"))
		}
		return m.open(statusDialog(m.server, order))
	case "n":
		// Le formulaire a besoin de la liste des clients et des produits : on les demande d'abord au serveur
		server := m.server
		return func() tea.Msg {
			users, err := server.ListUsers()
			if err != nil {
				return orderFormDataMsg{err: err}
			}
			products, err := server.ListProducts()
			return orderFormDataMsg{users: users, products: products, err: err}
		}
	}

	return nil
}

// open affiche une fenêtre par-dessus l'onglet.
func (m *ordersScreen) open(dialog *ui.Dialog) tea.Cmd {
	m.dialog = dialog
	return dialog.Init()
}

func (m *ordersScreen) View() string {
	var page string

	switch {
	case m.state == stateLoading:
		page = m.spinner.View() + ui.MutedStyle.Render(" Chargement des commandes...")
	case m.err != nil:
		page = ui.ErrorStyle.Render("✘ "+m.err.Error()) + "\n\n" + ui.MutedStyle.Render("r pour réessayer")
	case len(m.table.Orders) == 0:
		page = lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center,
			ui.MutedStyle.Render("Aucune commande pour le moment.\nn pour en créer une."))
	case m.state == stateDetail:
		order, _ := m.table.Selected()
		page = ui.OrderDetail(order)
	default:
		page = m.table.View(m.height)
	}

	if m.dialog != nil {
		return ui.Overlay(page, m.dialog.View(), m.width, m.height)
	}

	return page
}

func (m *ordersScreen) Help() []key.Binding {
	switch {
	case m.dialog != nil:
		return m.dialog.Help()
	case m.state == stateDetail:
		return []key.Binding{statusKey, backKey}
	case m.state == stateList:
		return []key.Binding{moveKey, detailKey, statusKey, newKey, refreshKey}
	}

	return nil
}

// KeepsTab : tant qu'une fenêtre est ouverte, on reste sur l'onglet.
func (m *ordersScreen) KeepsTab() bool {
	return m.dialog != nil
}

// statusDialog demande le nouveau statut d'une commande, et la raison si elle est annulée.
func statusDialog(server *client.Client, order api.Order) *ui.Dialog {
	var status, reason string

	options := make([]huh.Option[string], 0, len(api.OrderStatuses))
	for _, s := range api.OrderStatuses {
		if s != order.Status {
			options = append(options, huh.NewOption(api.StatusLabel(s), s))
		}
	}

	form := huh.NewForm(
		huh.NewGroup(
			huh.NewSelect[string]().Title("Nouveau statut").
				Description("Actuellement : "+api.StatusLabel(order.Status)).
				Options(options...).Value(&status),
		),
		// Cette page n'apparaît que si l'on annule la commande
		huh.NewGroup(
			huh.NewInput().Title("Raison de l'annulation").Value(&reason).Validate(required("La raison")),
		).WithHideFunc(func() bool { return status != api.StatusCancelled }),
	)

	return ui.NewDialog("Statut de "+order.Reference, form, func() tea.Msg {
		updated, err := server.UpdateOrderStatus(order.Reference, status, reason)
		if err != nil {
			return ui.Notice("", err)
		}

		return ui.Notice(updated.Reference+" : "+api.StatusLabel(updated.Status), nil)
	})
}

// newOrderDialog est la première fenêtre de création d'une commande pour un client :
// on choisit le client puis on coche un ou plusieurs produits. Les quantités sont demandées ensuite.
func newOrderDialog(users []api.User, products []api.Product) *ui.Dialog {
	var userID int
	var references []string

	clientOptions := make([]huh.Option[int], 0, len(users))
	for _, user := range users {
		if user.Role == api.RoleClient {
			clientOptions = append(clientOptions, huh.NewOption(user.Email, user.ID))
		}
	}

	productsByReference := make(map[string]api.Product)
	productOptions := make([]huh.Option[string], 0, len(products))
	for _, p := range products {
		productsByReference[p.Reference] = p
		label := fmt.Sprintf("%s · %s · %s", p.Reference, p.Title, ui.Euros(p.Price))
		productOptions = append(productOptions, huh.NewOption(label, p.Reference))
	}

	if len(clientOptions) == 0 || len(productOptions) == 0 {
		return ui.NewDialog("Nouvelle commande", huh.NewForm(huh.NewGroup(
			huh.NewNote().Title("Impossible de créer une commande").
				Description("Il faut au moins un compte client et un produit."),
		)), func() tea.Msg { return nil })
	}

	form := huh.NewForm(
		huh.NewGroup(
			// Height limite la hauteur de la liste quand il y a beaucoup de choix (le titre compte pour une ligne)
			huh.NewSelect[int]().Title("Client").Options(clientOptions...).
				Height(min(8, len(clientOptions)+1)).Value(&userID),
		),
		huh.NewGroup(
			huh.NewMultiSelect[string]().Title("Produits").
				Description("espace pour cocher, entrée pour valider").
				Options(productOptions...).Filterable(false).
				Height(min(10, len(productOptions)+2)).Value(&references),
		),
	)

	return ui.NewDialog("Nouvelle commande", form, func() tea.Msg {
		if len(references) == 0 {
			return ui.Notice("", errors.New("Aucun produit coché : la commande n'a pas été créée"))
		}

		chosen := make([]api.Product, 0, len(references))
		for _, reference := range references {
			chosen = append(chosen, productsByReference[reference])
		}

		return orderProductsMsg{userID: userID, products: chosen}
	})
}

// quantitiesDialog est la seconde fenêtre : une quantité par produit choisi, puis la commande est envoyée.
func quantitiesDialog(server *client.Client, userID int, products []api.Product) *ui.Dialog {
	// Une variable par champ : quantities[i] est la quantité du produit products[i]
	quantities := make([]string, len(products))
	fields := make([]huh.Field, 0, len(products))
	for i, p := range products {
		quantities[i] = "1"
		fields = append(fields, huh.NewInput().
			Title(p.Title).
			Description(p.Reference+" · "+ui.Euros(p.Price)).
			Value(&quantities[i]).
			Validate(validQuantity))
	}

	form := huh.NewForm(huh.NewGroup(fields...))

	return ui.NewDialog("Quantités", form, func() tea.Msg {
		lines := make([]api.OrderLine, 0, len(products))
		for i, p := range products {
			quantity, _ := strconv.Atoi(strings.TrimSpace(quantities[i]))
			lines = append(lines, api.OrderLine{ProductReference: p.Reference, Quantity: quantity})
		}

		created, err := server.CreateOrder(api.CreateOrderRequest{UserID: userID, Lines: lines})
		if err != nil {
			return ui.Notice("", err)
		}

		return ui.Notice(fmt.Sprintf("Commande %s créée pour %s (%s TTC)",
			created.Reference, created.UserEmail, ui.Euros(created.Total)), nil)
	})
}

// validQuantity vérifie qu'une quantité est un nombre entre 1 et 99 (la même limite que le serveur).
func validQuantity(input string) error {
	quantity, err := strconv.Atoi(strings.TrimSpace(input))
	if err != nil || quantity < 1 || quantity > 99 {
		return errors.New("Entrez une quantité entre 1 et 99")
	}

	return nil
}

// notify retourne une commande qui affiche une erreur dans une notification.
func notify(err error) tea.Cmd {
	return func() tea.Msg { return ui.Notice("", err) }
}
