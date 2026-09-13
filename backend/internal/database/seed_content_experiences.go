package database

import (
	"github.com/technovizor/travel-agency/internal/models"
	"gorm.io/gorm"
)

type experienceContent struct {
	slug string
	en   map[string]any
	ru   map[string]any
	lv   map[string]any
}

var experienceSeed = []experienceContent{
	{
		slug: "sunset-dhow-cruise",
		en:   map[string]any{"title": "Sunset dhow cruise", "location": "Zanzibar", "priceLabel": "$68 person"},
		ru:   map[string]any{"title": "Закатный круиз на доу", "location": "Занзибар", "priceLabel": "$68 с человека"},
		lv:   map[string]any{"title": "Saulrieta kruīzs ar dau laivu", "location": "Zanzibāra", "priceLabel": "$68 par personu"},
	},
	{
		slug: "pasta-making-class",
		en:   map[string]any{"title": "Pasta making class", "location": "Bologna", "priceLabel": "$54 person"},
		ru:   map[string]any{"title": "Мастер-класс по приготовлению пасты", "location": "Болонья", "priceLabel": "$54 с человека"},
		lv:   map[string]any{"title": "Pastas gatavošanas meistarklase", "location": "Boloņa", "priceLabel": "$54 par personu"},
	},
	{
		slug: "sahara-stargazing-camp",
		en:   map[string]any{"title": "Sahara stargazing camp", "location": "Merzouga", "priceLabel": "$120 person"},
		ru:   map[string]any{"title": "Кемпинг для наблюдения за звёздами в Сахаре", "location": "Мерзуга", "priceLabel": "$120 с человека"},
		lv:   map[string]any{"title": "Zvaigžņu vērošanas nometne Sahārā", "location": "Merzuga", "priceLabel": "$120 par personu"},
	},
	{
		slug: "fjord-kayak-tour",
		en:   map[string]any{"title": "Fjord kayak tour", "location": "Bergen", "priceLabel": "$95 person"},
		ru:   map[string]any{"title": "Тур на каяках по фьорду", "location": "Берген", "priceLabel": "$95 с человека"},
		lv:   map[string]any{"title": "Kajaku tūre pa fjordu", "location": "Bergena", "priceLabel": "$95 par personu"},
	},
	{
		slug: "night-market-food-crawl",
		en:   map[string]any{"title": "Night market food crawl", "location": "Bangkok", "priceLabel": "$42 person"},
		ru:   map[string]any{"title": "Гастрономическая прогулка по ночному рынку", "location": "Бангкок", "priceLabel": "$42 с человека"},
		lv:   map[string]any{"title": "Kulinārijas gājiens nakts tirgū", "location": "Bangkoka", "priceLabel": "$42 par personu"},
	},
	{
		slug: "alpine-via-ferrata-climb",
		en:   map[string]any{"title": "Alpine via ferrata climb", "location": "Chamonix", "priceLabel": "$110 person"},
		ru:   map[string]any{"title": "Альпийский маршрут via ferrata", "location": "Шамони", "priceLabel": "$110 с человека"},
		lv:   map[string]any{"title": "Alpu via ferrata kāpiens", "location": "Šamonī", "priceLabel": "$110 par personu"},
	},
	{
		slug: "coastal-cliff-paragliding",
		en:   map[string]any{"title": "Coastal cliff paragliding", "location": "Algarve", "priceLabel": "$135 person"},
		ru:   map[string]any{"title": "Параплан над прибрежными скалами", "location": "Алгарве", "priceLabel": "$135 с человека"},
		lv:   map[string]any{"title": "Gaisa pūķa lidojums virs krasta klintīm", "location": "Algarve", "priceLabel": "$135 par personu"},
	},
	{
		slug: "vineyard-sunset-tasting",
		en:   map[string]any{"title": "Vineyard sunset tasting", "location": "Tuscany", "priceLabel": "$78 person"},
		ru:   map[string]any{"title": "Дегустация вин на закате в винограднике", "location": "Тоскана", "priceLabel": "$78 с человека"},
		lv:   map[string]any{"title": "Vīna degustācija vīna dārzā saulrietā", "location": "Toskāna", "priceLabel": "$78 par personu"},
	},
}

// seedExperienceContent merges localised title/location/priceLabel onto
// each experience row (keyed by slug), upserting on every boot.
func seedExperienceContent(db *gorm.DB) error {
	for _, c := range experienceSeed {
		updates := map[string]any{
			"translations": tr(map[string]map[string]any{
				"en": c.en,
				"ru": c.ru,
				"lv": c.lv,
			}),
		}
		if err := db.Model(&models.Experience{}).
			Where("slug = ?", c.slug).Updates(updates).Error; err != nil {
			return err
		}
	}
	return nil
}
