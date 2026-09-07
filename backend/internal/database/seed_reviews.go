package database

import "github.com/technovizor/travel-agency/internal/models"

// reviewPool is the shared set of traveller reviews. Each tour gets a
// rotated slice keyed off its id, so counts and voices differ per page
// without hand-writing reviews for every tour.
var reviewPool = []models.Review{
	{AuthorName: "Marta Nowak", Country: "Poland", Date: "Aug 2026", Rating: 5, Text: "Exactly the trip the page promised. Small group, a guide who actually lives there, and not one moment that felt like a sales stop. Would book again without thinking."},
	{AuthorName: "James Whitfield", Country: "United Kingdom", Date: "Aug 2026", Rating: 5, Text: "The pacing was the standout. Enough structure that we never felt lost, enough free time that it never felt like a school trip. Our guide adjusted the route twice based on weather and it worked out better than the plan."},
	{AuthorName: "Sofia Duarte", Country: "Portugal", Date: "Jul 2026", Rating: 4.5, Text: "Genuinely great few days. Docked half a star only because one transfer ran late and we lost an afternoon. Everything else was well organised and the group stayed a comfortable size."},
	{AuthorName: "Kenji Aoki", Country: "Japan", Date: "Jul 2026", Rating: 5, Text: "Booked for my parents and joined last minute. The guide was patient with three generations walking at very different speeds. Clear instructions ahead of time, easy meeting point, no surprises on cost."},
	{AuthorName: "Rachel Adeyemi", Country: "United States", Date: "Jul 2026", Rating: 5, Text: "I research everything to death before booking and this still beat expectations. The included meals were local spots, not tourist canteens, and the reserve-now-pay-later option made it painless to commit early."},
	{AuthorName: "Liam O'Connor", Country: "Ireland", Date: "Jun 2026", Rating: 4, Text: "Solid, honest trip. The itinerary is accurate, and what's listed is what you get. Bring proper shoes, there is more walking than the summary lets on."},
	{AuthorName: "Nadia Haddad", Country: "France", Date: "Jun 2026", Rating: 5, Text: "Third time booking with Farhaven and the reason is consistency. Same standard of guide, same no-nonsense logistics, same fair price. The map and directions in the confirmation email were spot on."},
	{AuthorName: "Thomas Berg", Country: "Germany", Date: "May 2026", Rating: 5, Text: "Reserved a spot nine months out and every update arrived when they said it would. Day-of, the guide met us early to sort tickets so the group didn't queue. Small thing, big difference."},
	{AuthorName: "Priya Menon", Country: "India", Date: "May 2026", Rating: 4.5, Text: "Beautiful route and a knowledgeable guide. One morning felt a little rushed to fit everything in, I'd have traded a stop for more time at the main site. Still very much worth it."},
	{AuthorName: "Elena Rossi", Country: "Italy", Date: "Apr 2026", Rating: 5, Text: "No hidden detours, no gift-shop stops, no upsell. Just the trip. That is rarer than it should be. The cancellation terms were clear and I never needed them, which is the point."},
}

// reviewsForTour returns 6 pool entries rotated by the tour id.
func reviewsForTour(tourID uint) []models.Review {
	n := len(reviewPool)
	offset := int(tourID) % n
	out := make([]models.Review, 0, 6)
	for i := 0; i < 6; i++ {
		src := reviewPool[(offset+i)%n]
		src.TourID = tourID
		out = append(out, src)
	}
	return out
}
