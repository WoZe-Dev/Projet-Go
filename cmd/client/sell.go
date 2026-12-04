package main

import (
	"leboncoin/internal/api"
	"leboncoin/internal/client"
	"leboncoin/internal/product"
	"leboncoin/internal/ui"

	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"
)

// sellScreen est l'onglet "Vendre" : un formulaire en 4 pages pour déposer une annonce.
func sellScreen(server *client.Client) ui.Screen {
	var title, priceInput, category, condition, location, description string

	categoryOptions := make([]huh.Option[string], 0, len(product.Categories))
	for _, c := range product.Categories {
		categoryOptions = append(categoryOptions, huh.NewOption(c, c))
	}

	conditionOptions := make([]huh.Option[string], 0, len(product.Conditions))
	for _, c := range product.Conditions {
		conditionOptions = append(conditionOptions, huh.NewOption(c, c))
	}

	return ui.NewFormScreen("Vendre",
		func() *huh.Form {
			return huh.NewForm(
				huh.NewGroup(
					huh.NewInput().Title("Titre de l'annonce").Placeholder("Ex : Vélo de ville").Value(&title),
					huh.NewInput().Title("Prix (€)").Placeholder("Ex : 120 ou 0 pour gratuit").Value(&priceInput).
						// Le prix est vérifié tout de suite : le formulaire ne passe pas à la page suivante s'il est invalide
						Validate(func(input string) error {
							_, err := parsePrice(input)
							return err
						}),
					huh.NewInput().Title("Localisation").Placeholder("Ex : Lyon 69003").Value(&location),
				).Title("Déposer une annonce"),
				huh.NewGroup(
					huh.NewSelect[string]().Title("Catégorie").Options(categoryOptions...).Value(&category),
				),
				huh.NewGroup(
					huh.NewSelect[string]().Title("État").Options(conditionOptions...).Value(&condition),
				),
				huh.NewGroup(
					huh.NewText().Title("Description").Description("alt+entrée pour aller à la ligne").
						Placeholder("Décrivez votre produit...").Value(&description),
				),
			)
		},
		func() tea.Msg {
			price, err := parsePrice(priceInput)
			if err != nil {
				return ui.Notice("", err)
			}

			created, err := server.CreateProduct(api.CreateProductRequest{
				Title:       title,
				Description: description,
				Price:       price,
				Category:    category,
				Condition:   condition,
				Location:    location,
			})
			if err != nil {
				return ui.Notice("", err)
			}

			title, priceInput, location, description = "", "", "", ""

			return ui.Notice("Annonce "+created.Reference+" publiée", nil)
		},
	)
}
