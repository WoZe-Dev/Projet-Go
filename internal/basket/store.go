// Package basket gère le panier de l'utilisateur connecté : ajout de produits, changement de quantité,
// retrait d'un produit et total TTC. Le panier est enregistré en base, lié au compte de l'utilisateur.
package basket

import (
	"database/sql"
	"errors"
	"fmt"

	"leboncoin/internal/api"
	"leboncoin/internal/product"
	"leboncoin/internal/reference"
)

// maxReferenceAttempts : nombre d'essais pour créer le panier si la référence tirée au hasard existe déjà.
const maxReferenceAttempts = 5

var (
	ErrProductNotFound = errors.New("Produit introuvable")
	ErrItemNotFound    = errors.New("Ce produit n'est pas dans le panier")
)

// Store regroupe les requêtes SQL du panier.
type Store struct {
	db *sql.DB
}

// NewStore crée un Store à partir d'une connexion à la base.
func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

// basketID retourne l'identifiant et la référence du panier de l'utilisateur.
// S'il n'a pas encore de panier, il est créé avec une nouvelle référence BSK-XXXXXX.
func (store *Store) basketID(userID int) (int, string, error) {
	for attempt := 0; attempt < maxReferenceAttempts; attempt++ {
		var id int
		var basketReference string

		err := store.db.QueryRow(
			`SELECT id, reference FROM baskets WHERE user_id = $1`,
			userID,
		).Scan(&id, &basketReference)

		if err == nil {
			return id, basketReference, nil
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return 0, "", fmt.Errorf("recherche du panier : %w", err)
		}

		// Pas encore de panier : on le crée, puis la boucle le relit.
		// ON CONFLICT DO NOTHING : si la référence est déjà prise, ou si une autre requête vient de créer
		// le panier de cet utilisateur, rien n'est inséré et on recommence.
		_, err = store.db.Exec(
			`INSERT INTO baskets (reference, user_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`,
			reference.New(reference.Basket), userID,
		)
		if err != nil {
			return 0, "", fmt.Errorf("création du panier : %w", err)
		}
	}

	return 0, "", errors.New("création du panier : aucune référence libre trouvée")
}

// Get retourne le panier de l'utilisateur avec ses produits et son total TTC.
// Les prix TTC et les totaux sont calculés par PostgreSQL (nombres décimaux exacts, sans erreur d'arrondi).
func (store *Store) Get(userID int) (api.Basket, error) {
	id, basketReference, err := store.basketID(userID)
	if err != nil {
		return api.Basket{}, err
	}

	rows, err := store.db.Query(
		`SELECT p.id, p.reference, p.title, p.price, `+product.PriceTTCSQL+`, bi.quantity,
			`+product.PriceTTCSQL+` * bi.quantity
		FROM basket_items bi
		JOIN products p ON p.id = bi.product_id
		WHERE bi.basket_id = $1
		ORDER BY p.title`,
		id,
	)
	if err != nil {
		return api.Basket{}, fmt.Errorf("lecture du panier : %w", err)
	}
	defer rows.Close()

	// make avec une longueur 0 : un panier vide est envoyé en JSON avec "items": [] et non null
	basket := api.Basket{Reference: basketReference, Items: make([]api.BasketItem, 0)}

	for rows.Next() {
		var item api.BasketItem
		err := rows.Scan(
			&item.ProductID, &item.ProductReference, &item.Title,
			&item.UnitPrice, &item.UnitPriceTTC, &item.Quantity, &item.TotalTTC,
		)
		if err != nil {
			return api.Basket{}, fmt.Errorf("lecture d'un produit du panier : %w", err)
		}
		basket.Items = append(basket.Items, item)
	}

	if err := rows.Err(); err != nil {
		return api.Basket{}, fmt.Errorf("lecture du panier : %w", err)
	}

	// COALESCE donne 0 quand le panier est vide (SUM d'aucune ligne vaut NULL)
	err = store.db.QueryRow(
		`SELECT COALESCE(SUM(`+product.PriceTTCSQL+` * bi.quantity), 0)
		FROM basket_items bi
		JOIN products p ON p.id = bi.product_id
		WHERE bi.basket_id = $1`,
		id,
	).Scan(&basket.TotalTTC)
	if err != nil {
		return api.Basket{}, fmt.Errorf("calcul du total du panier : %w", err)
	}

	return basket, nil
}

// Add ajoute quantity exemplaires d'un produit au panier. Si le produit y est déjà, la quantité s'ajoute,
// sans dépasser MaxQuantity (LEAST garde la plus petite des deux valeurs).
func (store *Store) Add(userID, productID, quantity int) error {
	id, _, err := store.basketID(userID)
	if err != nil {
		return err
	}

	// INSERT ... SELECT ... FROM products : la ligne n'est insérée que si le produit existe.
	// S'il n'existe pas, aucune ligne n'est touchée et on renvoie ErrProductNotFound.
	result, err := store.db.Exec(
		`INSERT INTO basket_items (basket_id, product_id, quantity)
		SELECT $1, id, $3 FROM products WHERE id = $2
		ON CONFLICT (basket_id, product_id) DO UPDATE
		SET quantity = LEAST(basket_items.quantity + EXCLUDED.quantity, $4)`,
		id, productID, quantity, MaxQuantity,
	)
	if err != nil {
		return fmt.Errorf("ajout au panier : %w", err)
	}

	return checkOneRow(result, ErrProductNotFound)
}

// SetQuantity remplace la quantité d'un produit qui est déjà dans le panier. Une quantité de 0 le retire.
func (store *Store) SetQuantity(userID, productID, quantity int) error {
	if quantity == 0 {
		return store.Remove(userID, productID)
	}

	id, _, err := store.basketID(userID)
	if err != nil {
		return err
	}

	result, err := store.db.Exec(
		`UPDATE basket_items SET quantity = $3 WHERE basket_id = $1 AND product_id = $2`,
		id, productID, quantity,
	)
	if err != nil {
		return fmt.Errorf("modification de la quantité : %w", err)
	}

	return checkOneRow(result, ErrItemNotFound)
}

// Remove retire un produit du panier.
func (store *Store) Remove(userID, productID int) error {
	id, _, err := store.basketID(userID)
	if err != nil {
		return err
	}

	result, err := store.db.Exec(
		`DELETE FROM basket_items WHERE basket_id = $1 AND product_id = $2`,
		id, productID,
	)
	if err != nil {
		return fmt.Errorf("retrait du panier : %w", err)
	}

	return checkOneRow(result, ErrItemNotFound)
}

// Clear retire tous les produits du panier. Le panier garde sa référence.
func (store *Store) Clear(userID int) error {
	id, _, err := store.basketID(userID)
	if err != nil {
		return err
	}

	if _, err := store.db.Exec(`DELETE FROM basket_items WHERE basket_id = $1`, id); err != nil {
		return fmt.Errorf("vidage du panier : %w", err)
	}

	return nil
}

// checkOneRow retourne notFound si la requête n'a touché aucune ligne.
func checkOneRow(result sql.Result, notFound error) error {
	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("lecture du résultat : %w", err)
	}
	if rows == 0 {
		return notFound
	}

	return nil
}
