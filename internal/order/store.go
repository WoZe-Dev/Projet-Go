package order

import (
	// Hors cours : database/sql (imposé par le sujet) exécute des requêtes SQL.
	// $1, $2... sont remplacés par les valeurs passées en paramètre, ce qui protège des injections SQL.
	"database/sql"
	"errors"
	"fmt"

	"leboncoin/internal/api"
	"leboncoin/internal/product"
	"leboncoin/internal/reference"
)

// Nombre d'essais pour trouver une référence de commande libre.
// Avec 36^6 (plus de 2 milliards) références possibles, un deuxième essai est déjà très rare.
const maxReferenceAttempts = 5

// Début des requêtes de lecture. La fin (WHERE ...) est ajoutée par list.
const (
	selectOrders = `SELECT orders.id, orders.reference, orders.user_id, users.email, orders.status,
		COALESCE(orders.cancel_reason, ''), orders.created_at
		FROM orders JOIN users ON users.id = orders.user_id `

	selectItems = `SELECT order_items.order_id, COALESCE(order_items.product_id, 0), order_items.product_reference,
		order_items.title, order_items.unit_price, order_items.quantity
		FROM order_items JOIN orders ON orders.id = order_items.order_id `
)

// Store regroupe les requêtes SQL des commandes.
type Store struct {
	db *sql.DB
}

// NewStore crée un Store à partir d'une connexion à la base.
func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

// ListByUser retourne les commandes d'un utilisateur, de la plus récente à la plus ancienne.
func (store *Store) ListByUser(userID int) ([]Order, error) {
	return store.list("WHERE orders.user_id = $1", userID)
}

// ListAll retourne toutes les commandes, de la plus récente à la plus ancienne.
func (store *Store) ListAll() ([]Order, error) {
	return store.list("")
}

// FindByReference retourne la commande qui a cet identifiant métier (ex : CMD-1F2S8B).
func (store *Store) FindByReference(orderReference string) (Order, error) {
	orders, err := store.list("WHERE orders.reference = $1", orderReference)
	if err != nil {
		return Order{}, err
	}

	if len(orders) == 0 {
		return Order{}, ErrOrderNotFound
	}

	return orders[0], nil
}

// list lit les commandes qui correspondent à where, avec leurs produits.
// Deux requêtes seulement, quel que soit le nombre de commandes : une pour les commandes, une pour leurs produits.
// where est toujours écrit dans le code, jamais saisi par l'utilisateur : les valeurs passent par args ($1).
// Hors cours : "args ...any" est un paramètre variadique : la fonction accepte zéro, une ou plusieurs valeurs.
func (store *Store) list(where string, args ...any) ([]Order, error) {
	orders, err := store.queryOrders(where, args...)
	if err != nil {
		return nil, err
	}

	items, err := store.queryItems(where, args...)
	if err != nil {
		return nil, err
	}

	// On range chaque produit dans sa commande
	for i := range orders {
		orders[i].Items = items[orders[i].ID]
	}

	return orders, nil
}

// queryOrders lit les commandes (sans leurs produits).
func (store *Store) queryOrders(where string, args ...any) ([]Order, error) {
	rows, err := store.db.Query(selectOrders+where+" ORDER BY orders.created_at DESC, orders.id DESC", args...)
	if err != nil {
		return nil, fmt.Errorf("liste des commandes : %w", err)
	}
	defer rows.Close()

	var orders []Order

	// Hors cours : rows.Next passe à la ligne suivante du résultat (false quand il n'y en a plus),
	// rows.Scan lit les colonnes de la ligne courante.
	for rows.Next() {
		var order Order
		err := rows.Scan(&order.ID, &order.Reference, &order.UserID, &order.UserEmail,
			&order.Status, &order.CancelReason, &order.CreatedAt)
		if err != nil {
			return nil, fmt.Errorf("lecture d'une commande : %w", err)
		}
		orders = append(orders, order)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("liste des commandes : %w", err)
	}

	return orders, nil
}

// queryItems lit les produits des commandes, rangés par identifiant de commande.
func (store *Store) queryItems(where string, args ...any) (map[int][]Item, error) {
	rows, err := store.db.Query(selectItems+where+" ORDER BY order_items.id", args...)
	if err != nil {
		return nil, fmt.Errorf("produits des commandes : %w", err)
	}
	defer rows.Close()

	items := make(map[int][]Item)

	for rows.Next() {
		var orderID int
		var item Item
		err := rows.Scan(&orderID, &item.ProductID, &item.ProductReference,
			&item.Title, &item.UnitPrice, &item.Quantity)
		if err != nil {
			return nil, fmt.Errorf("lecture d'un produit de commande : %w", err)
		}
		items[orderID] = append(items[orderID], item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("produits des commandes : %w", err)
	}

	return items, nil
}

// Create enregistre une commande pour l'utilisateur userID avec les produits demandés, au statut status.
// Les lignes doivent déjà être vérifiées par NormalizeLines.
func (store *Store) Create(userID int, lines []api.OrderLine, status string) (Order, error) {
	// Hors cours : une transaction regroupe plusieurs requêtes : soit toutes sont enregistrées (Commit),
	// soit aucune (Rollback). Si un produit est introuvable, la commande n'est donc pas créée à moitié.
	tx, err := store.db.Begin()
	if err != nil {
		return Order{}, fmt.Errorf("début de la transaction : %w", err)
	}
	// Rollback ne fait rien si Commit a déjà réussi : on peut donc toujours l'appeler avec defer
	defer tx.Rollback()

	var userExists bool
	err = tx.QueryRow(`SELECT EXISTS (SELECT 1 FROM users WHERE id = $1)`, userID).Scan(&userExists)
	if err != nil {
		return Order{}, fmt.Errorf("recherche de l'utilisateur : %w", err)
	}
	if !userExists {
		return Order{}, ErrUserNotFound
	}

	items, err := findProducts(tx, lines)
	if err != nil {
		return Order{}, err
	}

	orderID, orderReference, err := insertOrder(tx, userID, status)
	if err != nil {
		return Order{}, err
	}

	for _, item := range items {
		_, err := tx.Exec(
			`INSERT INTO order_items (order_id, product_id, product_reference, title, unit_price, quantity)
			VALUES ($1, $2, $3, $4, $5, $6)`,
			orderID, item.ProductID, item.ProductReference, item.Title, item.UnitPrice, item.Quantity,
		)
		if err != nil {
			return Order{}, fmt.Errorf("ajout d'un produit à la commande : %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return Order{}, fmt.Errorf("enregistrement de la commande : %w", err)
	}

	return store.FindByReference(orderReference)
}

// findProducts retrouve chaque produit demandé et copie son titre et son prix TTC actuels.
// Une commande enregistre toujours le prix TTC : c'est le prix affiché dans le panier et payé par le client.
func findProducts(tx *sql.Tx, lines []api.OrderLine) ([]Item, error) {
	items := make([]Item, 0, len(lines))

	for _, line := range lines {
		item := Item{ProductReference: line.ProductReference, Quantity: line.Quantity}

		err := tx.QueryRow(
			`SELECT p.id, p.title, `+product.PriceTTCSQL+` FROM products p WHERE p.reference = $1`,
			line.ProductReference,
		).Scan(&item.ProductID, &item.Title, &item.UnitPrice)

		if errors.Is(err, sql.ErrNoRows) {
			// %w garde ErrProductNotFound (pour errors.Is), le message indique quel produit manque
			return nil, fmt.Errorf("%w : %s", ErrProductNotFound, line.ProductReference)
		}
		if err != nil {
			return nil, fmt.Errorf("recherche du produit %s : %w", line.ProductReference, err)
		}

		items = append(items, item)
	}

	return items, nil
}

// PayBasket crée une commande "payé" avec le contenu du panier de l'utilisateur, puis vide le panier.
// expectedTotal est le total TTC que le client a vu avant de payer : si le total a changé entre-temps
// (quantité, produit retiré, prix modifié), rien n'est enregistré et ErrBasketChanged est retournée.
func (store *Store) PayBasket(userID int, expectedTotal float64) (Order, error) {
	// Une seule transaction : la commande est créée et le panier vidé ensemble, ou rien du tout
	tx, err := store.db.Begin()
	if err != nil {
		return Order{}, fmt.Errorf("début de la transaction : %w", err)
	}
	defer tx.Rollback()

	// Le panier et ses lignes sont verrouillés (FOR UPDATE) jusqu'à la fin de la transaction : pendant
	// le paiement, le panier ne peut pas changer. Si le même panier est payé deux fois en même temps,
	// le second paiement attend, puis trouve le panier vide.
	// Les produits ont un verrou partagé (FOR SHARE) : leur prix ne peut pas changer pendant le paiement,
	// mais d'autres clients peuvent payer ou ajouter les mêmes produits en même temps.
	var basketID int
	err = tx.QueryRow(`SELECT id FROM baskets WHERE user_id = $1 FOR UPDATE`, userID).Scan(&basketID)
	if errors.Is(err, sql.ErrNoRows) {
		return Order{}, ErrEmptyBasket
	}
	if err != nil {
		return Order{}, fmt.Errorf("recherche du panier : %w", err)
	}

	_, err = tx.Exec(
		`SELECT 1 FROM basket_items bi JOIN products p ON p.id = bi.product_id
		WHERE bi.basket_id = $1
		ORDER BY p.id
		FOR UPDATE OF bi FOR SHARE OF p`,
		basketID,
	)
	if err != nil {
		return Order{}, fmt.Errorf("verrouillage du panier : %w", err)
	}

	var count int
	var total float64
	err = tx.QueryRow(
		`SELECT COUNT(*), COALESCE(SUM(`+product.PriceTTCSQL+` * bi.quantity), 0)
		FROM basket_items bi JOIN products p ON p.id = bi.product_id
		WHERE bi.basket_id = $1`,
		basketID,
	).Scan(&count, &total)
	if err != nil {
		return Order{}, fmt.Errorf("calcul du total du panier : %w", err)
	}

	if count == 0 {
		return Order{}, ErrEmptyBasket
	}
	if !SameAmount(total, expectedTotal) {
		return Order{}, ErrBasketChanged
	}

	orderID, orderReference, err := insertOrder(tx, userID, api.StatusPaid)
	if err != nil {
		return Order{}, err
	}

	// INSERT ... SELECT copie toutes les lignes du panier dans la commande en une seule requête
	_, err = tx.Exec(
		`INSERT INTO order_items (order_id, product_id, product_reference, title, unit_price, quantity)
		SELECT $1, p.id, p.reference, p.title, `+product.PriceTTCSQL+`, bi.quantity
		FROM basket_items bi JOIN products p ON p.id = bi.product_id
		WHERE bi.basket_id = $2
		ORDER BY p.title`,
		orderID, basketID,
	)
	if err != nil {
		return Order{}, fmt.Errorf("ajout des produits à la commande : %w", err)
	}

	// Le panier est vidé mais garde sa référence BSK-XXXXXX
	if _, err := tx.Exec(`DELETE FROM basket_items WHERE basket_id = $1`, basketID); err != nil {
		return Order{}, fmt.Errorf("vidage du panier : %w", err)
	}

	if err := tx.Commit(); err != nil {
		return Order{}, fmt.Errorf("enregistrement de la commande : %w", err)
	}

	return store.FindByReference(orderReference)
}

// insertOrder crée la commande avec une nouvelle référence CMD-XXXXXX.
// Si la référence tirée au hasard existe déjà, on en tire une autre.
func insertOrder(tx *sql.Tx, userID int, status string) (int, string, error) {
	for range maxReferenceAttempts {
		orderReference := reference.New(reference.Order)

		// ON CONFLICT DO NOTHING : si la référence existe déjà, rien n'est inséré et aucune ligne n'est renvoyée
		var orderID int
		err := tx.QueryRow(
			`INSERT INTO orders (reference, user_id, status) VALUES ($1, $2, $3)
			ON CONFLICT (reference) DO NOTHING
			RETURNING id`,
			orderReference, userID, status,
		).Scan(&orderID)

		if errors.Is(err, sql.ErrNoRows) {
			continue
		}
		if err != nil {
			return 0, "", fmt.Errorf("création de la commande : %w", err)
		}

		return orderID, orderReference, nil
	}

	return 0, "", errors.New("création de la commande : aucune référence libre trouvée")
}

// MarkPaid passe une commande "en attente" au statut "payé".
// La condition sur le statut dans la requête empêche de payer deux fois la même commande,
// même si deux paiements arrivent en même temps : le second ne modifie aucune ligne.
func (store *Store) MarkPaid(orderID int) error {
	result, err := store.db.Exec(
		`UPDATE orders SET status = $2 WHERE id = $1 AND status = $3`,
		orderID, api.StatusPaid, api.StatusPending,
	)
	if err != nil {
		return fmt.Errorf("paiement de la commande : %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("lecture du résultat : %w", err)
	}

	if rows == 0 {
		return ErrNotPending
	}

	return nil
}

// UpdateStatus change le statut d'une commande. cancelReason est vide sauf pour une annulation.
func (store *Store) UpdateStatus(orderID int, status, cancelReason string) error {
	// NULLIF($3, '') enregistre NULL quand la raison est vide (voir la contrainte CHECK de la table orders)
	result, err := store.db.Exec(
		`UPDATE orders SET status = $2, cancel_reason = NULLIF($3, '') WHERE id = $1`,
		orderID, status, cancelReason,
	)
	if err != nil {
		return fmt.Errorf("changement de statut : %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("lecture du résultat : %w", err)
	}

	if rows == 0 {
		return ErrOrderNotFound
	}

	return nil
}
