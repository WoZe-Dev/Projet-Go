package main

import (
	"fmt"
	"strings"

	"leboncoin/internal/api"
	"leboncoin/internal/client"
	"leboncoin/internal/ui"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/list"
	"charm.land/bubbles/v2/spinner"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

const (
	leboncoinOrange = "#EC5A13"
	leboncoinAmber  = "#FF8A4C"
)

var (
	tuiContainerStyle = lipgloss.NewStyle().Padding(1, 2)

	badgeStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FFFFFF")).
			Background(lipgloss.Color(leboncoinOrange)).
			Bold(true).
			Padding(0, 1)

	tagStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color(leboncoinAmber)).
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("8")).
			Padding(0, 1)

	detailHeaderStyle = lipgloss.NewStyle().
				BorderStyle(lipgloss.NormalBorder()).
				BorderBottom(true).
				BorderForeground(lipgloss.Color(leboncoinOrange)).
				PaddingBottom(1).
				MarginBottom(1)

	detailFooterStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("8")).
				MarginTop(1)

	statusBannerStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("10")).
				Bold(true).
				MarginBottom(1)
)

// productItem adapte api.Product à l'interface list.DefaultItem de Bubbles.
type productItem struct {
	product api.Product
}

func (i productItem) Title() string {
	return fmt.Sprintf("[%s] %s", i.product.Reference, i.product.Title)
}

func (i productItem) Description() string {
	return fmt.Sprintf("%s  •  %s  •  %s  •  %s",
		formatPrice(i.product.Price),
		i.product.Category,
		i.product.Condition,
		i.product.Location,
	)
}

func (i productItem) FilterValue() string {
	return strings.Join([]string{
		i.product.Reference,
		i.product.Title,
		i.product.Category,
		i.product.Location,
	}, " ")
}

// Messages asynchrones Bubble Tea pour les appels réseau.
type productsLoadedMsg struct {
	products []api.Product
	err      error
}

type productDeletedMsg struct {
	message string
	err     error
}

type browserState int

const (
	stateLoading browserState = iota
	stateList
	stateDetail
)

// productsModel est le modèle Bubble Tea qui gère le chargement, la liste filtrable
// et la fiche produit défilable.
type productsModel struct {
	apiClient      *client.Client
	connectedEmail string

	state  browserState
	width  int
	height int
	status string
	err    error

	spinner  spinner.Model
	list     list.Model
	viewport viewport.Model
	selected *api.Product
}

func newProductsModel(apiClient *client.Client, connectedEmail string) productsModel {
	sp := spinner.New(
		spinner.WithSpinner(spinner.Dot),
		spinner.WithStyle(lipgloss.NewStyle().Foreground(lipgloss.Color(leboncoinOrange))),
	)

	delegate := list.NewDefaultDelegate()
	delegate.Styles.SelectedTitle = delegate.Styles.SelectedTitle.
		Foreground(lipgloss.Color(leboncoinOrange)).
		BorderLeftForeground(lipgloss.Color(leboncoinOrange))
	delegate.Styles.SelectedDesc = delegate.Styles.SelectedDesc.
		Foreground(lipgloss.Color(leboncoinAmber)).
		BorderLeftForeground(lipgloss.Color(leboncoinOrange))

	l := list.New(nil, delegate, 80, 20)
	l.Title = "leboncoin — Annonces"
	l.Styles.Title = lipgloss.NewStyle().
		Background(lipgloss.Color(leboncoinOrange)).
		Foreground(lipgloss.Color("#FFFFFF")).
		Bold(true).
		Padding(0, 1)
	l.SetStatusBarItemName("annonce", "annonces")
	l.AdditionalShortHelpKeys = func() []key.Binding {
		return []key.Binding{
			key.NewBinding(key.WithKeys("enter"), key.WithHelp("entrée", "ouvrir")),
			key.NewBinding(key.WithKeys("r"), key.WithHelp("r", "actualiser")),
		}
	}

	vp := viewport.New(viewport.WithWidth(76), viewport.WithHeight(16))

	return productsModel{
		apiClient:      apiClient,
		connectedEmail: connectedEmail,
		state:          stateLoading,
		width:          80,
		height:         24,
		spinner:        sp,
		list:           l,
		viewport:       vp,
	}
}

func (m productsModel) Init() tea.Cmd {
	return tea.Batch(m.spinner.Tick, m.loadProductsCmd())
}

func (m productsModel) loadProductsCmd() tea.Cmd {
	return func() tea.Msg {
		products, err := m.apiClient.ListProducts()
		return productsLoadedMsg{products: products, err: err}
	}
}

func (m productsModel) deleteProductCmd(id int) tea.Cmd {
	return func() tea.Msg {
		message, err := m.apiClient.DeleteProduct(id)
		return productDeletedMsg{message: message, err: err}
	}
}

func (m productsModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.resizeComponents()
		if m.state == stateDetail && m.selected != nil {
			m.viewport.SetContent(m.renderProductDetail(*m.selected))
		}
		return m, nil

	case productsLoadedMsg:
		if msg.err != nil {
			m.err = msg.err
			m.state = stateList
			return m, nil
		}
		m.err = nil
		items := make([]list.Item, 0, len(msg.products))
		for _, p := range msg.products {
			items = append(items, productItem{product: p})
		}
		m.list.SetItems(items)
		m.state = stateList
		return m, nil

	case productDeletedMsg:
		if msg.err != nil {
			m.err = msg.err
			return m, nil
		}
		m.err = nil
		m.status = msg.message
		m.selected = nil
		m.state = stateLoading
		return m, tea.Batch(m.spinner.Tick, m.loadProductsCmd())

	case spinner.TickMsg:
		if m.state == stateLoading {
			var cmd tea.Cmd
			m.spinner, cmd = m.spinner.Update(msg)
			return m, cmd
		}

	case tea.KeyPressMsg:
		switch m.state {
		case stateLoading:
			if msg.String() == "ctrl+c" || msg.String() == "q" || msg.String() == "esc" {
				return m, tea.Quit
			}

		case stateList:
			// Si l'utilisateur est en train de taper dans le filtre "/", on laisse la liste gérer la touche.
			if m.list.FilterState() == list.Filtering {
				break
			}
			switch msg.String() {
			case "ctrl+c", "q", "esc":
				return m, tea.Quit
			case "r":
				m.status = ""
				m.err = nil
				m.state = stateLoading
				return m, tea.Batch(m.spinner.Tick, m.loadProductsCmd())
			case "enter":
				if item, ok := m.list.SelectedItem().(productItem); ok {
					p := item.product
					m.selected = &p
					m.status = ""
					m.err = nil
					m.viewport.SetContent(m.renderProductDetail(p))
					m.viewport.GotoTop()
					m.state = stateDetail
					return m, nil
				}
			}

		case stateDetail:
			switch msg.String() {
			case "ctrl+c", "q":
				return m, tea.Quit
			case "esc", "backspace":
				m.selected = nil
				m.err = nil
				m.state = stateList
				return m, nil
			case "d":
				if m.selected != nil && m.isOwner(*m.selected) {
					return m, m.deleteProductCmd(m.selected.ID)
				}
			}
		}
	}

	var cmd tea.Cmd
	switch m.state {
	case stateList:
		m.list, cmd = m.list.Update(msg)
	case stateDetail:
		m.viewport, cmd = m.viewport.Update(msg)
	}

	return m, cmd
}

func (m *productsModel) resizeComponents() {
	innerW := max(40, m.width-4)
	innerH := max(10, m.height-4)
	m.list.SetSize(innerW, innerH)
	m.viewport.SetWidth(innerW)
	m.viewport.SetHeight(max(6, innerH-5))
}

func (m productsModel) isOwner(p api.Product) bool {
	return m.connectedEmail != "" && strings.EqualFold(m.connectedEmail, p.SellerEmail)
}

func (m productsModel) renderProductDetail(p api.Product) string {
	tags := lipgloss.JoinHorizontal(
		lipgloss.Top,
		tagStyle.Render("Catégorie : "+p.Category),
		" ",
		tagStyle.Render("État : "+p.Condition),
		" ",
		tagStyle.Render("Lieu : "+p.Location),
	)

	descriptionBox := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("8")).
		Padding(1, 2).
		Width(max(36, m.viewport.Width()-2)).
		Render(p.Description)

	meta := mutedStyle.Render(fmt.Sprintf(
		"Vendeur : %s  •  Publiée le %s",
		p.SellerEmail,
		p.CreatedAt.Local().Format("02/01/2006 à 15:04"),
	))

	return fmt.Sprintf("%s\n\n%s\n\n%s", tags, descriptionBox, meta)
}

func (m productsModel) View() tea.View {
	var body string

	switch m.state {
	case stateLoading:
		body = fmt.Sprintf("\n%s Chargement des annonces...", m.spinner.View())

	case stateList:
		var parts []string
		if m.status != "" {
			parts = append(parts, statusBannerStyle.Render("✔ "+m.status))
		}
		if m.err != nil {
			parts = append(parts, errorStyle.Render("✘ "+m.err.Error()))
		}
		if len(m.list.Items()) == 0 && m.err == nil {
			parts = append(parts,
				badgeStyle.Render("leboncoin — Annonces"),
				"",
				mutedStyle.Render("Aucune annonce pour le moment."),
				detailFooterStyle.Render("r actualiser • q retour au menu"),
			)
		} else {
			parts = append(parts, m.list.View())
		}
		body = strings.Join(parts, "\n")

	case stateDetail:
		if m.selected != nil {
			p := *m.selected
			header := detailHeaderStyle.Width(max(36, m.viewport.Width())).Render(
				fmt.Sprintf("%s  %s\n%s",
					logoStyle.Render(p.Title),
					badgeStyle.Render(p.Reference),
					priceStyle.Render(formatPrice(p.Price)),
				),
			)

			shortcuts := "↑/↓ défiler • échap retour à la liste"
			if m.isOwner(p) {
				shortcuts += " • d supprimer mon annonce"
			}
			shortcuts += fmt.Sprintf(" • q quitter (%d%%)", int(m.viewport.ScrollPercent()*100))

			var parts []string
			parts = append(parts, header)
			if m.err != nil {
				parts = append(parts, errorStyle.Render("✘ "+m.err.Error()))
			}
			parts = append(parts, m.viewport.View(), detailFooterStyle.Render(shortcuts))
			body = strings.Join(parts, "\n")
		}
	}

	v := tea.NewView(tuiContainerStyle.Render(body))
	v.AltScreen = true
	return v
}

// runProductsBrowser lance l'interface Bubble Tea / Bubbles pour parcourir les annonces.
func runProductsBrowser(apiClient *client.Client, connectedEmail string) {
	program := tea.NewProgram(newProductsModel(apiClient, connectedEmail))
	if _, err := program.Run(); err != nil {
		ui.Error(err)
	}
}
