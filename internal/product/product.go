// Package product gère les annonces (produits) de la plateforme.
package product

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"time"
	"unicode/utf8"

	"leboncoin/internal/api"
	"leboncoin/internal/reference"
)

// MaxTitleLength est le nombre maximum de caractères du titre.
const MaxTitleLength = 120

// MaxPrice est le prix maximum accepté : la colonne price est NUMERIC(10, 2) dans init.sql,
// soit 8 chiffres avant la virgule. Au-delà, la base refuserait le produit.
const MaxPrice = 99_999_999.99

// Catégories et états disponibles pour une annonce.
var (
	Categories = []string{
		"Multimédia",
		"Maison",
		"Véhicules",
		"Mode",
		"Loisirs",
		"Immobilier",
		"Autre",
	}

	Conditions = []string{
		"Neuf",
		"Très bon état",
		"Bon état",
		"État satisfaisant",
	}
)

// Product représente un produit (une annonce) mis en vente sur leboncoin.
type Product struct {
	ID          int
	Reference   string
	Title       string
	Description string
	Price       float64 // prix hors taxes
	PriceTTC    float64 // prix toutes taxes comprises, calculé par la base (voir PriceTTCSQL dans search.go)
	Category    string
	Condition   string
	Location    string
	SellerID    int
	SellerEmail string
	CreatedAt   time.Time
}

// GenerateReference génère un identifiant métier aléatoire au format "PDT-XXXXXX".
func GenerateReference() string {
	return reference.New(reference.Product)
}

// New crée un Product nettoyé avec un identifiant métier généré automatiquement.
func New(title, description string, price float64, category, condition, location string, sellerID int) Product {
	return Product{
		Reference:   GenerateReference(),
		Title:       strings.TrimSpace(title),
		Description: strings.TrimSpace(description),
		Price:       math.Round(price*100) / 100,
		Category:    strings.TrimSpace(category),
		Condition:   strings.TrimSpace(condition),
		Location:    strings.TrimSpace(location),
		SellerID:    sellerID,
	}
}

// Validate vérifie que les champs obligatoires du produit sont valides.
func (p Product) Validate() error {
	if p.Title == "" {
		return errors.New("le titre est obligatoire")
	}
	// utf8.RuneCountInString compte les caractères : len compterait les octets, et un « é » en prend 2
	if utf8.RuneCountInString(p.Title) > MaxTitleLength {
		return fmt.Errorf("le titre ne doit pas dépasser %d caractères", MaxTitleLength)
	}
	if p.Description == "" {
		return errors.New("la description est obligatoire")
	}
	if math.IsNaN(p.Price) || math.IsInf(p.Price, 0) || p.Price < 0 {
		return errors.New("le prix doit être un nombre positif ou nul")
	}
	if p.Price > MaxPrice {
		return errors.New("le prix ne doit pas dépasser 99 999 999,99 €")
	}
	if p.Category == "" {
		return errors.New("la catégorie est obligatoire")
	}
	if p.Condition == "" {
		return errors.New("l'état du produit est obligatoire")
	}
	if p.Location == "" {
		return errors.New("la localisation est obligatoire")
	}

	return nil
}

// FormattedPrice retourne le prix formaté pour l'affichage (ex: "45.00 €" ou "Gratuit").
func (p Product) FormattedPrice() string {
	if p.Price == 0 {
		return "Gratuit"
	}

	return fmt.Sprintf("%.2f €", p.Price)
}

// ToAPI convertit le Product en structure JSON pour les réponses HTTP.
func (p Product) ToAPI() api.Product {
	return api.Product{
		ID:          p.ID,
		Reference:   p.Reference,
		Title:       p.Title,
		Description: p.Description,
		Price:       p.Price,
		PriceTTC:    p.PriceTTC,
		Category:    p.Category,
		Condition:   p.Condition,
		Location:    p.Location,
		SellerEmail: p.SellerEmail,
		CreatedAt:   p.CreatedAt,
	}
}
