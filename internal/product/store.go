package product

import (
	"database/sql"
	"errors"
	"fmt"
)

var ErrNotFound = errors.New("produit introuvable")

// Store regroupe les requêtes SQL liées aux produits.
type Store struct {
	db *sql.DB
}

// NewStore crée un Store à partir d'une connexion à la base.
func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

// Create enregistre un nouveau produit en base et retourne la fiche complète.
func (store *Store) Create(p Product) (Product, error) {
	if p.Reference == "" {
		p.Reference = GenerateReference()
	}

	var id int
	err := store.db.QueryRow(
		`INSERT INTO products (reference, title, description, price, category, condition, location, seller_id)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id`,
		p.Reference, p.Title, p.Description, p.Price, p.Category, p.Condition, p.Location, p.SellerID,
	).Scan(&id)
	if err != nil {
		return Product{}, fmt.Errorf("création du produit : %w", err)
	}

	return store.FindByID(id)
}

// List retourne tous les produits, du plus récent au plus ancien.
func (store *Store) List() ([]Product, error) {
	rows, err := store.db.Query(
		`SELECT p.id, p.reference, p.title, p.description, p.price, p.category, p.condition, p.location, p.seller_id, u.email, p.created_at
		FROM products p
		JOIN users u ON u.id = p.seller_id
		ORDER BY p.created_at DESC, p.id DESC`,
	)
	if err != nil {
		return nil, fmt.Errorf("liste des produits : %w", err)
	}
	defer rows.Close()

	products := []Product{}
	for rows.Next() {
		var p Product
		if err := rows.Scan(
			&p.ID, &p.Reference, &p.Title, &p.Description, &p.Price,
			&p.Category, &p.Condition, &p.Location,
			&p.SellerID, &p.SellerEmail, &p.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("lecture d'un produit : %w", err)
		}
		products = append(products, p)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("parcours des produits : %w", err)
	}

	return products, nil
}

// FindByID retourne le produit correspondant à cet identifiant.
func (store *Store) FindByID(id int) (Product, error) {
	var p Product
	err := store.db.QueryRow(
		`SELECT p.id, p.reference, p.title, p.description, p.price, p.category, p.condition, p.location, p.seller_id, u.email, p.created_at
		FROM products p
		JOIN users u ON u.id = p.seller_id
		WHERE p.id = $1`,
		id,
	).Scan(
		&p.ID, &p.Reference, &p.Title, &p.Description, &p.Price,
		&p.Category, &p.Condition, &p.Location,
		&p.SellerID, &p.SellerEmail, &p.CreatedAt,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return Product{}, ErrNotFound
	}
	if err != nil {
		return Product{}, fmt.Errorf("recherche du produit : %w", err)
	}

	return p, nil
}

// Delete supprime un produit appartenant au vendeur sellerID.
func (store *Store) Delete(id, sellerID int) error {
	result, err := store.db.Exec(
		`DELETE FROM products WHERE id = $1 AND seller_id = $2`,
		id, sellerID,
	)
	if err != nil {
		return fmt.Errorf("suppression du produit : %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("lecture du résultat : %w", err)
	}
	if rows == 0 {
		return ErrNotFound
	}

	return nil
}
