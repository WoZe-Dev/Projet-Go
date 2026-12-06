package main

import (
	"errors"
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

// Styles propres à la mise en page de cet écran. Les couleurs et les styles communs
// (badge, étiquette, prix...) viennent de internal/ui.
var (
	detailHeaderStyle = lipgloss.NewStyle().
				BorderStyle(lipgloss.NormalBorder()).
				BorderBottom(true).
				BorderForeground(ui.Orange).
				PaddingBottom(1).
				MarginBottom(1)

	// Raccourcis affichés en bas de l'écran
	openKey    = key.NewBinding(key.WithKeys("enter"), key.WithHelp("entrée", "ouvrir"))
	filterKey  = key.NewBinding(key.WithKeys("/"), key.WithHelp("/", "filtrer"))
	refreshKey = key.NewBinding(key.WithKeys("r"), key.WithHelp("r", "actualiser"))
	moveKey    = key.NewBinding(key.WithKeys("up", "down"), key.WithHelp("↑/↓", "choisir"))
	scrollKey  = key.NewBinding(key.WithKeys("up", "down"), key.WithHelp("↑/↓", "défiler"))
	backKey    = key.NewBinding(key.WithKeys("esc"), key.WithHelp("échap", "retour"))
	deleteKey  = key.NewBinding(key.WithKeys("d"), key.WithHelp("d", "supprimer mon annonce"))
	keepKey    = key.NewBinding(key.WithKeys("enter"), key.WithHelp("entrée", "garder le filtre"))
	clearKey   = key.NewBinding(key.WithKeys("esc"), key.WithHelp("échap", "effacer"))
	allKey     = key.NewBinding(key.WithKeys("x"), key.WithHelp("x", "toutes les annonces"))
)

// searchBannerHeight : lignes occupées par le bandeau de recherche (le bandeau et une ligne vide)
const searchBannerHeight = 2

// productItem adapte api.Product à l'interface list.DefaultItem de Bubbles.
type productItem struct {
	product api.Product
}

func (i productItem) Title() string {
	return fmt.Sprintf("[%s] %s", i.product.Reference, i.product.Title)
}

func (i productItem) Description() string {
	return fmt.Sprintf("%s  •  %s  •  %s  •  %s",
		formatProductPrice(i.product),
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

// productsModel est l'onglet "Annonces" : chargement, liste filtrable et fiche produit défilable.
// Il respecte l'interface ui.Screen pour être affiché dans l'application.
type productsModel struct {
	apiClient      *client.Client
	connectedEmail string
	// search contient les critères de la recherche en cours (onglet "Rechercher"), nil : toutes les annonces
	search *api.ProductSearch

	state  browserState
	width  int
	height int
	err    error

	spinner  spinner.Model
	list     list.Model
	viewport viewport.Model
	selected *api.Product
}

func newProductsModel(apiClient *client.Client, connectedEmail string) *productsModel {
	sp := spinner.New(
		spinner.WithSpinner(spinner.Dot),
		spinner.WithStyle(lipgloss.NewStyle().Foreground(ui.Orange)),
	)

	delegate := list.NewDefaultDelegate()
	delegate.Styles.SelectedTitle = delegate.Styles.SelectedTitle.
		Foreground(ui.Orange).
		BorderLeftForeground(ui.Orange)
	delegate.Styles.SelectedDesc = delegate.Styles.SelectedDesc.
		Foreground(ui.Amber).
		BorderLeftForeground(ui.Orange)

	l := list.New(nil, delegate, 80, 20)
	// Le nom de l'onglet et l'aide sont déjà affichés par l'application
	l.SetShowTitle(false)
	l.SetShowHelp(false)
	l.SetStatusBarItemName("annonce", "annonces")
	l.FilterInput.Prompt = "Filtrer : "
	// q et échap ne quittent plus : on change d'onglet avec tab et on quitte avec ctrl+c
	l.KeyMap.Quit.SetEnabled(false)

	vp := viewport.New(viewport.WithWidth(76), viewport.WithHeight(16))
	// Les flèches suffisent pour défiler : on garde les lettres libres (d supprime l'annonce)
	vp.KeyMap.HalfPageDown.SetEnabled(false)

	return &productsModel{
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

// newSearchResultsModel crée l'onglet "Annonces" qui n'affiche que les résultats d'une recherche.
// Il garde le titre "Annonces" : il remplace donc l'onglet "Annonces" de l'application.
func newSearchResultsModel(apiClient *client.Client, connectedEmail string, search api.ProductSearch) *productsModel {
	m := newProductsModel(apiClient, connectedEmail)
	m.search = &search

	return m
}

func (m *productsModel) Title() string {
	return "Annonces"
}

// Init recharge les annonces à chaque fois que l'onglet est affiché, pour voir les nouvelles annonces.
func (m *productsModel) Init() tea.Cmd {
	m.state = stateLoading
	m.err = nil
	return tea.Batch(m.spinner.Tick, m.loadProductsCmd())
}

// KeepsTab est vrai pendant la saisie du filtre : tab sert alors à valider le filtre.
func (m *productsModel) KeepsTab() bool {
	return m.list.FilterState() == list.Filtering
}

// Help retourne les raccourcis de l'état affiché (liste, filtre ou fiche).
func (m *productsModel) Help() []key.Binding {
	switch {
	case m.state == stateDetail:
		bindings := []key.Binding{scrollKey, backKey}
		if m.connectedEmail != "" {
			bindings = append(bindings, addToBasketKey)
		}
		if m.selected != nil && m.isOwner(*m.selected) {
			bindings = append(bindings, deleteKey)
		}
		return bindings
	case m.list.FilterState() == list.Filtering:
		return []key.Binding{keepKey, clearKey}
	case m.state == stateList:
		bindings := []key.Binding{moveKey, openKey, filterKey, refreshKey}
		if m.connectedEmail != "" {
			bindings = append(bindings, addToBasketKey)
		}
		if m.search != nil {
			bindings = append(bindings, allKey)
		}
		return bindings
	}
	return nil
}

// addToBasket ajoute un exemplaire du produit au panier. Le panier est lié à un compte :
// un visiteur doit d'abord se connecter.
func (m *productsModel) addToBasket(p api.Product) tea.Cmd {
	if m.connectedEmail == "" {
		return func() tea.Msg {
			return ui.Notice("", errors.New("Connectez-vous pour ajouter des produits au panier"))
		}
	}

	return addToBasketCmd(m.apiClient, p)
}

// loadProductsCmd charge les annonces : les résultats de la recherche en cours, ou toutes les annonces.
func (m *productsModel) loadProductsCmd() tea.Cmd {
	search := m.search

	return func() tea.Msg {
		if search != nil {
			products, err := m.apiClient.SearchProducts(*search)
			return productsLoadedMsg{products: products, err: err}
		}

		products, err := m.apiClient.ListProducts()
		return productsLoadedMsg{products: products, err: err}
	}
}

func (m *productsModel) deleteProductCmd(id int) tea.Cmd {
	return func() tea.Msg {
		message, err := m.apiClient.DeleteProduct(id)
		return productDeletedMsg{message: message, err: err}
	}
}

func (m *productsModel) Update(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.resizeComponents()
		if m.state == stateDetail && m.selected != nil {
			m.viewport.SetContent(m.renderProductDetail(*m.selected))
		}
		return nil

	case productsLoadedMsg:
		if msg.err != nil {
			m.err = msg.err
			m.state = stateList
			return nil
		}
		m.err = nil
		items := make([]list.Item, 0, len(msg.products))
		for _, p := range msg.products {
			items = append(items, productItem{product: p})
		}
		m.list.SetItems(items)
		m.state = stateList
		return nil

	case productDeletedMsg:
		if msg.err != nil {
			return func() tea.Msg { return ui.Notice("", msg.err) }
		}
		// Retour à la liste rechargée, et notification du succès
		m.selected = nil
		return tea.Batch(m.Init(), func() tea.Msg { return ui.Notice(msg.message, nil) })

	case spinner.TickMsg:
		if m.state == stateLoading {
			var cmd tea.Cmd
			m.spinner, cmd = m.spinner.Update(msg)
			return cmd
		}

	case tea.KeyPressMsg:
		switch m.state {
		case stateList:
			// Si l'utilisateur est en train de taper dans le filtre "/", on laisse la liste gérer la touche.
			if m.list.FilterState() == list.Filtering {
				break
			}
			switch msg.String() {
			case "r":
				return m.Init()
			case "x":
				// Fin de la recherche : on réaffiche toutes les annonces
				if m.search != nil {
					m.search = nil
					m.resizeComponents()
					return m.Init()
				}
			case "a":
				if item, ok := m.list.SelectedItem().(productItem); ok {
					return m.addToBasket(item.product)
				}
			case "enter":
				if item, ok := m.list.SelectedItem().(productItem); ok {
					p := item.product
					m.selected = &p
					m.err = nil
					m.viewport.SetContent(m.renderProductDetail(p))
					m.viewport.GotoTop()
					m.state = stateDetail
					return nil
				}
			}

		case stateDetail:
			switch msg.String() {
			case "esc", "backspace":
				m.selected = nil
				m.state = stateList
				return nil
			case "a":
				if m.selected != nil {
					return m.addToBasket(*m.selected)
				}
			case "d":
				if m.selected != nil && m.isOwner(*m.selected) {
					return m.deleteProductCmd(m.selected.ID)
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

	return cmd
}

func (m *productsModel) resizeComponents() {
	listHeight := m.height
	if m.search != nil {
		// Le bandeau de recherche prend la place du haut de la liste
		listHeight = max(3, m.height-searchBannerHeight)
	}
	m.list.SetSize(m.width, listHeight)
	m.viewport.SetWidth(m.width)
	// La fiche garde 5 lignes pour son en-tête (titre, prix, marge et trait orange)
	m.viewport.SetHeight(max(3, m.height-5))
}

func (m *productsModel) isOwner(p api.Product) bool {
	return m.connectedEmail != "" && strings.EqualFold(m.connectedEmail, p.SellerEmail)
}

func (m *productsModel) renderProductDetail(p api.Product) string {
	tags := lipgloss.JoinHorizontal(
		lipgloss.Top,
		ui.TagStyle.Render("Catégorie : "+p.Category),
		" ",
		ui.TagStyle.Render("État : "+p.Condition),
		" ",
		ui.TagStyle.Render("Lieu : "+p.Location),
	)

	descriptionBox := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(ui.Gray).
		Padding(1, 2).
		Width(max(36, m.viewport.Width()-2)).
		Render(p.Description)

	meta := ui.MutedStyle.Render(fmt.Sprintf(
		"Vendeur : %s  •  Publiée le %s",
		p.SellerEmail,
		p.CreatedAt.Local().Format("02/01/2006 à 15:04"),
	))

	return fmt.Sprintf("%s\n\n%s\n\n%s", tags, descriptionBox, meta)
}

func (m *productsModel) View() string {
	switch m.state {
	case stateLoading:
		return m.spinner.View() + ui.MutedStyle.Render(" Chargement des annonces...")

	case stateList:
		if m.err != nil {
			return ui.ErrorStyle.Render("✘ "+m.err.Error()) + "\n\n" + ui.MutedStyle.Render("r pour réessayer")
		}
		if m.search != nil {
			return m.searchBanner() + "\n\n" + m.searchResultsView()
		}
		if len(m.list.Items()) == 0 {
			// lipgloss.Place centre un texte dans un rectangle de la taille de l'onglet.
			return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center,
				ui.MutedStyle.Render("Aucune annonce pour le moment."))
		}
		return m.list.View()

	case stateDetail:
		if m.selected == nil {
			return ""
		}
		p := *m.selected
		header := detailHeaderStyle.Width(m.width).Render(
			fmt.Sprintf("%s  %s\n%s",
				ui.LogoStyle.Render(p.Title),
				ui.BadgeStyle.Render(p.Reference),
				ui.PriceStyle.Render(formatProductPrice(p)),
			),
		)
		return header + "\n" + m.viewport.View()
	}

	return ""
}

// searchBanner affiche les critères de la recherche en cours et le nombre d'annonces trouvées.
func (m *productsModel) searchBanner() string {
	count := len(m.list.Items())
	found := fmt.Sprintf("%d annonce trouvée", count)
	if count > 1 {
		found = fmt.Sprintf("%d annonces trouvées", count)
	}

	banner := ui.BadgeStyle.Render("Recherche") + " " + describeSearch(*m.search) + "  " + ui.MutedStyle.Render("("+found+")")

	// Le bandeau tient sur une ligne : s'il est trop long, il est coupé à la largeur de l'onglet
	return lipgloss.NewStyle().MaxWidth(m.width).Render(banner)
}

// searchResultsView affiche les annonces trouvées, ou un message si aucune ne correspond.
func (m *productsModel) searchResultsView() string {
	if len(m.list.Items()) > 0 {
		return m.list.View()
	}

	return lipgloss.Place(m.width, max(3, m.height-searchBannerHeight), lipgloss.Center, lipgloss.Center,
		ui.MutedStyle.Render("Aucune annonce ne correspond à votre recherche.\n\nx pour revoir toutes les annonces"))
}
