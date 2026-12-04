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
// puis le détail d'une commande (avancement et produits).
type ordersModel struct {
	server *client.Client

	state         browserState
	table         ui.OrderTable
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
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height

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

func (m *ordersModel) View() string {
	switch m.state {
	case stateLoading:
		return m.spinner.View() + ui.MutedStyle.Render(" Chargement des commandes...")

	case stateDetail:
		order, _ := m.table.Selected()
		return ui.OrderDetail(order)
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
	switch m.state {
	case stateDetail:
		return []key.Binding{backKey}
	case stateList:
		return []key.Binding{moveKey, detailKey, refreshKey}
	}

	return nil
}

func (m *ordersModel) KeepsTab() bool {
	return false
}

var detailKey = key.NewBinding(key.WithKeys("enter"), key.WithHelp("entrée", "détail"))
