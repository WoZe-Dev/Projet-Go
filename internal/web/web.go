// Package web contient les fonctions communes aux routes HTTP du serveur (lecture et écriture du JSON).
package web

import (
	"encoding/json"
	"log"
	"net/http"
	// Hors cours : strings contient des fonctions pour manipuler du texte.
	"strings"

	"leboncoin/internal/api"
)

// ReadJSON lit le corps JSON de la requête dans destination.
func ReadJSON(r *http.Request, destination any) error {
	// Hors cours : json.NewDecoder fait l'inverse de json.NewEncoder (module 10) : il lit du JSON.
	return json.NewDecoder(r.Body).Decode(destination)
}

// WriteJSON envoie data en JSON avec le code HTTP status.
func WriteJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("écriture de la réponse : %v", err)
	}
}

// WriteMessage envoie un message JSON {"message": "..."} avec le code HTTP status.
func WriteMessage(w http.ResponseWriter, status int, message string) {
	WriteJSON(w, status, api.MessageResponse{Message: message})
}

// InternalError affiche l'erreur dans les logs du serveur et renvoie un message générique au client.
func InternalError(w http.ResponseWriter, err error) {
	log.Printf("erreur interne : %v", err)
	WriteMessage(w, http.StatusInternalServerError, "Erreur interne du serveur")
}

// BearerToken retourne le token de session envoyé dans le header "Authorization: Bearer <token>".
func BearerToken(r *http.Request) string {
	return strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
}
