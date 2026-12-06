// Package client appelle l'API HTTP du serveur depuis les applications en ligne de commande.
package client

import (
	// Hors cours : bytes.NewReader transforme des octets en corps de requête HTTP.
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"leboncoin/internal/api"
)

// Client envoie les requêtes au serveur et garde le token de session après la connexion.
type Client struct {
	baseURL    string
	httpClient *http.Client
	token      string
}

// New crée un Client pour le serveur à l'adresse baseURL (exemple : "http://server:8080").
func New(baseURL string) *Client {
	return &Client{
		baseURL: baseURL,
		// Hors cours : http.Client envoie des requêtes HTTP (le cours ne montre que le côté serveur).
		httpClient: &http.Client{Timeout: 10 * time.Second},
	}
}

// Register crée un compte et retourne le message du serveur.
func (client *Client) Register(email, password string) (string, error) {
	var response api.MessageResponse
	err := client.send(http.MethodPost, "/api/auth/register", api.Credentials{Email: email, Password: password}, &response)

	return response.Message, err
}

// Confirm confirme l'inscription avec le code reçu par email.
func (client *Client) Confirm(email, code string) (string, error) {
	var response api.MessageResponse
	err := client.send(http.MethodPost, "/api/auth/confirm", api.ConfirmRequest{Email: email, Code: code}, &response)

	return response.Message, err
}

// Login connecte l'utilisateur, garde le token de session et retourne son rôle (api.RoleClient ou api.RoleAdmin).
func (client *Client) Login(email, password string) (string, error) {
	var response api.LoginResponse
	if err := client.send(http.MethodPost, "/api/auth/login", api.Credentials{Email: email, Password: password}, &response); err != nil {
		return "", err
	}

	client.token = response.Token

	return response.Role, nil
}

// Logout supprime la session sur le serveur et oublie le token.
func (client *Client) Logout() (string, error) {
	var response api.MessageResponse
	err := client.send(http.MethodPost, "/api/auth/logout", nil, &response)
	client.token = ""

	return response.Message, err
}

// ForgotPassword demande l'envoi d'un code de réinitialisation par email.
func (client *Client) ForgotPassword(email string) (string, error) {
	var response api.MessageResponse
	err := client.send(http.MethodPost, "/api/auth/forgot-password", api.ForgotPasswordRequest{Email: email}, &response)

	return response.Message, err
}

// ResetPassword change le mot de passe avec le code reçu par email.
func (client *Client) ResetPassword(email, code, newPassword string) (string, error) {
	var response api.MessageResponse
	request := api.ResetPasswordRequest{Email: email, Code: code, NewPassword: newPassword}
	err := client.send(http.MethodPost, "/api/auth/reset-password", request, &response)

	return response.Message, err
}

// ListUsers retourne tous les utilisateurs (administrateurs uniquement).
func (client *Client) ListUsers() ([]api.User, error) {
	var users []api.User
	err := client.send(http.MethodGet, "/api/admin/users", nil, &users)

	return users, err
}

// CreateUser crée un compte déjà confirmé (administrateurs uniquement).
func (client *Client) CreateUser(request api.CreateUserRequest) (api.User, error) {
	var user api.User
	err := client.send(http.MethodPost, "/api/admin/users", request, &user)

	return user, err
}

// UpdateUser modifie un compte (administrateurs uniquement).
func (client *Client) UpdateUser(id int, request api.UpdateUserRequest) (api.User, error) {
	var user api.User
	err := client.send(http.MethodPut, fmt.Sprintf("/api/admin/users/%d", id), request, &user)

	return user, err
}

// DeleteUser supprime un compte (administrateurs uniquement) et retourne le message du serveur.
func (client *Client) DeleteUser(id int) (string, error) {
	var response api.MessageResponse
	err := client.send(http.MethodDelete, fmt.Sprintf("/api/admin/users/%d", id), nil, &response)

	return response.Message, err
}

// ListProducts récupère la liste de toutes les annonces.
func (client *Client) ListProducts() ([]api.Product, error) {
	var products []api.Product
	err := client.send(http.MethodGet, "/api/products", nil, &products)

	return products, err
}

// SearchProducts récupère les annonces qui respectent les critères de recherche.
// Les critères sont envoyés en JSON (POST) : ils peuvent contenir des espaces et des accents.
func (client *Client) SearchProducts(search api.ProductSearch) ([]api.Product, error) {
	var products []api.Product
	err := client.send(http.MethodPost, "/api/products/search", search, &products)

	return products, err
}

// GetBasket récupère le panier de l'utilisateur connecté.
func (client *Client) GetBasket() (api.Basket, error) {
	var basket api.Basket
	err := client.send(http.MethodGet, "/api/basket", nil, &basket)

	return basket, err
}

// AddToBasket ajoute quantity exemplaires d'un produit au panier et retourne le panier à jour.
func (client *Client) AddToBasket(productID, quantity int) (api.Basket, error) {
	var basket api.Basket
	request := api.AddToBasketRequest{ProductID: productID, Quantity: quantity}
	err := client.send(http.MethodPost, "/api/basket/items", request, &basket)

	return basket, err
}

// UpdateBasketItem change la quantité d'un produit du panier (0 le retire) et retourne le panier à jour.
func (client *Client) UpdateBasketItem(productID, quantity int) (api.Basket, error) {
	var basket api.Basket
	request := api.UpdateBasketItemRequest{Quantity: quantity}
	err := client.send(http.MethodPut, fmt.Sprintf("/api/basket/items/%d", productID), request, &basket)

	return basket, err
}

// RemoveFromBasket retire un produit du panier et retourne le panier à jour.
func (client *Client) RemoveFromBasket(productID int) (api.Basket, error) {
	var basket api.Basket
	err := client.send(http.MethodDelete, fmt.Sprintf("/api/basket/items/%d", productID), nil, &basket)

	return basket, err
}

// ClearBasket vide le panier et retourne le panier (vide) à jour.
func (client *Client) ClearBasket() (api.Basket, error) {
	var basket api.Basket
	err := client.send(http.MethodDelete, "/api/basket", nil, &basket)

	return basket, err
}

// GetProduct récupère la fiche détaillée d'un produit.
func (client *Client) GetProduct(id int) (api.Product, error) {
	var product api.Product
	err := client.send(http.MethodGet, fmt.Sprintf("/api/products/%d", id), nil, &product)

	return product, err
}

// CreateProduct dépose une nouvelle annonce (nécessite d'être connecté).
func (client *Client) CreateProduct(request api.CreateProductRequest) (api.Product, error) {
	var product api.Product
	err := client.send(http.MethodPost, "/api/products", request, &product)

	return product, err
}

// DeleteProduct supprime une annonce appartenant à l'utilisateur connecté.
func (client *Client) DeleteProduct(id int) (string, error) {
	var response api.MessageResponse
	err := client.send(http.MethodDelete, fmt.Sprintf("/api/products/%d", id), nil, &response)

	return response.Message, err
}

// ListAdminProducts récupère tous les produits (administrateurs uniquement).
func (client *Client) ListAdminProducts() ([]api.Product, error) {
	var products []api.Product
	err := client.send(http.MethodGet, "/api/admin/products", nil, &products)

	return products, err
}

// CreateAdminProduct crée un produit (administrateurs uniquement).
func (client *Client) CreateAdminProduct(request api.CreateProductRequest) (api.Product, error) {
	var product api.Product
	err := client.send(http.MethodPost, "/api/admin/products", request, &product)

	return product, err
}

// UpdateAdminProduct modifie un produit existant (administrateurs uniquement).
func (client *Client) UpdateAdminProduct(id int, request api.UpdateProductRequest) (api.Product, error) {
	var product api.Product
	err := client.send(http.MethodPut, fmt.Sprintf("/api/admin/products/%d", id), request, &product)

	return product, err
}

// DeleteAdminProduct supprime n'importe quel produit (administrateurs uniquement) et retourne le message du serveur.
func (client *Client) DeleteAdminProduct(id int) (string, error) {
	var response api.MessageResponse
	err := client.send(http.MethodDelete, fmt.Sprintf("/api/admin/products/%d", id), nil, &response)

	return response.Message, err
}

// ConfirmUser confirme un compte à la place de l'utilisateur (administrateurs uniquement).
func (client *Client) ConfirmUser(id int) (string, error) {
	var response api.MessageResponse
	err := client.send(http.MethodPost, fmt.Sprintf("/api/admin/users/%d/confirm", id), nil, &response)

	return response.Message, err
}

// ListMyOrders retourne les commandes de l'utilisateur connecté, les plus récentes d'abord.
func (client *Client) ListMyOrders() ([]api.Order, error) {
	var orders []api.Order
	err := client.send(http.MethodGet, "/api/orders", nil, &orders)

	return orders, err
}

// ListAllOrders retourne les commandes de tous les clients (administrateurs uniquement).
func (client *Client) ListAllOrders() ([]api.Order, error) {
	var orders []api.Order
	err := client.send(http.MethodGet, "/api/admin/orders", nil, &orders)

	return orders, err
}

// CreateOrder crée une commande pour le compte d'un client (administrateurs uniquement).
func (client *Client) CreateOrder(request api.CreateOrderRequest) (api.Order, error) {
	var order api.Order
	err := client.send(http.MethodPost, "/api/admin/orders", request, &order)

	return order, err
}

// UpdateOrderStatus change le statut d'une commande (administrateurs uniquement).
// reason est obligatoire pour annuler la commande, ignorée sinon.
func (client *Client) UpdateOrderStatus(reference, status, reason string) (api.Order, error) {
	var order api.Order
	request := api.UpdateOrderStatusRequest{Status: status, Reason: reason}
	err := client.send(http.MethodPatch, "/api/admin/orders/"+reference+"/status", request, &order)

	return order, err
}

// Pay paie des produits (le contenu du panier) par carte bancaire.
// Le serveur crée alors une commande au statut "payé".
func (client *Client) Pay(request api.PaymentRequest) (api.Order, error) {
	var order api.Order
	err := client.send(http.MethodPost, "/api/payments", request, &order)

	return order, err
}

// PayOrder paie par carte bancaire une commande "en attente" de l'utilisateur connecté.
func (client *Client) PayOrder(reference string, card api.Card) (api.Order, error) {
	var order api.Order
	err := client.send(http.MethodPost, "/api/orders/"+reference+"/payment", api.PayOrderRequest{Card: card}, &order)

	return order, err
}

// send envoie une requête HTTP (GET, POST, PUT, PATCH ou DELETE) au chemin path, avec data en JSON s'il n'est pas nil,
// puis lit la réponse JSON dans result.
// Si le serveur répond avec un code d'erreur (400 et plus), son message devient l'erreur retournée.
func (client *Client) send(method, path string, data any, result any) error {
	// body reste nil (pas de corps) quand il n'y a rien à envoyer, par exemple pour un GET
	var body io.Reader
	if data != nil {
		// Hors cours : json.Marshal transforme une valeur Go en JSON (comme json.NewEncoder, mais en mémoire).
		encoded, err := json.Marshal(data)
		if err != nil {
			return fmt.Errorf("préparation de la requête : %w", err)
		}
		body = bytes.NewReader(encoded)
	}

	// Hors cours : http.NewRequest prépare une requête pour pouvoir choisir la méthode et ajouter des headers.
	request, err := http.NewRequest(method, client.baseURL+path, body)
	if err != nil {
		return fmt.Errorf("préparation de la requête : %w", err)
	}

	if data != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	if client.token != "" {
		request.Header.Set("Authorization", "Bearer "+client.token)
	}

	response, err := client.httpClient.Do(request)
	if err != nil {
		return fmt.Errorf("serveur injoignable : %w", err)
	}
	defer response.Body.Close()

	if response.StatusCode >= http.StatusBadRequest {
		var message api.MessageResponse
		if err := json.NewDecoder(response.Body).Decode(&message); err != nil {
			return fmt.Errorf("réponse invalide du serveur (code %d)", response.StatusCode)
		}

		return errors.New(message.Message)
	}

	if result != nil {
		if err := json.NewDecoder(response.Body).Decode(result); err != nil {
			return fmt.Errorf("lecture de la réponse : %w", err)
		}
	}

	return nil
}
