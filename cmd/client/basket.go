package main

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"leboncoin/internal/api"
	"leboncoin/internal/basket"
	"leboncoin/internal/client"
	"leboncoin/internal/ui"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"
	"charm.land/lipgloss/v2"
)

// Largeur des colonnes du panier
const (
	basketTitleWidth = 32
	basketPriceWidth = 12
)

var (
	basketPlusKey   = key.NewBinding(key.WithKeys("+", "-"), key.WithHelp("+/-", "quantité"))
	basketEditKey   = key.NewBinding(key.WithKeys("enter"), key.WithHelp("entrée", "saisir la quantité"))
	basketRemoveKey = key.NewBinding(key.WithKeys("d"), key.WithHelp("d", "retirer"))
	basketClearKey  = key.NewBinding(key.WithKeys("v"), key.WithHelp("v", "vider"))
	basketPayKey    = key.NewBinding(key.WithKeys("p"), key.WithHelp("p", "payer"))
	addToBasketKey  = key.NewBinding(key.WithKeys("a"), key.WithHelp("a", "ajouter au panier"))
)

// basketLoadedMsg est la réponse du serveur : le panier à jour, ou une erreur.
// notice est le message affiché après une modification réussie ("" : aucun message).
type basketLoadedMsg struct {
	basket api.Basket
	err    error
	notice string
}

// basketModel est l'onglet "Panier" : les produits du panier avec leur quantité et le total TTC.
// Le panier est enregistré sur le serveur : il est rechargé à chaque fois que l'onglet est affiché.
type basketModel struct {
	server *client.Client

	state         browserState
	basket        api.Basket
	cursor        int        // numéro de la ligne choisie
	dialog        *ui.Dialog // fenêtre ouverte (quantité, vidage ou paiement), nil quand elle est fermée
	paying        bool       // la fenêtre ouverte est celle du paiement : le panier est rechargé quand elle se ferme
	err           error
	spinner       spinner.Model
	width, height int
}

func newBasketModel(server *client.Client) *basketModel {
	return &basketModel{
		server:  server,
		spinner: spinner.New(spinner.WithSpinner(spinner.Dot), spinner.WithStyle(ui.LogoStyle)),
	}
}

func (m *basketModel) Title() string {
	return "Panier"
}

// Init recharge le panier à chaque fois que l'onglet est affiché (des produits ont pu être ajoutés).
func (m *basketModel) Init() tea.Cmd {
	m.state = stateLoading
	server := m.server

	return tea.Batch(m.spinner.Tick, func() tea.Msg {
		loaded, err := server.GetBasket()
		return basketLoadedMsg{basket: loaded, err: err}
	})
}

func (m *basketModel) Update(msg tea.Msg) tea.Cmd {
	if size, ok := msg.(tea.WindowSizeMsg); ok {
		m.width, m.height = size.Width, size.Height
	}

	// Quand une fenêtre est ouverte, elle reçoit tout. Sa réponse (le panier à jour) revient ensuite à l'onglet.
	if m.dialog != nil {
		cmd, done := m.dialog.Update(msg)
		if !done {
			return cmd
		}
		m.dialog = nil

		// Après un paiement (accepté ou refusé), le panier est rechargé : vide si la commande est créée,
		// avec le nouveau total s'il avait changé. cmd est nil quand la fenêtre est fermée sans payer.
		if m.paying {
			m.paying = false
			if cmd != nil {
				return tea.Batch(cmd, m.Init())
			}
		}
		return cmd
	}

	switch msg := msg.(type) {
	case basketLoadedMsg:
		m.state = stateList
		if msg.err != nil {
			// Panier pas encore chargé : l'erreur remplace l'onglet. Sinon, simple notification.
			if m.basket.Reference == "" {
				m.err = msg.err
				return nil
			}
			return func() tea.Msg { return ui.Notice("", msg.err) }
		}

		m.err = nil
		m.basket = msg.basket
		// Le panier a pu raccourcir : la ligne choisie doit rester dans la liste
		m.cursor = max(0, min(m.cursor, len(m.basket.Items)-1))

		if msg.notice != "" {
			return func() tea.Msg { return ui.Notice(msg.notice, nil) }
		}

	case spinner.TickMsg:
		if m.state == stateLoading {
			var cmd tea.Cmd
			m.spinner, cmd = m.spinner.Update(msg)
			return cmd
		}

	case tea.KeyPressMsg:
		if m.state != stateList {
			return nil
		}
		if msg.String() == "r" {
			return m.Init()
		}

		item, ok := m.selected()
		if !ok {
			return nil
		}

		switch msg.String() {
		case "up", "k":
			m.cursor = max(0, m.cursor-1)
		case "down", "j":
			m.cursor = min(len(m.basket.Items)-1, m.cursor+1)
		case "+":
			return m.setQuantity(item, item.Quantity+1)
		case "-":
			// À 1, le signe moins retire le produit (quantité 0)
			return m.setQuantity(item, item.Quantity-1)
		case "enter":
			m.dialog = quantityDialog(m.server, item)
			return m.dialog.Init()
		case "d":
			return m.remove(item)
		case "v":
			m.dialog = clearBasketDialog(m.server)
			return m.dialog.Init()
		case "p":
			return m.pay()
		}
	}

	return nil
}

// pay ouvre la fenêtre de paiement du panier. Le total affiché est envoyé au serveur,
// qui refuse le paiement si le total du panier a changé depuis (par exemple depuis une autre session).
func (m *basketModel) pay() tea.Cmd {
	server := m.server
	total := m.basket.TotalTTC

	m.paying = true
	m.dialog = paymentDialog(total, func(c api.Card) (api.Order, error) {
		return server.PayBasket(c, total)
	})

	return m.dialog.Init()
}

// selected retourne le produit choisi, et false si le panier est vide ou pas encore chargé.
func (m *basketModel) selected() (api.BasketItem, bool) {
	if m.err != nil || m.cursor < 0 || m.cursor >= len(m.basket.Items) {
		return api.BasketItem{}, false
	}

	return m.basket.Items[m.cursor], true
}

// setQuantity envoie la nouvelle quantité d'un produit au serveur (0 le retire du panier).
func (m *basketModel) setQuantity(item api.BasketItem, quantity int) tea.Cmd {
	server := m.server

	return func() tea.Msg {
		updated, err := server.UpdateBasketItem(item.ProductID, quantity)
		return basketLoadedMsg{basket: updated, err: err, notice: quantityNotice(item.Title, quantity)}
	}
}

// remove retire un produit du panier.
func (m *basketModel) remove(item api.BasketItem) tea.Cmd {
	server := m.server

	return func() tea.Msg {
		updated, err := server.RemoveFromBasket(item.ProductID)
		return basketLoadedMsg{basket: updated, err: err, notice: quantityNotice(item.Title, 0)}
	}
}

// quantityDialog ouvre une fenêtre pour saisir la quantité d'un produit du panier.
func quantityDialog(server *client.Client, item api.BasketItem) *ui.Dialog {
	quantity := strconv.Itoa(item.Quantity)

	form := huh.NewForm(huh.NewGroup(
		huh.NewInput().Title("Quantité").
			Description(fmt.Sprintf("De 0 à %d (0 retire le produit du panier)", basket.MaxQuantity)).
			CharLimit(2).Value(&quantity).
			Validate(func(text string) error {
				_, err := parseQuantity(text)
				return err
			}),
	))

	return ui.NewDialog(shorten(item.Title, 40), form, func() tea.Msg {
		newQuantity, err := parseQuantity(quantity)
		if err != nil {
			return ui.Notice("", err)
		}

		updated, err := server.UpdateBasketItem(item.ProductID, newQuantity)
		return basketLoadedMsg{basket: updated, err: err, notice: quantityNotice(item.Title, newQuantity)}
	})
}

// clearBasketDialog demande une confirmation avant de vider le panier.
func clearBasketDialog(server *client.Client) *ui.Dialog {
	var confirmed bool

	form := huh.NewForm(huh.NewGroup(
		huh.NewConfirm().Title("Retirer tous les produits du panier ?").
			Affirmative("Vider").Negative("Annuler").Value(&confirmed),
	))

	return ui.NewDialog("Vider le panier", form, func() tea.Msg {
		if !confirmed {
			return nil
		}

		updated, err := server.ClearBasket()
		return basketLoadedMsg{basket: updated, err: err, notice: "Panier vidé"}
	})
}

// addToBasketCmd ajoute un exemplaire d'un produit au panier (touche a de l'onglet "Annonces").
func addToBasketCmd(server *client.Client, p api.Product) tea.Cmd {
	return func() tea.Msg {
		updated, err := server.AddToBasket(p.ID, 1)
		if err != nil {
			return ui.Notice("", err)
		}

		return ui.Notice(fmt.Sprintf("« %s » ajouté au panier (total %s TTC)",
			shorten(p.Title, 30), ui.Euros(updated.TotalTTC)), nil)
	}
}

// parseQuantity convertit une quantité saisie en nombre entier et vérifie qu'elle est entre 0 et basket.MaxQuantity.
func parseQuantity(text string) (int, error) {
	quantity, err := strconv.Atoi(strings.TrimSpace(text))
	if err != nil {
		return 0, errors.New("Entrez un nombre entier, par exemple 2")
	}

	return quantity, basket.CheckQuantity(quantity, 0)
}

// quantityNotice retourne le message affiché après un changement de quantité.
func quantityNotice(title string, quantity int) string {
	if quantity == 0 {
		return fmt.Sprintf("« %s » retiré du panier", shorten(title, 30))
	}

	return fmt.Sprintf("« %s » : quantité %d", shorten(title, 30), quantity)
}

// shorten coupe un texte trop long et ajoute "…". []rune compte les caractères (un "é" est un seul caractère).
func shorten(text string, width int) string {
	runes := []rune(text)
	if len(runes) <= width {
		return text
	}

	return string(runes[:width-1]) + "…"
}

func (m *basketModel) View() string {
	page := m.page()
	if m.dialog != nil {
		return ui.Overlay(page, m.dialog.View(), m.width, m.height)
	}

	return page
}

// page dessine l'onglet sans la fenêtre ouverte.
func (m *basketModel) page() string {
	if m.state == stateLoading {
		return m.spinner.View() + ui.MutedStyle.Render(" Chargement du panier...")
	}
	if m.err != nil {
		return ui.ErrorStyle.Render("✘ "+m.err.Error()) + "\n\n" + ui.MutedStyle.Render("r pour réessayer")
	}

	header := ui.BadgeStyle.Render(m.basket.Reference) + " " + ui.LogoStyle.Render("Mon panier")

	if len(m.basket.Items) == 0 {
		empty := ui.MutedStyle.Render("Votre panier est vide.\n\nDans l'onglet Annonces, choisissez un produit et appuyez sur a.")
		return header + "\n\n" + lipgloss.Place(m.width, max(3, m.height-2), lipgloss.Center, lipgloss.Center, empty)
	}

	lines := []string{
		header,
		"",
		ui.MutedStyle.Render(basketLine(" ", "Produit", "Prix TTC", "Qté", "Total TTC")),
	}

	// Seules les lignes qui tiennent dans l'onglet sont affichées : 6 lignes sont prises par l'en-tête,
	// les titres des colonnes, le trait, la livraison et le total. La liste défile pour garder la ligne choisie visible.
	visible := max(1, m.height-6)
	first := max(0, m.cursor-visible+1)
	last := min(len(m.basket.Items), first+visible)

	for i := first; i < last; i++ {
		item := m.basket.Items[i]
		marker := " "
		if i == m.cursor {
			marker = "›"
		}

		line := basketLine(marker, shorten(item.Title, basketTitleWidth), ui.Euros(item.UnitPriceTTC),
			strconv.Itoa(item.Quantity), ui.Euros(item.TotalTTC))
		if i == m.cursor {
			line = ui.LogoStyle.Render(line)
		}
		lines = append(lines, line)
	}

	// La ligne du total reprend les mêmes colonnes, avec le montant en vert dans la dernière
	totalLabel := fmt.Sprintf("  %-*s %*s %5s ", basketTitleWidth, "Total TTC", basketPriceWidth, "", "")
	total := ui.PriceStyle.Render(fmt.Sprintf("%*s", basketPriceWidth, ui.Euros(m.basket.TotalTTC)))

	lines = append(lines,
		ui.MutedStyle.Render(strings.Repeat("─", lipgloss.Width(basketLine(" ", "", "", "", "")))),
		basketLine(" ", "Livraison", "", "", "gratuite"),
		totalLabel+total,
	)

	return strings.Join(lines, "\n")
}

// basketLine aligne une ligne du panier en colonnes : repère de la ligne choisie, produit, prix, quantité, total.
// %-*s complète le texte avec des espaces à droite (aligné à gauche), %*s à gauche (aligné à droite).
func basketLine(marker, title, unitPrice, quantity, total string) string {
	return fmt.Sprintf("%s %-*s %*s %5s %*s",
		marker, basketTitleWidth, title, basketPriceWidth, unitPrice, quantity, basketPriceWidth, total)
}

func (m *basketModel) Help() []key.Binding {
	if m.dialog != nil {
		return m.dialog.Help()
	}
	if m.state != stateList {
		return nil
	}
	if _, ok := m.selected(); !ok {
		return []key.Binding{refreshKey}
	}

	return []key.Binding{moveKey, basketPlusKey, basketEditKey, basketRemoveKey, basketClearKey, basketPayKey, refreshKey}
}

// KeepsTab garde l'onglet affiché tant qu'une fenêtre est ouverte.
func (m *basketModel) KeepsTab() bool {
	return m.dialog != nil
}
