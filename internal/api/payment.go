package api

// Card contient les informations de carte bancaire saisies au paiement.
// Elles servent uniquement à vérifier la carte : le serveur ne les enregistre jamais.
type Card struct {
	Number string `json:"number"`
	Expiry string `json:"expiry"` // MM/AA, par exemple "08/27"
	CVC    string `json:"cvc"`
}

// PaymentRequest est envoyé pour payer des produits (le contenu du panier).
// Le serveur crée alors une commande au statut "payé".
type PaymentRequest struct {
	Card  Card        `json:"card"`
	Lines []OrderLine `json:"lines"`
}

// PayOrderRequest est envoyé pour payer une commande "en attente" (créée par un administrateur).
type PayOrderRequest struct {
	Card Card `json:"card"`
}
