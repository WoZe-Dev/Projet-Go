package ui

import (
	"fmt"
	"strings"

	"leboncoin/internal/api"

	"charm.land/lipgloss/v2"
	// Hors cours : lipgloss/table dessine un tableau, lipgloss/tree une arborescence.
	"charm.land/lipgloss/v2/table"
	"charm.land/lipgloss/v2/tree"
)

// Affichage des commandes, commun au client ("Mes commandes") et à l'administration ("Commandes").

// Euros affiche un montant, par exemple "18.50 €".
func Euros(amount float64) string {
	return fmt.Sprintf("%.2f €", amount)
}

// StatusStyle retourne la couleur d'un statut de commande.
func StatusStyle(status string) lipgloss.Style {
	switch status {
	case api.StatusPending:
		return lipgloss.NewStyle().Foreground(Amber)
	case api.StatusPaid, api.StatusDelivered:
		return lipgloss.NewStyle().Foreground(Green)
	case api.StatusShipping:
		return lipgloss.NewStyle().Foreground(Orange)
	case api.StatusCancelled:
		return lipgloss.NewStyle().Foreground(Red)
	default:
		return MutedStyle
	}
}

// StatusText retourne le statut en couleur, par exemple "● Payée" en vert.
func StatusText(status string) string {
	return StatusStyle(status).Render("● " + api.StatusLabel(status))
}

// OrderProgress montre où en est la commande : les étapes passées en vert, l'étape en cours en orange
// et les étapes à venir en gris. Une commande annulée affiche la raison de l'annulation.
func OrderProgress(order api.Order) string {
	if order.Status == api.StatusCancelled {
		return ErrorStyle.Bold(true).Render("✘ Annulée") + MutedStyle.Render(" : "+order.CancelReason)
	}

	// Les 4 premiers statuts sont les étapes normales (le dernier, "annulé", est à part)
	steps := api.OrderStatuses[:4]

	current := 0
	for i, status := range steps {
		if status == order.Status {
			current = i
		}
	}

	parts := make([]string, 0, len(steps))
	for i, status := range steps {
		label := api.StatusLabel(status)
		switch {
		case i < current || order.Status == api.StatusDelivered:
			parts = append(parts, SuccessStyle.Render("● "+label))
		case i == current:
			parts = append(parts, LogoStyle.Render("◉ "+label))
		default:
			parts = append(parts, MutedStyle.Render("○ "+label))
		}
	}

	return strings.Join(parts, MutedStyle.Render(" ━━ "))
}

// OrderTree affiche le contenu d'une commande : la référence, puis un produit par ligne et le total.
func OrderTree(order api.Order) string {
	t := tree.Root(BadgeStyle.Render(order.Reference)).
		EnumeratorStyle(lipgloss.NewStyle().Foreground(Orange).MarginRight(1))

	for _, item := range order.Items {
		t.Child(fmt.Sprintf("%d × %s %s", item.Quantity, item.Title,
			MutedStyle.Render(fmt.Sprintf("· %s TTC · %s", Euros(item.UnitPrice), item.ProductReference))))
	}
	t.Child(PriceStyle.Render("Total TTC " + Euros(order.Total)))

	return t.String()
}

// OrderDetail regroupe la date, l'avancement et le contenu d'une commande.
func OrderDetail(order api.Order) string {
	date := MutedStyle.Render("Commande du " + order.CreatedAt.Local().Format("02/01/2006 à 15:04"))
	if order.UserEmail != "" {
		date += MutedStyle.Render(" · " + order.UserEmail)
	}

	return lipgloss.JoinVertical(lipgloss.Left, date, "", OrderProgress(order), "", OrderTree(order))
}

// OrderTable est une liste de commandes affichée en tableau, avec une ligne choisie (Cursor)
// que l'on déplace avec les flèches.
type OrderTable struct {
	Orders     []api.Order
	Cursor     int
	ShowClient bool // affiche la colonne "Client" (administration)
}

// Move déplace la ligne choisie de delta lignes (-1 : vers le haut, 1 : vers le bas), sans sortir du tableau.
func (t *OrderTable) Move(delta int) {
	t.Cursor = min(max(0, t.Cursor+delta), len(t.Orders)-1)
	t.Cursor = max(0, t.Cursor)
}

// Selected retourne la commande choisie. ok vaut false si le tableau est vide.
func (t *OrderTable) Selected() (order api.Order, ok bool) {
	if len(t.Orders) == 0 {
		return api.Order{}, false
	}

	return t.Orders[t.Cursor], true
}

// View dessine le tableau sur height lignes au plus. S'il y a trop de commandes,
// seules celles autour de la ligne choisie sont affichées.
func (t *OrderTable) View(height int) string {
	// Le cadre et l'en-tête prennent 4 lignes
	visible := max(1, height-4)
	first := max(0, t.Cursor-visible+1)
	last := min(len(t.Orders), first+visible)

	headers := []string{"", "Référence", "Date", "Statut", "Articles", "Total TTC"}
	if t.ShowClient {
		headers = []string{"", "Référence", "Client", "Date", "Statut", "Total TTC"}
	}
	statusColumn := 3
	if t.ShowClient {
		statusColumn = 4
	}

	rows := make([][]string, 0, last-first)
	statuses := make([]string, 0, last-first)
	for i := first; i < last; i++ {
		order := t.Orders[i]
		cursor := " "
		if i == t.Cursor {
			cursor = "▸"
		}

		date := order.CreatedAt.Local().Format("02/01/2006")
		status := "● " + api.StatusLabel(order.Status)
		if t.ShowClient {
			rows = append(rows, []string{cursor, order.Reference, order.UserEmail, date, status, Euros(order.Total)})
		} else {
			rows = append(rows, []string{cursor, order.Reference, date, status, articles(order), Euros(order.Total)})
		}
		statuses = append(statuses, order.Status)
	}

	cell := lipgloss.NewStyle().Padding(0, 1)

	return table.New().
		Border(lipgloss.RoundedBorder()).
		BorderStyle(MutedStyle).
		Headers(headers...).
		Rows(rows...).
		// StyleFunc choisit le style de chaque case : en-tête orange, ligne choisie en gras,
		// colonne du statut dans la couleur du statut.
		StyleFunc(func(row, col int) lipgloss.Style {
			if row == table.HeaderRow {
				return cell.Foreground(Orange).Bold(true)
			}

			style := cell
			if col == statusColumn {
				style = style.Foreground(StatusStyle(statuses[row]).GetForeground())
			}
			if first+row == t.Cursor {
				style = style.Bold(true)
				if col != statusColumn {
					style = style.Foreground(Orange)
				}
			}

			return style
		}).
		String()
}

// articles compte les produits d'une commande, par exemple "3 articles".
func articles(order api.Order) string {
	count := 0
	for _, item := range order.Items {
		count += item.Quantity
	}
	if count == 1 {
		return "1 article"
	}

	return fmt.Sprintf("%d articles", count)
}
