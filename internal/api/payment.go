package api

// Card contient les informations de carte bancaire saisies au paiement.
// Elles servent uniquement à vérifier la carte : le serveur ne les enregistre jamais.
type Card struct {
	Number string `json:"number"`
	Expiry string `json:"expiry"` // MM/AA, par exemple "08/27"
	CVC    string `json:"cvc"`
}

// PayBasketRequest est envoyé pour payer le panier enregistré de l'utilisateur.
// Le serveur crée alors une commande au statut "payé" et vide le panier.
type PayBasketRequest struct {
	Card Card `json:"card"`
	// Total TTC affiché au client : le paiement est refusé si le total du panier a changé depuis
	Total float64 `json:"total"`
}

// PayOrderRequest est envoyé pour payer une commande "en attente" (créée par un administrateur).
type PayOrderRequest struct {
	Card Card `json:"card"`
}
