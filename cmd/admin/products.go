package main

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"leboncoin/internal/api"
	"leboncoin/internal/client"
	"leboncoin/internal/product"
	"leboncoin/internal/ui"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"
	"charm.land/lipgloss/v2"
	"charm.land/lipgloss/v2/table"
)

type productsLoadedMsg struct {
	products []api.Product
	err      error
}

// productsScreen est l'onglet "Produits" : tableau des produits, fiche détaillée,
// création, modification et suppression.
type productsScreen struct {
	server *client.Client

	state screenState
	// after est l'état à retrouver après un rechargement (la liste, ou le détail après une modification)
	after         screenState
	selectedID    int // produit affiché en détail, pour le retrouver après un rechargement
	products      []api.Product
	cursor        int
	dialog        *ui.Dialog
	err           error
	spinner       spinner.Model
	width, height int
}

func newProductsScreen(server *client.Client) *productsScreen {
	return &productsScreen{
		server:  server,
		after:   stateList,
		spinner: spinner.New(spinner.WithSpinner(spinner.Dot), spinner.WithStyle(ui.LogoStyle)),
	}
}

func (m *productsScreen) Title() string {
	return "Produits"
}

// Init recharge les produits à chaque fois que l'onglet est affiché.
func (m *productsScreen) Init() tea.Cmd {
	m.after = stateList
	m.selectedID = 0

	return m.reload()
}

// reload demande la liste des produits au serveur.
func (m *productsScreen) reload() tea.Cmd {
	m.state = stateLoading
	server := m.server

	return tea.Batch(m.spinner.Tick, func() tea.Msg {
		products, err := server.ListAdminProducts()
		return productsLoadedMsg{products: products, err: err}
	})
}

func (m *productsScreen) Update(msg tea.Msg) tea.Cmd {
	if size, ok := msg.(tea.WindowSizeMsg); ok {
		m.width, m.height = size.Width, size.Height
	}

	// Même principe que les onglets Commandes et Utilisateurs : la fenêtre ouverte reçoit tout,
	// puis la liste est rechargée quand le serveur a répondu.
	if m.dialog != nil {
		cmd, done := m.dialog.Update(msg)
		if !done {
			return cmd
		}
		m.dialog = nil
		if cmd == nil {
			return nil
		}
		return tea.Batch(cmd, m.reload())
	}

	switch msg := msg.(type) {
	case productsLoadedMsg:
		m.err = msg.err
		m.products = msg.products
		m.cursor = max(0, min(m.cursor, len(m.products)-1))
		m.state = stateList
		// Si on était sur la fiche d'un produit, on y reste s'il existe toujours
		if m.after == stateDetail && m.selectedID != 0 {
			for i, p := range m.products {
				if p.ID == m.selectedID {
					m.cursor = i
					m.state = stateDetail
					break
				}
			}
		}
		if m.state == stateList {
			m.after = stateList
			m.selectedID = 0
		}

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

// handleKey réagit aux touches de la liste et de la fiche produit.
func (m *productsScreen) handleKey(pressed string) tea.Cmd {
	if m.state == stateLoading {
		return nil
	}

	switch pressed {
	case "esc", "backspace":
		m.state = stateList
		m.after = stateList
		m.selectedID = 0
		return nil
	case "up", "k":
		if m.state == stateList {
			m.cursor = max(0, m.cursor-1)
		}
		return nil
	case "down", "j":
		if m.state == stateList {
			m.cursor = max(0, min(len(m.products)-1, m.cursor+1))
		}
		return nil
	case "r":
		return m.reload()
	case "n":
		if m.state == stateList {
			return m.open(createProductDialog(m.server))
		}
		return nil
	}

	if len(m.products) == 0 {
		return nil
	}
	p := m.products[m.cursor]

	switch pressed {
	case "enter":
		if m.state == stateList {
			m.state = stateDetail
			m.after = stateDetail
			m.selectedID = p.ID
		}
	case "e":
		return m.open(editProductDialog(m.server, p))
	case "x":
		return m.open(deleteProductDialog(m.server, p))
	}

	return nil
}

func (m *productsScreen) open(dialog *ui.Dialog) tea.Cmd {
	m.dialog = dialog
	return dialog.Init()
}

func (m *productsScreen) View() string {
	var page string

	switch {
	case m.state == stateLoading:
		page = m.spinner.View() + ui.MutedStyle.Render(" Chargement des produits...")
	case m.err != nil:
		page = ui.ErrorStyle.Render("✘ "+m.err.Error()) + "\n\n" + ui.MutedStyle.Render("r pour réessayer")
	case len(m.products) == 0:
		page = lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center,
			ui.MutedStyle.Render("Aucun produit pour le moment.\nn pour en créer un."))
	case m.state == stateDetail:
		page = m.productDetail(m.products[m.cursor])
	default:
		page = m.productsTable()
	}

	if m.dialog != nil {
		return ui.Overlay(page, m.dialog.View(), m.width, m.height)
	}

	return page
}

// productsTable dessine le tableau des produits (mêmes couleurs que Commandes et Utilisateurs).
func (m *productsScreen) productsTable() string {
	visible := max(1, m.height-4)
	first := max(0, m.cursor-visible+1)
	last := min(len(m.products), first+visible)

	rows := make([][]string, 0, last-first)
	for i := first; i < last; i++ {
		p := m.products[i]
		cursor := " "
		if i == m.cursor {
			cursor = "▸"
		}
		rows = append(rows, []string{
			cursor,
			p.Reference,
			truncate(p.Title, 32),
			p.Category,
			p.Condition,
			formatPrice(p.Price),
		})
	}

	cell := lipgloss.NewStyle().Padding(0, 1)

	return table.New().
		Border(lipgloss.RoundedBorder()).
		BorderStyle(ui.MutedStyle).
		Headers("", "Référence", "Titre", "Catégorie", "État", "Prix HT").
		Rows(rows...).
		StyleFunc(func(row, col int) lipgloss.Style {
			if row == table.HeaderRow {
				return cell.Foreground(ui.Orange).Bold(true)
			}

			style := cell
			if col == 5 {
				style = style.Foreground(ui.Green)
			}
			if first+row == m.cursor {
				style = style.Bold(true)
				if col != 5 {
					style = style.Foreground(ui.Orange)
				}
			}

			return style
		}).
		String()
}

// productDetail affiche la fiche complète d'un produit.
func (m *productsScreen) productDetail(p api.Product) string {
	header := fmt.Sprintf("%s  %s\n%s",
		ui.LogoStyle.Render(p.Title),
		ui.BadgeStyle.Render(p.Reference),
		ui.PriceStyle.Render(formatPrice(p.Price)),
	)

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
		Width(min(72, max(36, m.width-4))).
		Render(p.Description)

	meta := ui.MutedStyle.Render(fmt.Sprintf(
		"Vendeur : %s · Publié le %s",
		p.SellerEmail,
		p.CreatedAt.Local().Format("02/01/2006 à 15:04"),
	))

	return lipgloss.JoinVertical(lipgloss.Left, header, "", tags, "", descriptionBox, "", meta)
}

func (m *productsScreen) Help() []key.Binding {
	switch {
	case m.dialog != nil:
		return m.dialog.Help()
	case m.state == stateDetail:
		return []key.Binding{editKey, deleteKey, backKey}
	case m.state == stateList:
		return []key.Binding{moveKey, detailKey, createKey, editKey, deleteKey, refreshKey}
	}

	return nil
}

func (m *productsScreen) KeepsTab() bool {
	return m.dialog != nil
}

// createProductDialog crée un nouveau produit.
func createProductDialog(server *client.Client) *ui.Dialog {
	var title, priceInput, location, description string
	category := product.Categories[0]
	condition := product.Conditions[0]

	form := productForm(&title, &priceInput, &location, &category, &condition, &description)

	return ui.NewDialog("Créer un produit", form, func() tea.Msg {
		price, err := parsePrice(priceInput)
		if err != nil {
			return ui.Notice("", err)
		}

		created, err := server.CreateAdminProduct(api.CreateProductRequest{
			Title:       title,
			Description: description,
			Price:       price,
			Category:    category,
			Condition:   condition,
			Location:    location,
		})
		if err != nil {
			return ui.Notice("", err)
		}

		return ui.Notice(fmt.Sprintf("Produit %s créé (%s)", created.Reference, created.Title), nil)
	})
}

// editProductDialog modifie un produit existant.
func editProductDialog(server *client.Client, p api.Product) *ui.Dialog {
	// Les champs sont pré-remplis avec les valeurs actuelles
	title := p.Title
	priceInput := fmt.Sprintf("%.2f", p.Price)
	location := p.Location
	category := p.Category
	condition := p.Condition
	description := p.Description

	form := productForm(&title, &priceInput, &location, &category, &condition, &description)

	return ui.NewDialog("Modifier "+p.Reference, form, func() tea.Msg {
		price, err := parsePrice(priceInput)
		if err != nil {
			return ui.Notice("", err)
		}

		updated, err := server.UpdateAdminProduct(p.ID, api.UpdateProductRequest{
			Title:       title,
			Description: description,
			Price:       price,
			Category:    category,
			Condition:   condition,
			Location:    location,
		})
		if err != nil {
			return ui.Notice("", err)
		}

		return ui.Notice(fmt.Sprintf("Produit %s modifié (%s)", updated.Reference, updated.Title), nil)
	})
}

// deleteProductDialog supprime un produit après confirmation.
func deleteProductDialog(server *client.Client, p api.Product) *ui.Dialog {
	var confirmed bool

	form := huh.NewForm(huh.NewGroup(
		huh.NewConfirm().Title("Supprimer " + p.Reference + " (" + truncate(p.Title, 24) + ") ?").
			Description("Cette action est définitive").
			Affirmative("Supprimer").Negative("Annuler").Value(&confirmed),
	))

	return ui.NewDialog("Supprimer un produit", form, func() tea.Msg {
		if !confirmed {
			return nil
		}

		message, err := server.DeleteAdminProduct(p.ID)
		return ui.Notice(message+" : "+p.Reference, err)
	})
}

// productForm construit le formulaire en 4 pages commun à la création et à la modification d'un produit.
func productForm(title, priceInput, location, category, condition, description *string) *huh.Form {
	categoryOptions := optionsWithCurrent(product.Categories, *category)
	conditionOptions := optionsWithCurrent(product.Conditions, *condition)

	return huh.NewForm(
		huh.NewGroup(
			huh.NewInput().Title("Titre").Placeholder("Ex : Vélo de ville").
				Value(title).Validate(validProductTitle),
			huh.NewInput().Title("Prix HT (€)").Placeholder("Ex : 120 ou 0 pour gratuit").
				Value(priceInput).Validate(validPrice),
			huh.NewInput().Title("Localisation").Placeholder("Ex : Lyon 69003").
				Value(location).Validate(required("La localisation")),
		),
		huh.NewGroup(
			huh.NewSelect[string]().Title("Catégorie").
				Options(categoryOptions...).
				Height(min(8, len(categoryOptions)+1)).
				Value(category),
		),
		huh.NewGroup(
			huh.NewSelect[string]().Title("État").
				Options(conditionOptions...).
				Height(min(6, len(conditionOptions)+1)).
				Value(condition),
		),
		huh.NewGroup(
			huh.NewText().Title("Description").
				Description("alt+entrée pour aller à la ligne").
				Placeholder("Décrivez le produit...").
				Lines(4).
				Value(description).
				Validate(required("La description")),
		),
	)
}

// optionsWithCurrent transforme une liste de libellés en options huh.
// Si current ne fait pas partie de values, il est ajouté en tête pour ne pas perdre la valeur existante.
func optionsWithCurrent(values []string, current string) []huh.Option[string] {
	options := make([]huh.Option[string], 0, len(values)+1)
	if current != "" && !slices.Contains(values, current) {
		options = append(options, huh.NewOption(current, current))
	}
	for _, value := range values {
		options = append(options, huh.NewOption(value, value))
	}

	return options
}

func validProductTitle(input string) error {
	cleaned := strings.TrimSpace(input)
	if cleaned == "" {
		return errors.New("Le titre est obligatoire")
	}
	// Compte les caractères (pas les octets), comme le serveur
	if utf8.RuneCountInString(cleaned) > product.MaxTitleLength {
		return fmt.Errorf("Le titre ne doit pas dépasser %d caractères", product.MaxTitleLength)
	}

	return nil
}

func validPrice(input string) error {
	_, err := parsePrice(input)
	return err
}

func parsePrice(input string) (float64, error) {
	cleaned := strings.ReplaceAll(strings.TrimSpace(input), ",", ".")
	price, err := strconv.ParseFloat(cleaned, 64)
	if err != nil || math.IsNaN(price) || math.IsInf(price, 0) || price < 0 {
		return 0, errors.New("Prix invalide (entrez un nombre positif, ex : 49.90)")
	}
	// Même limite que le serveur, avec le même arrondi au centime
	if math.Round(price*100)/100 > product.MaxPrice {
		return 0, errors.New("Prix trop élevé (99 999 999,99 € maximum)")
	}

	return price, nil
}

func formatPrice(price float64) string {
	if price == 0 {
		return "Gratuit"
	}

	return ui.Euros(price)
}

// truncate raccourcit un texte trop long pour garder le tableau lisible.
func truncate(text string, maxRunes int) string {
	runes := []rune(text)
	if len(runes) <= maxRunes {
		return text
	}

	return string(runes[:maxRunes-1]) + "…"
}
