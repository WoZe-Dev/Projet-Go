package main

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"leboncoin/internal/api"
	"leboncoin/internal/client"
	"leboncoin/internal/product"
	"leboncoin/internal/ui"

	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"
)

// searchScreen est l'onglet "Rechercher" : un formulaire avec les critères de recherche
// (nom, description, catégorie, prix HT et prix TTC). Une fois validé, l'onglet "Annonces"
// s'ouvre et n'affiche que les annonces trouvées. Les critères restent remplis pour une nouvelle recherche.
func searchScreen(server *client.Client, email string) ui.Screen {
	var name, description, category string
	var minPrice, maxPrice, minPriceTTC, maxPriceTTC string

	return ui.NewFormScreen("Rechercher",
		func() *huh.Form {
			return huh.NewForm(
				huh.NewGroup(
					huh.NewInput().Title("Nom").Placeholder("Ex : vélo").Value(&name),
					huh.NewInput().Title("Description").Placeholder("Ex : bon état").Value(&description),
					huh.NewSelect[string]().Title("Catégorie").Options(categoryOptions()...).Value(&category),
				).Title("Rechercher une annonce").Description("Laissez vides les critères dont vous n'avez pas besoin"),
				huh.NewGroup(
					priceInput("Prix HT minimum (€)", &minPrice),
					priceInput("Prix HT maximum (€)", &maxPrice),
					priceInput("Prix TTC minimum (€)", &minPriceTTC),
					priceInput("Prix TTC maximum (€)", &maxPriceTTC),
				).Title("Prix").Description("Prix TTC = prix HT + TVA de 20 %"),
			)
		},
		func() tea.Msg {
			search := api.ProductSearch{Name: name, Description: description, Category: category}

			var err error
			if search.MinPrice, err = parseOptionalPrice(minPrice); err != nil {
				return ui.Notice("", err)
			}
			if search.MaxPrice, err = parseOptionalPrice(maxPrice); err != nil {
				return ui.Notice("", err)
			}
			if search.MinPriceTTC, err = parseOptionalPrice(minPriceTTC); err != nil {
				return ui.Notice("", err)
			}
			if search.MaxPriceTTC, err = parseOptionalPrice(maxPriceTTC); err != nil {
				return ui.Notice("", err)
			}

			// Même vérification que le serveur, pour afficher l'erreur sans quitter le formulaire
			if err := product.ValidateSearch(search); err != nil {
				return ui.Notice("", err)
			}

			return ui.OpenScreenMsg{Screen: newSearchResultsModel(server, email, search)}
		},
	)
}

// priceInput crée un champ de prix facultatif, vérifié pendant la saisie.
func priceInput(title string, value *string) *huh.Input {
	return huh.NewInput().Title(title).Placeholder("Ex : 49,90").Value(value).
		Validate(func(text string) error {
			_, err := parseOptionalPrice(text)
			return err
		})
}

// parseOptionalPrice convertit un prix saisi ("49,90" ou "49.90") en nombre.
// Un champ vide donne nil : pas de limite de prix.
func parseOptionalPrice(text string) (*float64, error) {
	text = strings.ReplaceAll(strings.TrimSpace(text), ",", ".")
	if text == "" {
		return nil, nil
	}

	price, err := strconv.ParseFloat(text, 64)
	// La condition est écrite « prix valide » : ParseFloat accepte "NaN" (pas un nombre), qui est refusé ainsi
	if err != nil || !(price >= 0 && price <= product.MaxSearchPrice) {
		return nil, errors.New("Entrez un prix positif, par exemple 49,90")
	}

	return &price, nil
}

// categoryOptions retourne les catégories proposées, avec en premier "Toutes les catégories"
// (valeur vide : la catégorie n'est pas un critère).
func categoryOptions() []huh.Option[string] {
	options := []huh.Option[string]{huh.NewOption("Toutes les catégories", "")}
	for _, category := range product.Categories {
		options = append(options, huh.NewOption(category, category))
	}

	return options
}

// describeSearch résume les critères d'une recherche, par exemple « nom : vélo  •  TTC ≤ 100.00 € ».
func describeSearch(search api.ProductSearch) string {
	var parts []string

	if name := strings.TrimSpace(search.Name); name != "" {
		parts = append(parts, "nom : "+name)
	}
	if description := strings.TrimSpace(search.Description); description != "" {
		parts = append(parts, "description : "+description)
	}
	if search.Category != "" {
		parts = append(parts, "catégorie : "+search.Category)
	}
	if prices := priceRange("HT", search.MinPrice, search.MaxPrice); prices != "" {
		parts = append(parts, prices)
	}
	if prices := priceRange("TTC", search.MinPriceTTC, search.MaxPriceTTC); prices != "" {
		parts = append(parts, prices)
	}

	if len(parts) == 0 {
		return "toutes les annonces"
	}

	return strings.Join(parts, "  •  ")
}

// priceRange décrit une limite de prix : « HT de 10.00 € à 50.00 € », « HT ≥ 10.00 € » ou « HT ≤ 50.00 € ».
// Retourne "" s'il n'y a pas de limite.
func priceRange(label string, min, max *float64) string {
	switch {
	case min != nil && max != nil:
		return fmt.Sprintf("%s de %.2f € à %.2f €", label, *min, *max)
	case min != nil:
		return fmt.Sprintf("%s ≥ %.2f €", label, *min)
	case max != nil:
		return fmt.Sprintf("%s ≤ %.2f €", label, *max)
	}

	return ""
}
