package api

import "time"

// Statuts possibles d'une commande (mêmes valeurs que la contrainte CHECK de la table orders).
const (
	StatusPending   = "en_attente"
	StatusPaid      = "paye"
	StatusShipping  = "en_livraison"
	StatusDelivered = "livre"
	StatusCancelled = "annule"
)

// OrderStatuses liste les statuts dans l'ordre de la vie d'une commande.
var OrderStatuses = []string{StatusPending, StatusPaid, StatusShipping, StatusDelivered, StatusCancelled}

// StatusLabel retourne le nom d'un statut à afficher, par exemple "En cours de livraison" pour "en_livraison".
func StatusLabel(status string) string {
	switch status {
	case StatusPending:
		return "En attente"
	case StatusPaid:
		return "Payée"
	case StatusShipping:
		return "En cours de livraison"
	case StatusDelivered:
		return "Livrée"
	case StatusCancelled:
		return "Annulée"
	default:
		return status
	}
}

// OrderItem est un produit d'une commande, avec le prix payé au moment de la commande.
type OrderItem struct {
	ProductReference string  `json:"product_reference"`
	Title            string  `json:"title"`
	UnitPrice        float64 `json:"unit_price"` // prix TTC d'un exemplaire
	Quantity         int     `json:"quantity"`
}

// Order est une commande telle qu'elle est affichée au client ou à l'administrateur.
type Order struct {
	Reference    string      `json:"reference"`
	UserEmail    string      `json:"user_email"`
	Status       string      `json:"status"`
	CancelReason string      `json:"cancel_reason,omitempty"`
	CreatedAt    time.Time   `json:"created_at"`
	Items        []OrderItem `json:"items"`
	Total        float64     `json:"total"` // total TTC
}

// OrderLine est un produit demandé lors de la création d'une commande.
type OrderLine struct {
	ProductReference string `json:"product_reference"`
	Quantity         int    `json:"quantity"`
}

// CreateOrderRequest est envoyé par un administrateur pour créer une commande au nom d'un client.
type CreateOrderRequest struct {
	UserID int         `json:"user_id"`
	Lines  []OrderLine `json:"lines"`
}

// UpdateOrderStatusRequest est envoyé par un administrateur pour changer le statut d'une commande.
type UpdateOrderStatusRequest struct {
	Status string `json:"status"`
	Reason string `json:"reason"` // obligatoire pour annuler, ignorée sinon
}
