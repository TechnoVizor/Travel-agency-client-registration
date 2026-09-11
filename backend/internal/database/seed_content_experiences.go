package database

import (
	"github.com/technovizor/travel-agency/internal/models"
	"gorm.io/gorm"
)

type experienceContent struct {
	slug       string
	title      string
	location   string
	priceLabel string
}

var experienceSeed = []experienceContent{
	{slug: "sunset-dhow-cruise", title: "Sunset dhow cruise", location: "Zanzibar", priceLabel: "$68 person"},
	{slug: "pasta-making-class", title: "Pasta making class", location: "Bologna", priceLabel: "$54 person"},
	{slug: "sahara-stargazing-camp", title: "Sahara stargazing camp", location: "Merzouga", priceLabel: "$120 person"},
	{slug: "fjord-kayak-tour", title: "Fjord kayak tour", location: "Bergen", priceLabel: "$95 person"},
	{slug: "night-market-food-crawl", title: "Night market food crawl", location: "Bangkok", priceLabel: "$42 person"},
	{slug: "alpine-via-ferrata-climb", title: "Alpine via ferrata climb", location: "Chamonix", priceLabel: "$110 person"},
	{slug: "coastal-cliff-paragliding", title: "Coastal cliff paragliding", location: "Algarve", priceLabel: "$135 person"},
	{slug: "vineyard-sunset-tasting", title: "Vineyard sunset tasting", location: "Tuscany", priceLabel: "$78 person"},
}

// seedExperienceContent merges localised title/location/priceLabel onto
// each experience row (keyed by slug), upserting on every boot.
func seedExperienceContent(db *gorm.DB) error {
	for _, c := range experienceSeed {
		updates := map[string]any{
			"translations": en(map[string]any{
				"title":      c.title,
				"location":   c.location,
				"priceLabel": c.priceLabel,
			}),
		}
		if err := db.Model(&models.Experience{}).
			Where("slug = ?", c.slug).Updates(updates).Error; err != nil {
			return err
		}
	}
	return nil
}
