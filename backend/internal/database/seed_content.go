package database

import (
	"encoding/json"
	"fmt"
	"strings"

	"gorm.io/datatypes"
)

// en wraps a locale-less field map as the { "en": {...} } translations blob.
func en(fields map[string]any) datatypes.JSON {
	b, _ := json.Marshal(map[string]any{"en": fields})
	return datatypes.JSON(b)
}

func jsonArr(v any) datatypes.JSON {
	b, _ := json.Marshal(v)
	return datatypes.JSON(b)
}

func f(v float64) *float64 { return &v }

type stop struct {
	Title string `json:"title"`
	Text  string `json:"text"`
}
type faq struct {
	Q string `json:"q"`
	A string `json:"a"`
}

// tourSeed is the localised + structured content for one tour, merged onto
// the row keyed by slug.
type tourSeed struct {
	slug        string
	title       string
	country     string
	groupType   string
	category    string // PREFERENCE_OPTIONS id: beach|mountain|city|culture|safari|wellness
	lat, lng    float64
	gallery     []string
	summary     string
	highlights  []string
	included    []string
	excluded    []string
	itinerary   []stop
	meetingPt   map[string]string // address, directions, transit
	whatToBring []string
	faqs        []faq
}

func (t tourSeed) translations() datatypes.JSON {
	return en(map[string]any{
		"title":        t.title,
		"country":      t.country,
		"groupType":    t.groupType,
		"summary":      t.summary,
		"highlights":   t.highlights,
		"included":     t.included,
		"excluded":     t.excluded,
		"itinerary":    t.itinerary,
		"meetingPoint": t.meetingPt,
		"whatToBring":  t.whatToBring,
		"faqs":         t.faqs,
	})
}

// genericTour builds plausible fallback content from a tour's own fields,
// mirroring the old frontend genericContent().
func genericTour(slug, title, country, groupType, category string, days int, lat, lng float64, gallery []string) tourSeed {
	selfGuided := strings.Contains(strings.ToLower(groupType), "self")
	itin := make([]stop, days)
	for i := 0; i < days; i++ {
		switch {
		case i == 0:
			itin[i] = stop{"Arrival and welcome", fmt.Sprintf("Meet your guide in %s, settle in, and walk through the plan for the days ahead over a first meal together.", country)}
		case i == days-1:
			itin[i] = stop{"Free morning and departure", "A relaxed final morning for last photos or a coffee before transfers. No fixed activities so you can catch any onward travel."}
		default:
			itin[i] = stop{fmt.Sprintf("Day %d", i+1), "A full day on the route: the main sights at an unhurried pace, a local lunch stop, and unscheduled time in the afternoon to explore on your own."}
		}
	}
	groupHighlight := "A capped small group, never a coach load"
	if strings.Contains(groupType, "Private") {
		groupHighlight = "A private guide for just your party"
	}
	transportOrNotes := "Ground transport described in the itinerary"
	if selfGuided {
		transportOrNotes = "Detailed route notes and offline maps"
	}
	fitnessAns := "Small-group departures are capped so everyone can hear the guide and move at one pace. Most run with six to ten travellers."
	if strings.Contains(groupType, "Private") {
		fitnessAns = "This departure is private: just you and the people you book with, plus your guide."
	}
	return tourSeed{
		slug: slug, title: title, country: country, groupType: groupType, category: category,
		lat: lat, lng: lng, gallery: gallery,
		summary: fmt.Sprintf("%s is a %d-day %s trip through %s. The route is one our team has travelled themselves: local guides, honest logistics, and time built in to slow down rather than a checklist of stops.", title, days, strings.ToLower(groupType), country),
		highlights: []string{
			fmt.Sprintf("%d days across %s at a human pace", days, country),
			groupHighlight,
			"Local guides who live where the trip happens",
			"No commission-driven shopping stops or hidden detours",
		},
		included: []string{
			"Local guide for all scheduled activities",
			transportOrNotes,
			"Entry tickets to listed sights",
			"Selected meals as noted in the day-by-day",
		},
		excluded:  []string{"International flights", "Travel insurance", "Personal spending and tips", "Meals not listed in the itinerary"},
		itinerary: itin,
		meetingPt: map[string]string{
			"address":    fmt.Sprintf("%s. The exact meeting point is confirmed in your booking email", country),
			"directions": "Your confirmation includes a pinned map, the guide's phone number, and a nearby landmark to aim for. Aim to arrive ten minutes early.",
			"transit":    "Public transport gets you within a short walk. If you're driving, paid parking is usually available nearby, so ask us and we'll send options.",
		},
		whatToBring: []string{"Comfortable walking shoes", "Weather-appropriate layers", "Reusable water bottle", "Passport or photo ID"},
		faqs: []faq{
			{"How large is the group?", fitnessAns},
			{"What's the fitness level?", "Moderate. Expect a few hours of walking on most days, some of it on uneven ground. Nothing technical, but a reasonable level of comfort on your feet helps."},
			{"Can I book now and pay later?", "Yes. Reserve your spot with a deposit and we'll send a payment schedule. The balance is due closer to departure."},
			{"What happens if the weather turns?", "Guides carry a wet-weather version of each day and will reorder the route to make the most of conditions. Trips run rain or shine."},
		},
	}
}
