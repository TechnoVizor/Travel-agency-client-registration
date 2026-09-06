package database

import (
	"encoding/json"

	"github.com/technovizor/travel-agency/internal/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func cb(ns, key string, enVal any) models.ContentBlock {
	b, _ := json.Marshal(map[string]any{"en": enVal})
	return models.ContentBlock{Namespace: ns, Key: key, Value: b}
}

// seedContentBlocks loads the structural marketing content (the arrays that
// used to live in the frontend's seed-data.ts). Per-component UI strings
// are added namespace by namespace as the frontend is wired to next-intl.
// Upserts on every boot so the seed stays the source of truth in dev.
func seedContentBlocks(db *gorm.DB) error {
	blocks := []models.ContentBlock{
		cb("seo", "siteTitle", "Farhaven: small-group trips and tailor-made itineraries"),
		cb("seo", "siteDescription", "Small-group trips and tailor-made itineraries, planned by travelers who've been there."),

		cb("nav", "home", "Home"),
		cb("nav", "destinations", "Destinations"),
		cb("nav", "journal", "Journal"),
		cb("nav", "about", "About"),
		cb("nav", "contact", "Contact"),
		cb("nav", "logIn", "Log in"),
		cb("nav", "register", "Register"),
		cb("nav", "signOut", "Sign out"),
		cb("nav", "profile", "Profile"),
		cb("nav", "backToSearch", "Back to search"),
		cb("nav", "toggleMenu", "Toggle menu"),
		cb("nav", "openMenu", "Open menu"),

		cb("footer", "tagline", "Small-group trips and tailor-made itineraries, planned by travelers who've been there."),
		cb("footer", "backToTop", "Back to top"),
		cb("footer", "copyright", "© 2026 Farhaven Travel Co."),
		cb("footer", "legal", []string{"Privacy", "Terms", "Sitemap"}),

		cb("home", "heroTitle", "Inspiration for future getaways"),
		cb("home", "heroSubtitle", "Small-group trips and tailor-made itineraries, planned by travelers who've been there."),
		cb("home", "popularTours", "Popular tours"),
		cb("home", "newExperiences", "New experiences"),
		cb("home", "popularDestinations", "Popular destinations"),
		cb("home", "fromTheJournal", "From the journal"),
		cb("home", "seeAll", "See all"),
		cb("home", "weekendTrips", "Weekend trips"),
		cb("home", "shortTripsTitle", "Short trips near you"),
		cb("home", "shortTripsSubtitle", "Weekend-length getaways you can book on short notice. See what's close by."),
		cb("home", "whyTitle", "Why travel with us"),
		cb("home", "whyPoints", []map[string]string{
			{"title": "Small groups", "text": "Capped at ten travellers, always."},
			{"title": "Local guides", "text": "People who live where you're going."},
			{"title": "Routes we've walked", "text": "Every itinerary tested by our own team."},
			{"title": "No hidden detours", "text": "No packed buses, no commission-driven stops."},
		}),
		cb("home", "ctaTitle", "Your next trip is one click away"),
		cb("home", "ctaSubtitle", "Browse the full catalogue and find the trip that fits."),
		cb("home", "ctaButton", "Find your tour"),
		cb("home", "mapPrompt", "Allow location access to see trips near you"),
		cb("home", "mapEnable", "Enable location"),
		cb("home", "mapUnavailable", "Location unavailable, showing Lisbon"),

		cb("search", "where", "Where"),
		cb("search", "when", "When"),
		cb("search", "who", "Who"),
		cb("search", "anywhere", "Anywhere"),
		cb("search", "addDates", "Add dates"),
		cb("search", "addGuests", "Add guests"),
		cb("search", "search", "Search"),
		cb("search", "close", "Close search"),
		cb("search", "searchDestinations", "Search destinations"),
		cb("search", "suggestedDestinations", "Suggested destinations"),
		cb("search", "noMatches", "No matches"),
		cb("search", "tabDates", "Dates"),
		cb("search", "tabFlexible", "Flexible"),
		cb("search", "prevMonth", "Previous month"),
		cb("search", "nextMonth", "Next month"),
		cb("search", "weekdays", []string{"Mo", "Tu", "We", "Th", "Fr", "Sa", "Su"}),
		cb("search", "flexWeekend", "A weekend"),
		cb("search", "flexWeek", "A week"),
		cb("search", "flexMonth", "A month"),
		cb("search", "adults", "Adults"),
		cb("search", "adultsSub", "Ages 13 or above"),
		cb("search", "children", "Children"),
		cb("search", "childrenSub", "Ages 2 – 12"),
		cb("search", "infants", "Infants"),
		cb("search", "infantsSub", "Under 2"),
		cb("search", "pets", "Pets"),
		cb("search", "petsSub", "Travelling with an animal"),
		cb("search", "guestsCount", "{count, plural, one {# guest} other {# guests}}"),
		cb("search", "infantsCount", "{count, plural, one {# infant} other {# infants}}"),
		cb("search", "petsCount", "{count, plural, one {# pet} other {# pets}}"),
		cb("search", "increase", "Increase {label}"),
		cb("search", "decrease", "Decrease {label}"),

		cb("tour", "backToDestinations", "Back to destinations"),
		cb("tour", "factDuration", "Duration"),
		cb("tour", "factGroup", "Group"),
		cb("tour", "factLanguages", "Languages"),
		cb("tour", "factCancellation", "Cancellation"),
		cb("tour", "valLanguages", "English"),
		cb("tour", "valCancellation", "Free 48h"),
		cb("tour", "daysCount", "{count, plural, one {# day} other {# days}}"),
		cb("tour", "reviewsCount", "{count, plural, one {# review} other {# reviews}}"),
		cb("tour", "overview", "Overview"),
		cb("tour", "included", "What's included"),
		cb("tour", "dayByDay", "Day by day"),
		cb("tour", "gettingThere", "Getting there"),
		cb("tour", "reviews", "Reviews"),
		cb("tour", "goodToKnow", "Good to know"),
		cb("tour", "alsoLike", "You might also like"),
		cb("tour", "showMoreDays", "{count, plural, one {Show # more day} other {Show # more days}}"),
		cb("tour", "showLess", "Show less"),
		cb("tour", "showMoreReviews", "Show {count} more reviews"),
		cb("tour", "meetingPoint", "Meeting point"),
		cb("tour", "directions", "Directions"),
		cb("tour", "gettingAround", "Getting around"),
		cb("tour", "whatToBring", "What to bring"),
		cb("tour", "openInMaps", "Open in Google Maps"),
		cb("tour", "verifiedOnly", "Verified travellers only"),
		cb("tour", "leaveReview", "Leave a review"),
		cb("tour", "leaveReviewNote", "You can review a trip once you have travelled with us."),
		cb("tour", "perPerson", "/ person"),
		cb("tour", "reserve", "Reserve"),
		cb("tour", "notChargedYet", "You won't be charged yet"),
		cb("tour", "freeCancellation", "Free cancellation up to 48h before"),
		cb("tour", "payLater", "Reserve now, pay later"),
		cb("tour", "questions", "Questions?"),
		cb("tour", "contactUs", "Contact us"),
		cb("tour", "pickRating", "Pick a star rating first."),
		cb("tour", "reviewSubmitted", "Thanks. Your review is in moderation."),
		cb("tour", "yourName", "Your name"),
		cb("tour", "howWasTrip", "How was the trip?"),
		cb("tour", "postReview", "Post review"),
		cb("tour", "starAria", "{count, plural, one {# star} other {# stars}}"),

		cb("journal", "kicker", "Stories · guides · trip notes"),
		cb("journal", "heading", "Journal"),
		cb("journal", "backToJournal", "Back to journal"),
		cb("destinations", "heading", "Tours & destinations"),
		cb("destinations", "subtitle", "{count} small-group trips · 6 continents"),
		cb("destinations", "filteredCount", "{count, plural, one {# trip} other {# trips}} in {where}"),
		cb("destinations", "clearFilter", "Clear filter"),
		cb("destinations", "browseByDestination", "Browse by destination"),
		cb("destinations", "noMatch", "No trips match {where}."),
		cb("destinations", "seeAll", "See all destinations"),
		cb("destinations", "cities", []map[string]string{
			{"city": "Lisbon", "detail": "42 tours", "icon": "\U0001F68B"},
			{"city": "Kyoto", "detail": "31 tours", "icon": "⛩️"},
			{"city": "Cape Town", "detail": "27 tours", "icon": "⛰️"},
			{"city": "Reykjavik", "detail": "19 tours", "icon": "\U0001F30B"},
			{"city": "Bali", "detail": "58 tours", "icon": "\U0001F6D5"},
			{"city": "Marrakech", "detail": "23 tours", "icon": "\U0001F54C"},
		}),
		cb("destinations", "categories", []string{
			"Beach & coastal", "Mountain & trekking", "City breaks",
			"Cultural & heritage", "Wildlife & safari", "Luxury & wellness",
		}),
		cb("about", "stats", []map[string]string{
			{"value": "2014", "label": "Founded"},
			{"value": "12,000+", "label": "Travelers hosted"},
			{"value": "46", "label": "Countries covered"},
		}),
		cb("about", "values", []map[string]string{
			{"title": "Local expertise", "text": "Every guide lives where your trip happens."},
			{"title": "Small groups", "text": "Most trips are capped at ten travelers."},
			{"title": "Fair pricing", "text": "No commission-driven detours or hidden fees."},
		}),
		cb("contact", "details", []map[string]string{
			{"label": "Address", "value": "128 Harbor Street, Lisbon, Portugal"},
			{"label": "Phone", "value": "+351 21 555 0134"},
			{"label": "Email", "value": "hello@farhaven.example"},
			{"label": "Hours", "value": "Mon-Fri, 9:00-18:00 WET"},
		}),
		cb("footer", "columns", []map[string]any{
			{"title": "Company", "links": []string{"About us", "Journal", "Contact"}},
			{"title": "Support", "links": []string{"Help center", "Cancellation options", "Trust & safety"}},
			{"title": "Legal", "links": []string{"Privacy policy", "Terms of service", "Accessibility"}},
		}),
		cb("help", "faqs", []map[string]string{
			{"question": "How do I book a trip?", "answer": "Pick a tour or build a tailor-made itinerary, then reserve your spot with a deposit. We confirm availability and send a full payment schedule within one business day."},
			{"question": "Can I change my travel dates after booking?", "answer": "Yes, most trips can be rescheduled once for free up to 30 days before departure. See Cancellation options for the exact windows on your trip."},
			{"question": "What's included in the price?", "answer": "Accommodation, listed activities, local guides, and the transport described in the itinerary. Flights, travel insurance, and personal spending are not included unless stated."},
			{"question": "Do you offer group discounts?", "answer": "Groups of six or more travelling together get a discount applied automatically at checkout. Contact us for private group departures."},
			{"question": "How do I reach a guide during my trip?", "answer": "Every traveler gets a local emergency number and a shared itinerary with their guide's contact details before departure."},
		}),
		cb("cancellations", "tiers", []map[string]string{
			{"window": "30+ days before departure", "refund": "Full refund", "detail": "Cancel for any reason and get 100% of what you've paid back."},
			{"window": "15-29 days before departure", "refund": "50% refund", "detail": "Half of the trip cost is refunded; the deposit covers guide and lodging holds already made."},
			{"window": "0-14 days before departure", "refund": "No refund", "detail": "Bookings this close to departure are non-refundable, but can usually be rescheduled instead."},
		}),
		cb("trust", "pillars", []map[string]string{
			{"title": "Vetted local guides", "text": "Every guide is interviewed, background-checked, and re-certified each year."},
			{"title": "Secure payments", "text": "Payments are processed by PCI-compliant providers, and we never store card details."},
			{"title": "24/7 traveler support", "text": "A real person is reachable by phone or chat at any hour during an active trip."},
			{"title": "Transparent reviews", "text": "Ratings come only from travelers who completed a booked trip with us."},
		}),
		cb("sitemap", "sections", []map[string]any{
			{"title": "Explore", "links": []map[string]string{{"label": "Home", "href": "/"}, {"label": "Destinations", "href": "/destinations"}, {"label": "Journal", "href": "/journal"}}},
			{"title": "Company", "links": []map[string]string{{"label": "About us", "href": "/about"}, {"label": "Contact", "href": "/contact"}}},
			{"title": "Support", "links": []map[string]string{{"label": "Help center", "href": "/help"}, {"label": "Cancellation options", "href": "/cancellations"}, {"label": "Trust & safety", "href": "/trust-safety"}}},
			{"title": "Legal", "links": []map[string]string{{"label": "Privacy policy", "href": "/privacy"}, {"label": "Terms of service", "href": "/terms"}, {"label": "Accessibility", "href": "/accessibility"}}},
			{"title": "Account", "links": []map[string]string{{"label": "Log in", "href": "/login"}, {"label": "Register", "href": "/register"}, {"label": "Profile", "href": "/profile"}}},
		}),
	}

	return db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "namespace"}, {Name: "key"}},
		DoUpdates: clause.AssignmentColumns([]string{"value", "updated_at"}),
	}).Create(&blocks).Error
}
