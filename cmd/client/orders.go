package main

import (
	"leboncoin/internal/api"
	"leboncoin/internal/client"
	"leboncoin/internal/ui"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// ordersLoadedMsg est la réponse du serveur à la demande de la liste des commandes.
type ordersLoadedMsg struct {
	orders []api.Order
	err    error
}

// ordersModel est l'onglet "Mes commandes" : le tableau des commandes de l'utilisateur,
// puis le détail d'une commande (avancement et produits). Une commande "en attente" peut être payée.
type ordersModel struct {
	server *client.Client

	state         browserState
	table         ui.OrderTable
	dialog        *ui.Dialog // fenêtre de paiement, nil quand elle est fermée
	err           error
	spinner       spinner.Model
	width, height int
}

func newOrdersModel(server *client.Client) *ordersModel {
	return &ordersModel{
		server:  server,
		spinner: spinner.New(spinner.WithSpinner(spinner.Dot), spinner.WithStyle(ui.LogoStyle)),
	}
}

func (m *ordersModel) Title() string {
	return "Mes commandes"
}

// Init recharge les commandes à chaque fois que l'onglet est affiché (un statut a pu changer).
func (m *ordersModel) Init() tea.Cmd {
	m.state = stateLoading
	server := m.server

	return tea.Batch(m.spinner.Tick, func() tea.Msg {
		orders, err := server.ListMyOrders()
		return ordersLoadedMsg{orders: orders, err: err}
	})
}

func (m *ordersModel) Update(msg tea.Msg) tea.Cmd {
	if size, ok := msg.(tea.WindowSizeMsg); ok {
		m.width, m.height = size.Width, size.Height
	}

	// Pendant le paiement, la fenêtre reçoit tout. Quand le serveur a répondu,
	// la réponse est envoyée à l'application et les commandes sont rechargées (le statut a changé).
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
	case ordersLoadedMsg:
		m.err = msg.err
		m.table.Orders = msg.orders
		// La liste a pu raccourcir : on garde la ligne choisie dans le tableau
		m.table.Move(0)
		m.state = stateList

	case spinner.TickMsg:
		if m.state == stateLoading {
			var cmd tea.Cmd
			m.spinner, cmd = m.spinner.Update(msg)
			return cmd
		}

	case tea.KeyPressMsg:
		if msg.String() == "p" {
			return m.pay()
		}

		if m.state == stateDetail {
			if msg.String() == "esc" || msg.String() == "backspace" {
				m.state = stateList
			}
			return nil
		}

		switch msg.String() {
		case "up", "k":
			m.table.Move(-1)
		case "down", "j":
			m.table.Move(1)
		case "enter":
			if _, ok := m.table.Selected(); ok {
				m.state = stateDetail
			}
		case "r":
			return m.Init()
		}
	}

	return nil
}

// pay ouvre la fenêtre de paiement pour la commande choisie, si elle est en attente de paiement.
func (m *ordersModel) pay() tea.Cmd {
	if !m.canPay() {
		return nil
	}

	order, _ := m.table.Selected()
	server := m.server
	m.dialog = paymentDialog(order.Total, func(c api.Card) (api.Order, error) {
		return server.PayOrder(order.Reference, c)
	})

	return m.dialog.Init()
}

// canPay indique si la commande choisie peut être payée : seule une commande "en attente" se paie.
func (m *ordersModel) canPay() bool {
	order, ok := m.table.Selected()

	return ok && m.state != stateLoading && m.err == nil && order.Status == api.StatusPending
}

func (m *ordersModel) View() string {
	page := m.page()
	if m.dialog != nil {
		return ui.Overlay(page, m.dialog.View(), m.width, m.height)
	}

	return page
}

// page dessine l'onglet sans la fenêtre de paiement.
func (m *ordersModel) page() string {
	switch m.state {
	case stateLoading:
		return m.spinner.View() + ui.MutedStyle.Render(" Chargement des commandes...")

	case stateDetail:
		order, _ := m.table.Selected()
		detail := ui.OrderDetail(order)
		if m.canPay() {
			detail += "\n\n" + ui.MutedStyle.Render("Cette commande attend votre paiement : appuyez sur p pour payer.")
		}
		return detail
	}

	if m.err != nil {
		return ui.ErrorStyle.Render("✘ "+m.err.Error()) + "\n\n" + ui.MutedStyle.Render("r pour réessayer")
	}
	if len(m.table.Orders) == 0 {
		return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center,
			ui.MutedStyle.Render("Aucune commande pour le moment."))
	}

	return m.table.View(m.height)
}

func (m *ordersModel) Help() []key.Binding {
	if m.dialog != nil {
		return m.dialog.Help()
	}

	var bindings []key.Binding
	switch m.state {
	case stateDetail:
		bindings = []key.Binding{backKey}
	case stateList:
		bindings = []key.Binding{moveKey, detailKey, refreshKey}
	}
	if m.canPay() {
		bindings = append(bindings, payKey)
	}

	return bindings
}

// KeepsTab garde l'onglet affiché tant que la fenêtre de paiement est ouverte.
func (m *ordersModel) KeepsTab() bool {
	return m.dialog != nil
}

var (
	detailKey = key.NewBinding(key.WithKeys("enter"), key.WithHelp("entrée", "détail"))
	payKey    = key.NewBinding(key.WithKeys("p"), key.WithHelp("p", "payer"))
)
