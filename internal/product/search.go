package product

import (
	"errors"
	"fmt"
	"strings"

	"leboncoin/internal/api"
)

// PriceTTCSQL calcule le prix TTC en SQL : prix HT + TVA de 20 %, arrondi au centime.
// Il s'utilise dans une requête où la table products s'appelle p (FROM products p), par exemple pour le panier.
// Le calcul est fait par PostgreSQL : la colonne price est un nombre décimal exact (NUMERIC),
// il n'y a donc pas d'erreur d'arrondi comme avec un float64.
const PriceTTCSQL = "ROUND(p.price * 1.20, 2)"

// MaxSearchPrice est le plus grand prix qu'on peut chercher (la colonne price va jusqu'à 99 999 999,99).
const MaxSearchPrice = 99999999.99

// ValidateSearch vérifie les critères d'une recherche : prix positifs, minimum inférieur au maximum
// et catégorie connue. Elle sert au serveur et à l'application client.
func ValidateSearch(search api.ProductSearch) error {
	prices := []*float64{search.MinPrice, search.MaxPrice, search.MinPriceTTC, search.MaxPriceTTC}
	for _, price := range prices {
		// La condition est écrite « prix valide » : une valeur qui n'est pas un nombre est donc refusée aussi
		if price != nil && !(*price >= 0 && *price <= MaxSearchPrice) {
			return errors.New("Les prix doivent être des nombres positifs")
		}
	}

	if search.MinPrice != nil && search.MaxPrice != nil && *search.MinPrice > *search.MaxPrice {
		return errors.New("Le prix HT minimum doit être inférieur au prix HT maximum")
	}
	if search.MinPriceTTC != nil && search.MaxPriceTTC != nil && *search.MinPriceTTC > *search.MaxPriceTTC {
		return errors.New("Le prix TTC minimum doit être inférieur au prix TTC maximum")
	}

	if search.Category != "" && !knownCategory(search.Category) {
		return errors.New("Catégorie inconnue")
	}

	return nil
}

// searchConditions transforme les critères de recherche en conditions SQL, reliées ensuite par AND,
// et retourne les valeurs à donner pour $1, $2... Les valeurs ne sont jamais écrites dans le texte SQL :
// la base les reçoit à part, ce qui protège des injections SQL.
func searchConditions(search api.ProductSearch) ([]string, []any) {
	var conditions []string
	var args []any

	// add ajoute une condition : %d est remplacé par le numéro du paramètre ($1, $2...)
	add := func(condition string, value any) {
		args = append(args, value)
		conditions = append(conditions, fmt.Sprintf(condition, len(args)))
	}

	// ILIKE compare sans tenir compte des majuscules ; '%' remplace n'importe quel texte avant et après.
	// Dans le format de fmt.Sprintf, %% s'écrit pour obtenir un vrai caractère %.
	if name := strings.TrimSpace(search.Name); name != "" {
		add("p.title ILIKE '%%' || $%d || '%%'", name)
	}
	if description := strings.TrimSpace(search.Description); description != "" {
		add("p.description ILIKE '%%' || $%d || '%%'", description)
	}
	if search.Category != "" {
		add("p.category = $%d", search.Category)
	}
	if search.MinPrice != nil {
		add("p.price >= $%d", *search.MinPrice)
	}
	if search.MaxPrice != nil {
		add("p.price <= $%d", *search.MaxPrice)
	}
	if search.MinPriceTTC != nil {
		add(PriceTTCSQL+" >= $%d", *search.MinPriceTTC)
	}
	if search.MaxPriceTTC != nil {
		add(PriceTTCSQL+" <= $%d", *search.MaxPriceTTC)
	}

	return conditions, args
}

// knownCategory indique si la catégorie fait partie de la liste Categories.
func knownCategory(category string) bool {
	for _, known := range Categories {
		if category == known {
			return true
		}
	}

	return false
}
