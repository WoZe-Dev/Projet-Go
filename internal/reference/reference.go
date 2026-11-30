// Package reference génère les identifiants métier affichés aux utilisateurs (CMD-1F2S8B, BSK-1KH8E7, PDT-7D2K8N).
package reference

import (
	// Hors cours : math/rand/v2 tire des nombres au hasard. Un identifiant métier n'est pas un secret
	// (contrairement à un code de confirmation), donc crypto/rand n'est pas nécessaire ici.
	// L'unicité est garantie par la contrainte UNIQUE de la base, pas par le hasard.
	"math/rand/v2"
)

// Préfixes des identifiants métier.
const (
	Order   = "CMD"
	Basket  = "BSK"
	Product = "PDT"
)

const (
	// Chiffres et lettres majuscules : 36 caractères possibles
	alphabet = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	length   = 6
)

// New retourne un identifiant au format "<prefix>-XXXXXX", par exemple New(Order) donne "CMD-1F2S8B".
func New(prefix string) string {
	code := make([]byte, length)

	for i := range code {
		// rand.IntN(36) retourne un entier entre 0 et 35 : la position d'un caractère dans alphabet
		code[i] = alphabet[rand.IntN(len(alphabet))]
	}

	return prefix + "-" + string(code)
}
