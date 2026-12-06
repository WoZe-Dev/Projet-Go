package api

// BasketItem est un produit du panier avec sa quantité.
type BasketItem struct {
	ProductID        int     `json:"product_id"`
	ProductReference string  `json:"product_reference"`
	Title            string  `json:"title"`
	UnitPrice        float64 `json:"unit_price"`     // prix HT d'un exemplaire
	UnitPriceTTC     float64 `json:"unit_price_ttc"` // prix TTC d'un exemplaire
	Quantity         int     `json:"quantity"`
	TotalTTC         float64 `json:"total_ttc"` // prix TTC × quantité
}

// Basket est le panier de l'utilisateur connecté. La livraison est toujours gratuite :
// le total TTC est donc le montant à payer.
type Basket struct {
	Reference string       `json:"reference"` // identifiant métier, par exemple "BSK-1KH8E7"
	Items     []BasketItem `json:"items"`
	TotalTTC  float64      `json:"total_ttc"`
}

// AddToBasketRequest est envoyé pour ajouter un produit au panier.
// Si le produit est déjà dans le panier, la quantité s'ajoute.
type AddToBasketRequest struct {
	ProductID int `json:"product_id"`
	Quantity  int `json:"quantity"`
}

// UpdateBasketItemRequest est envoyé pour changer la quantité d'un produit du panier.
// Une quantité de 0 retire le produit du panier.
type UpdateBasketItemRequest struct {
	Quantity int `json:"quantity"`
}
