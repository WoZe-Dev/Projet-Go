// Package order gère les commandes : consultation par le client, gestion par l'administrateur.
package order

import (
	"errors"
	"fmt"
	// Hors cours : math.Round arrondit un nombre à l'entier le plus proche.
	"math"
	// Hors cours : strings contient des fonctions pour manipuler du texte (TrimSpace, ToUpper).
	"strings"
	"time"

	"leboncoin/internal/api"
)

// Quantité maximale d'un même produit dans une commande
const maxQuantity = 99

// Le message de ces erreurs est envoyé tel quel au client.
var (
	ErrOrderNotFound   = errors.New("Commande introuvable")
	ErrUserNotFound    = errors.New("Utilisateur introuvable")
	ErrProductNotFound = errors.New("Produit introuvable")
	ErrNotPending      = errors.New("Cette commande n'est pas en attente de paiement")
	ErrEmptyBasket     = errors.New("Votre panier est vide")
	ErrBasketChanged   = errors.New("Votre panier a changé : vérifiez le nouveau total avant de payer")
)

// Order est une commande enregistrée en base.
type Order struct {
	ID           int
	Reference    string
	UserID       int
	UserEmail    string
	Status       string
	CancelReason string
	CreatedAt    time.Time
	Items        []Item
}

// Item est un produit d'une commande. Le titre et le prix TTC sont copiés depuis le produit
// au moment de la commande : si le produit change de prix plus tard, la commande garde le prix payé.
type Item struct {
	ProductID        int
	ProductReference string
	Title            string
	UnitPrice        float64 // prix TTC d'un exemplaire
	Quantity         int
}

// Total retourne le prix total de la commande, arrondi au centime.
func (order Order) Total() float64 {
	total := 0.0
	for _, item := range order.Items {
		total += item.UnitPrice * float64(item.Quantity)
	}

	// Les float64 font de petites erreurs de calcul (0.1 + 0.2 donne 0.30000000000000004) :
	// on passe en centimes, on arrondit, puis on revient en euros.
	return math.Round(total*100) / 100
}

// SameAmount indique si deux montants en euros sont égaux au centime près.
// Les float64 font de petites erreurs de calcul : on compare donc des centimes arrondis.
func SameAmount(a, b float64) bool {
	return math.Round(a*100) == math.Round(b*100)
}

// ToAPI convertit la commande en commande envoyée en JSON.
func (order Order) ToAPI() api.Order {
	// make avec une longueur 0 : une liste vide est envoyée en JSON comme [] et non comme null
	items := make([]api.OrderItem, 0, len(order.Items))
	for _, item := range order.Items {
		items = append(items, api.OrderItem{
			ProductReference: item.ProductReference,
			Title:            item.Title,
			UnitPrice:        item.UnitPrice,
			Quantity:         item.Quantity,
		})
	}

	return api.Order{
		Reference:    order.Reference,
		UserEmail:    order.UserEmail,
		Status:       order.Status,
		CancelReason: order.CancelReason,
		CreatedAt:    order.CreatedAt,
		Items:        items,
		Total:        order.Total(),
	}
}

// validStatus vérifie que status fait partie des statuts connus.
func validStatus(status string) bool {
	for _, known := range api.OrderStatuses {
		if status == known {
			return true
		}
	}

	return false
}

// checkStatusChange vérifie qu'un administrateur peut passer une commande du statut current au statut next.
// Une commande livrée ou annulée est terminée : son statut ne change plus.
func checkStatusChange(current, next, reason string) error {
	if !validStatus(next) {
		return errors.New("Statut inconnu")
	}

	if current == api.StatusDelivered || current == api.StatusCancelled {
		return errors.New("Une commande livrée ou annulée ne peut plus changer de statut")
	}

	if next == current {
		return errors.New("La commande a déjà ce statut")
	}

	if next == api.StatusCancelled && strings.TrimSpace(reason) == "" {
		return errors.New("La raison de l'annulation est obligatoire")
	}

	return nil
}

// NormalizeLines vérifie les produits demandés pour une nouvelle commande.
// Les références sont mises en majuscules et un même produit demandé deux fois est regroupé sur une seule ligne.
func NormalizeLines(lines []api.OrderLine) ([]api.OrderLine, error) {
	if len(lines) == 0 {
		return nil, errors.New("Une commande doit contenir au moins un produit")
	}

	var result []api.OrderLine
	// Position de chaque référence dans result, pour retrouver une ligne déjà ajoutée
	positions := make(map[string]int)

	for _, line := range lines {
		productReference := strings.ToUpper(strings.TrimSpace(line.ProductReference))
		if productReference == "" {
			return nil, errors.New("Référence produit manquante")
		}

		if line.Quantity < 1 {
			return nil, errors.New("La quantité doit être d'au moins 1")
		}

		position, found := positions[productReference]
		if found {
			result[position].Quantity += line.Quantity
		} else {
			positions[productReference] = len(result)
			result = append(result, api.OrderLine{ProductReference: productReference, Quantity: line.Quantity})
		}
	}

	for _, line := range result {
		if line.Quantity > maxQuantity {
			return nil, fmt.Errorf("%s : %d au maximum par produit", line.ProductReference, maxQuantity)
		}
	}

	return result, nil
}
