// Package card vérifie les informations d'une carte bancaire : numéro, date d'expiration et CVC.
// Il n'y a pas de vraie banque (le sujet n'attend pas Stripe) : on vérifie que la carte est bien écrite
// et qu'elle n'est pas expirée. Le client s'en sert pour signaler une erreur pendant la saisie,
// le serveur pour refuser une carte invalide.
package card

import (
	"errors"
	// Hors cours : strconv convertit du texte en nombre (Atoi : "08" donne 8).
	"strconv"
	"strings"
	"time"

	"leboncoin/internal/api"
)

// Le message de ces erreurs est affiché tel quel à l'utilisateur.
var (
	ErrNumber  = errors.New("Numéro de carte invalide")
	ErrExpiry  = errors.New("Date d'expiration invalide (format MM/AA)")
	ErrExpired = errors.New("La carte est expirée")
	ErrCVC     = errors.New("Le CVC doit contenir 3 ou 4 chiffres")
)

// Check vérifie toute la carte. now est la date du jour (passée en paramètre pour pouvoir tester).
func Check(card api.Card, now time.Time) error {
	if err := CheckNumber(card.Number); err != nil {
		return err
	}
	if err := CheckExpiry(card.Expiry, now); err != nil {
		return err
	}

	return CheckCVC(card.CVC)
}

// Digits retourne le numéro de carte sans les espaces ni les tirets ("4242 4242..." donne "42424242...").
func Digits(number string) string {
	number = strings.ReplaceAll(number, " ", "")
	return strings.ReplaceAll(number, "-", "")
}

// CheckNumber vérifie un numéro de carte : 13 à 19 chiffres, et une clé de Luhn correcte.
func CheckNumber(number string) error {
	digits := Digits(number)

	if len(digits) < 13 || len(digits) > 19 || !onlyDigits(digits) {
		return ErrNumber
	}
	if !luhn(digits) {
		return ErrNumber
	}

	return nil
}

// luhn vérifie la clé de Luhn, le calcul utilisé par toutes les cartes bancaires pour repérer
// une faute de frappe : en partant de la droite, un chiffre sur deux est doublé (9 est retiré
// si le double dépasse 9), et la somme de tous les chiffres doit être un multiple de 10.
func luhn(digits string) bool {
	sum := 0
	double := false

	for i := len(digits) - 1; i >= 0; i-- {
		// digits[i] est un caractère entre '0' et '9' : on retire '0' pour obtenir le chiffre
		digit := int(digits[i] - '0')
		if double {
			digit *= 2
			if digit > 9 {
				digit -= 9
			}
		}
		sum += digit
		double = !double
	}

	return sum%10 == 0
}

// CheckExpiry vérifie une date d'expiration au format MM/AA. La carte reste valable
// jusqu'au dernier jour de son mois d'expiration.
func CheckExpiry(expiry string, now time.Time) error {
	expiry = strings.TrimSpace(expiry)

	if len(expiry) != 5 || expiry[2] != '/' || !onlyDigits(expiry[:2]) || !onlyDigits(expiry[3:]) {
		return ErrExpiry
	}

	// Les deux parties ne contiennent que des chiffres : Atoi ne peut pas échouer
	month, _ := strconv.Atoi(expiry[:2])
	year, _ := strconv.Atoi(expiry[3:])
	if month < 1 || month > 12 {
		return ErrExpiry
	}

	// La carte expire au début du mois suivant (time.Date passe à l'année suivante après décembre)
	end := time.Date(2000+year, time.Month(month)+1, 1, 0, 0, 0, 0, now.Location())
	if !now.Before(end) {
		return ErrExpired
	}

	return nil
}

// CheckCVC vérifie le code de sécurité au dos de la carte : 3 chiffres (4 pour certaines cartes).
func CheckCVC(cvc string) error {
	cvc = strings.TrimSpace(cvc)

	if len(cvc) < 3 || len(cvc) > 4 || !onlyDigits(cvc) {
		return ErrCVC
	}

	return nil
}

// Last4 retourne les 4 derniers chiffres de la carte, les seuls que l'on peut afficher.
func Last4(number string) string {
	digits := Digits(number)
	if len(digits) < 4 {
		return digits
	}

	return digits[len(digits)-4:]
}

// onlyDigits vérifie que text n'est fait que de chiffres.
func onlyDigits(text string) bool {
	if text == "" {
		return false
	}

	for _, char := range text {
		if char < '0' || char > '9' {
			return false
		}
	}

	return true
}
