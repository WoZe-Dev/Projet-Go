package api

import "time"

// Product représente une fiche produit échangée entre le serveur et le client.
type Product struct {
	ID          int       `json:"id"`
	Reference   string    `json:"reference"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Price       float64   `json:"price"`     // prix hors taxes
	PriceTTC    float64   `json:"price_ttc"` // prix toutes taxes comprises (TVA 20 %)
	Category    string    `json:"category"`
	Condition   string    `json:"condition"`
	Location    string    `json:"location"`
	SellerEmail string    `json:"seller_email"`
	CreatedAt   time.Time `json:"created_at"`
}

// ProductSearch contient les critères d'une recherche de produits. Un critère vide n'est pas utilisé.
// Les prix sont des pointeurs : nil veut dire « pas de limite », ce qui le distingue d'un prix à 0.
type ProductSearch struct {
	Name        string   `json:"name"`        // le nom contient ce texte
	Description string   `json:"description"` // la description contient ce texte
	Category    string   `json:"category"`    // catégorie exacte
	MinPrice    *float64 `json:"min_price"`   // prix HT minimum
	MaxPrice    *float64 `json:"max_price"`   // prix HT maximum
	MinPriceTTC *float64 `json:"min_price_ttc"`
	MaxPriceTTC *float64 `json:"max_price_ttc"`
}

// CreateProductRequest est envoyé pour déposer une nouvelle annonce.
type CreateProductRequest struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
	Category    string  `json:"category"`
	Condition   string  `json:"condition"`
	Location    string  `json:"location"`
}

// UpdateProductRequest est envoyé par un administrateur pour modifier un produit.
type UpdateProductRequest struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
	Category    string  `json:"category"`
	Condition   string  `json:"condition"`
	Location    string  `json:"location"`
}
