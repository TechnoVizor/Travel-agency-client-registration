package database

import "github.com/technovizor/travel-agency/internal/models"

func gal(prefix string) []string {
	return []string{
		"/tours/" + prefix + "-1.jpg",
		"/tours/" + prefix + "-2.jpg",
		"/tours/" + prefix + "-3.jpg",
		"/tours/" + prefix + "-4.jpg",
		"/tours/" + prefix + "-5.jpg",
	}
}

// tourContent returns the merge payload for every tour, keyed by slug:
// three hand-written, the rest from genericTour().
func tourContent(base map[string]models.Tour) []tourSeed {
	g := func(slug string) []string { return []string{base[slug].PhotoURL} }
	d := func(slug string) int { return base[slug].DurationDays }

	nyc := tourSeed{
		slug: "new-york-city-lights", title: "New York city lights", country: "United States", groupType: "Self-guided", category: "city",
		lat: 40.758, lng: -73.9855, gallery: gal("nyc"),
		summary: "Five self-guided days built around New York after dark. You get a tuned route, timed tips for the views that are worth the queue, and a local on call, then you walk it at your own speed. Made for travellers who want the city without a flag to follow.",
		highlights: []string{
			"Rooftop and skyline viewpoints timed for golden hour and blue hour",
			"A walkable evening route through Midtown, the Village and DUMBO",
			"Skip-the-line entry to one observation deck of your choice",
			"A local guide reachable by phone the whole trip",
		},
		included: []string{
			"Curated 5-day route with offline maps",
			"One observation deck ticket (Edge, Top of the Rock or Empire State)",
			"A subway card loaded for the week",
			"24/7 phone support from a New York-based guide",
		},
		excluded: []string{"Flights and airport transfers", "Accommodation", "Meals and drinks", "Broadway or event tickets"},
		itinerary: []stop{
			{"Midtown by night", "Start at Bryant Park, work up through the Theater District, and finish on an observation deck for the first skyline view. Notes tell you which entrance and which time slot to book."},
			{"Downtown and the bridges", "The Financial District after the crowds leave, then a walk across Brooklyn Bridge into DUMBO for the Manhattan Bridge shot everyone wants and few frame well."},
			{"The Village and the High Line", "Greenwich Village at dusk, the High Line lit up, and a stretch of Chelsea galleries that stay open late on Thursdays."},
			{"Uptown and the park", "Central Park's quieter northern half, the reservoir at sunset, and the Upper East Side museum mile if you want an indoor afternoon."},
			{"Your New York", "A short list of neighbourhood options (Harlem, Williamsburg, Long Island City) to pick from, then an easy route back for onward travel."},
		},
		meetingPt: map[string]string{
			"address":    "Bryant Park, 42nd St entrance, New York, NY 10018",
			"directions": "No fixed meeting. The trip is self-guided from day one. The welcome call happens the evening before by phone, and the route notes start at the Bryant Park fountain.",
			"transit":    "B, D, F or M to 42 St-Bryant Pk, or the 7 to 5 Av. From JFK take the AirTrain to the E train; from Newark take the train to Penn Station and walk five minutes.",
		},
		whatToBring: []string{"Shoes you can walk 15,000 steps in", "A light layer for the evenings", "A phone power bank", "A camera if you shoot more than a phone allows"},
		faqs: []faq{
			{"Is this actually guided?", "It's self-guided. You get the route, the timings and a local on the phone, but you walk it alone or with your own party. There is no group and no daily meet-up."},
			{"Which observation deck should I pick?", "Edge for the open-air glass floor, Top of the Rock for the Empire State in your photo, Empire State for the classic. The notes cover the best slot for each."},
			{"Do I need to book anything myself?", "Only your flights and hotel. The deck ticket, subway card and route are handled. Restaurant and bar suggestions are in the notes but not reserved."},
			{"Is it safe to walk the route at night?", "The route sticks to busy, well-lit areas and ends each evening by a reasonable hour. Your guide flags anything to skip if you're travelling solo."},
		},
	}

	kyoto := tourSeed{
		slug: "kyoto-temple-trail", title: "Kyoto temple trail", country: "Japan", groupType: "Private guide", category: "culture",
		lat: 35.0116, lng: 135.7681, gallery: gal("kyoto"),
		summary: "Six days walking Kyoto's temple districts with a private guide who starts before the gates open. Early light, quiet gravel, and the context that turns a photo stop into something you remember. Paced for people who would rather see four places properly than ten in passing.",
		highlights: []string{
			"Fushimi Inari's gates before the day-trippers arrive",
			"A private guide, licensed and Kyoto-born, for all six days",
			"A tea ceremony in a working machiya, not a display room",
			"The Philosopher's Path and northern Higashiyama on foot",
		},
		included: []string{
			"Private licensed guide for six full days",
			"All temple and shrine entry fees",
			"A private tea ceremony",
			"Daily rail and bus passes for the group",
		},
		excluded: []string{"Flights and airport transfers", "Accommodation", "Most lunches and all dinners", "Personal spending"},
		itinerary: []stop{
			{"Southern Higashiyama", "Kiyomizu-dera at opening, then down through Sannenzaka and Ninenzaka before the lanes fill, finishing at Yasaka Shrine."},
			{"Fushimi Inari at dawn", "On the mountain for first light, up through the gates to the quiet upper shrines, and back down as the first tour groups start up."},
			{"Arashiyama and the west", "The bamboo grove early, Tenryu-ji's garden, and a slow afternoon along the river to the lesser-visited Gio-ji moss temple."},
			{"The northern temples", "Kinkaku-ji's gold pavilion, Ryoan-ji's rock garden, and Ninna-ji, with the timing worked so you beat the coaches at each."},
			{"The Philosopher's Path", "Ginkaku-ji, then the canal path south past Honen-in and Eikan-do, ending at Nanzen-ji's aqueduct and a tea ceremony nearby."},
			{"Free day with options", "Nothing scheduled. Your guide leaves a shortlist (Daitoku-ji's sub-temples, a day trip to Nara, or Nishiki Market) and is reachable if plans change."},
		},
		meetingPt: map[string]string{
			"address":    "Kyoto Station, Central Gate, under the big clock",
			"directions": "Meet your guide at the Central Gate inside Kyoto Station each morning, or arrange a pickup from your hotel lobby the evening before. The guide carries a small Farhaven card.",
			"transit":    "Kyoto Station is the terminus for the Haruka express from Kansai Airport (about 75 minutes) and every city bus line. Most Higashiyama hotels are a 10-minute taxi from the station.",
		},
		whatToBring: []string{"Slip-on shoes, since you'll remove them at temples", "Socks without holes, for the same reason", "A small cash amount for lunches and offerings", "A light rain layer in the June-July season"},
		faqs: []faq{
			{"How early are the early starts?", "Two mornings begin around 6:00 to reach Fushimi Inari and the bamboo grove before the crowds. The rest start at a civil 8:30 to 9:00."},
			{"Is six days of temples too many?", "The route is built to vary across gardens, mountain shrines, a market and a tea ceremony, so it doesn't blur. The free day also breaks it up."},
			{"Can the guide handle dietary needs?", "Yes. Tell us before departure and the guide will steer lunch recommendations accordingly. Kyoto has good vegetarian and Buddhist cuisine options."},
			{"What if it rains?", "Kyoto in the rain is quieter and the moss is at its best. The guide shifts the order to favour covered walks and interiors, and carries spare umbrellas."},
		},
	}

	bali := tourSeed{
		slug: "bali-beach-retreat", title: "Bali beach retreat", country: "Indonesia", groupType: "Small group", category: "beach",
		lat: -8.6705, lng: 115.2126, gallery: gal("bali"),
		summary: "Seven days on Bali's south and east coasts in a small group, built around water and rest rather than a packed sightseeing list. Mornings in the sea, afternoons unscheduled, and a couple of set-piece days for the temples and rice terraces that earn the trip inland.",
		highlights: []string{
			"A capped small group, most departures run with eight",
			"Sunrise snorkel off Amed with a local boat captain",
			"A day at the Tegallalang rice terraces and Tirta Empul",
			"Long stretches of genuinely free beach time",
		},
		included: []string{
			"Small-group guide for seven days",
			"Airport transfers on the standard arrival day",
			"Snorkel gear and the Amed boat trip",
			"Daily breakfast and two group dinners",
		},
		excluded: []string{"International flights", "Accommodation", "Lunches and most dinners", "Spa treatments and personal spending"},
		itinerary: []stop{
			{"Arrival in the south", "Airport pickup, a transfer to the Bukit peninsula, and a first sunset at Uluwatu with a welcome dinner above the cliffs."},
			{"Bukit beaches", "A slow day between the peninsula's coves (Padang Padang, Bingin, Nyang Nyang if the tide allows), with the afternoon left open."},
			{"East to Amed", "The coast road east, a stop at the water palace in Tirtagangga, and into the fishing village of Amed by late afternoon."},
			{"Amed by boat", "Out at sunrise with a local captain to snorkel the Japanese wreck and the coral gardens, back for a long lazy afternoon."},
			{"Temples and terraces", "One inland day: the Tegallalang rice terraces early, a purification spring at Tirta Empul, and a late lunch in Ubud before returning to the coast."},
			{"Free day", "Nothing planned. Dive course, a spa afternoon, or simply the beach, and the guide helps you book whatever you choose."},
			{"Slow morning and departure", "A final swim, then transfers timed to your flight. Late checkout is arranged where the hotel allows."},
		},
		meetingPt: map[string]string{
			"address":    "Ngurah Rai International Airport (DPS), Arrivals hall",
			"directions": "A Farhaven driver meets your flight in the arrivals hall with a name board. If your flight changes, message the trip number and we'll adjust the pickup.",
			"transit":    "The trip starts with an airport pickup, so no transit is needed on day one. For the free day, the guide arranges scooters or a driver as you prefer.",
		},
		whatToBring: []string{"Reef-safe sunscreen", "A rash guard for long snorkel sessions", "Sandals plus one pair of closed shoes for temples", "A sarong, or buy one on arrival for temple entry"},
		faqs: []faq{
			{"Is this a party trip?", "No. It's built around water, rest and a couple of culture days. Evenings are relaxed group dinners, not a bar crawl."},
			{"Do I need to be a strong swimmer?", "For the snorkel day, basic confidence in open water is enough, the captain stays close and floatation is provided. Beach days are up to you."},
			{"Why isn't accommodation included?", "Travellers wanted the freedom to pick their own level, from guesthouse to resort. We send a vetted shortlist near each night's location once you book."},
			{"When is the best time to go?", "The dry season, April to October, has the calmest water for snorkelling. Departures run year-round; the guide works around afternoon rain in the wet months."},
		},
	}

	coords := map[string][2]float64{
		"swiss-alps-trek":         {46.0207, 7.7491},
		"marrakech-medina":        {31.6295, -7.9811},
		"santorini-caldera":       {36.4162, 25.429},
		"lisbon-coastal-drive":    {38.7223, -9.1393},
		"prague-old-town-walk":    {50.0875, 14.4213},
		"cape-town-safari":        {-33.9249, 18.4241},
		"sydney-harbour-cruise":   {-33.861, 151.21},
		"lisbon-tram-and-tiles":   {38.7139, -9.1394},
		"kyoto-autumn-gardens":    {35.0270, 135.7887},
		"cape-town-winelands":     {-33.9321, 18.8602},
		"reykjavik-ring-road":     {64.1466, -21.9426},
		"reykjavik-golden-circle": {64.3271, -20.1199},
		"bali-ubud-highlands":     {-8.5069, 115.2625},
		"marrakech-desert-nights": {31.0996, -4.0122},
		"hanoi-old-quarter-food":  {21.0333, 105.8500},
		"hanoi-to-halong-bay":     {20.9101, 107.1839},
		"cusco-sacred-valley":     {-13.5183, -71.9781},
		"cusco-inca-trail":        {-13.1631, -72.5450},
		"queenstown-alpine-week":  {-45.0312, 168.6626},
		"queenstown-lake-wanaka":  {-44.7000, 169.1500},
		"havana-classic-cars":     {23.1136, -82.3666},
		"havana-vinales-valley":   {22.6167, -83.7167},
	}
	categories := map[string]string{
		"swiss-alps-trek":         "mountain",
		"marrakech-medina":        "culture",
		"santorini-caldera":       "wellness",
		"lisbon-coastal-drive":    "beach",
		"prague-old-town-walk":    "city",
		"cape-town-safari":        "safari",
		"sydney-harbour-cruise":   "beach",
		"lisbon-tram-and-tiles":   "city",
		"kyoto-autumn-gardens":    "culture",
		"cape-town-winelands":     "wellness",
		"reykjavik-ring-road":     "mountain",
		"reykjavik-golden-circle": "wellness",
		"bali-ubud-highlands":     "mountain",
		"marrakech-desert-nights": "safari",
		"hanoi-old-quarter-food":  "culture",
		"hanoi-to-halong-bay":     "beach",
		"cusco-sacred-valley":     "culture",
		"cusco-inca-trail":        "mountain",
		"queenstown-alpine-week":  "mountain",
		"queenstown-lake-wanaka":  "wellness",
		"havana-classic-cars":     "city",
		"havana-vinales-valley":   "culture",
	}
	titles := map[string]string{
		"swiss-alps-trek":         "Swiss Alps trek",
		"marrakech-medina":        "Marrakech medina",
		"santorini-caldera":       "Santorini caldera",
		"lisbon-coastal-drive":    "Lisbon coastal drive",
		"prague-old-town-walk":    "Prague old town walk",
		"cape-town-safari":        "Cape Town safari",
		"sydney-harbour-cruise":   "Sydney harbour cruise",
		"lisbon-tram-and-tiles":   "Lisbon tram and tiles",
		"kyoto-autumn-gardens":    "Kyoto autumn gardens",
		"cape-town-winelands":     "Cape Town winelands",
		"reykjavik-ring-road":     "Reykjavik ring road",
		"reykjavik-golden-circle": "Reykjavik golden circle",
		"bali-ubud-highlands":     "Bali Ubud highlands",
		"marrakech-desert-nights": "Marrakech desert nights",
		"hanoi-old-quarter-food":  "Hanoi old quarter food",
		"hanoi-to-halong-bay":     "Hanoi to Halong Bay",
		"cusco-sacred-valley":     "Cusco sacred valley",
		"cusco-inca-trail":        "Cusco Inca Trail",
		"queenstown-alpine-week":  "Queenstown alpine week",
		"queenstown-lake-wanaka":  "Queenstown and Lake Wanaka",
		"havana-classic-cars":     "Havana classic cars",
		"havana-vinales-valley":   "Havana and Vinales valley",
	}
	countries := map[string]string{
		"swiss-alps-trek":         "Switzerland",
		"marrakech-medina":        "Morocco",
		"santorini-caldera":       "Greece",
		"lisbon-coastal-drive":    "Portugal",
		"prague-old-town-walk":    "Czechia",
		"cape-town-safari":        "South Africa",
		"sydney-harbour-cruise":   "Australia",
		"lisbon-tram-and-tiles":   "Portugal",
		"kyoto-autumn-gardens":    "Japan",
		"cape-town-winelands":     "South Africa",
		"reykjavik-ring-road":     "Iceland",
		"reykjavik-golden-circle": "Iceland",
		"bali-ubud-highlands":     "Indonesia",
		"marrakech-desert-nights": "Morocco",
		"hanoi-old-quarter-food":  "Vietnam",
		"hanoi-to-halong-bay":     "Vietnam",
		"cusco-sacred-valley":     "Peru",
		"cusco-inca-trail":        "Peru",
		"queenstown-alpine-week":  "New Zealand",
		"queenstown-lake-wanaka":  "New Zealand",
		"havana-classic-cars":     "Cuba",
		"havana-vinales-valley":   "Cuba",
	}
	groupTypes := map[string]string{
		"swiss-alps-trek":         "Active",
		"marrakech-medina":        "Small group",
		"santorini-caldera":       "Couples",
		"lisbon-coastal-drive":    "Self-drive",
		"prague-old-town-walk":    "Small group",
		"cape-town-safari":        "Guided",
		"sydney-harbour-cruise":   "Couples",
		"lisbon-tram-and-tiles":   "Small group",
		"kyoto-autumn-gardens":    "Private guide",
		"cape-town-winelands":     "Couples",
		"reykjavik-ring-road":     "Self-drive",
		"reykjavik-golden-circle": "Small group",
		"bali-ubud-highlands":     "Small group",
		"marrakech-desert-nights": "Small group",
		"hanoi-old-quarter-food":  "Small group",
		"hanoi-to-halong-bay":     "Small group",
		"cusco-sacred-valley":     "Guided",
		"cusco-inca-trail":        "Active",
		"queenstown-alpine-week":  "Active",
		"queenstown-lake-wanaka":  "Couples",
		"havana-classic-cars":     "Small group",
		"havana-vinales-valley":   "Small group",
	}

	out := []tourSeed{nyc, kyoto, bali}
	for slug, c := range coords {
		out = append(out, genericTour(slug, titles[slug], countries[slug], groupTypes[slug], categories[slug], d(slug), c[0], c[1], g(slug)))
	}
	return out
}
