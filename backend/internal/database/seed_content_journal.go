package database

import (
	"time"

	"github.com/technovizor/travel-agency/internal/models"
	"gorm.io/gorm"
)

type journalContent struct {
	slug      string
	title     string
	excerpt   string
	body      string
	published time.Time
}

func jdate(year int, month time.Month, day int) time.Time {
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
}

var journalSeed = []journalContent{
	{
		slug:      "best-time-to-visit-the-greek-islands",
		title:     "Best time to visit the Greek islands",
		excerpt:   "Shoulder-season crowds are thinner and the light is better for photos.",
		published: jdate(2026, time.August, 12),
		body: "July and August get all the attention, but they are also when the islands are hottest, priciest and most crowded. The ferries run full, the good tavernas need booking, and the midday light is flat and harsh.\n\nLate May to mid-June and September into early October are the sweet spot. The sea is warm enough to swim, the hill paths are still green rather than scorched, and the low sun in the evening turns every whitewashed lane gold. Prices drop, rooms open up, and you can walk into a taverna at eight and get a table by the water.\n\nOur small-group island trips run in those shoulder windows on purpose. If your dates are fixed for high summer, aim for the smaller islands where the crowds thin out and build your day around an early swim and a late dinner.",
	},
	{
		slug:      "packing-light-for-a-two-week-trip",
		title:     "Packing light for a two-week trip",
		excerpt:   "One carry-on, three outfits you can mix, and a packable rain shell.",
		published: jdate(2026, time.July, 28),
		body: "The trick to two weeks in a carry-on is not smaller versions of everything. It is fewer things that all work together. Pick one colour base, add one accent, and make sure every top goes with every bottom.\n\nThree outfits is enough for two weeks if you can do a sink wash. Merino wool tops dry overnight and do not hold smell; two of those plus a linen shirt cover most situations, smart or scruffy. One pair of shoes you can walk ten kilometres in, plus flip-flops that weigh nothing.\n\nA packable rain shell earns its space anywhere. Skip the umbrella. Roll clothes rather than fold them, keep toiletries to 100ml, and leave a third of the bag empty for the things you will inevitably buy.",
	},
	{
		slug:      "inside-our-kyoto-small-group-trail",
		title:     "Inside our Kyoto small-group trail",
		excerpt:   "Why we cap this trip at eight travelers and start before sunrise.",
		published: jdate(2026, time.July, 9),
		body: "Kyoto rewards the early riser more than almost anywhere we run trips. Fushimi Inari at seven in the morning is a quiet corridor of gates and birdsong. The same path at eleven is a slow shuffle behind selfie sticks.\n\nSo we start early, most days by half past six, and we cap the group at eight. Eight is small enough that a licensed local guide can talk at a normal volume, adjust the route on the day, and get everyone through a temple gate before the coaches arrive. It is also small enough to fit around one table for dinner.\n\nThe pay-off is a version of Kyoto that most visitors never see: gravel raked and empty, moss still wet, a monk sweeping the steps. By mid-morning, when the crowds build, we are already on to the next quiet thing.",
	},
}

// seedJournalContent merges localised title/excerpt/body and a real
// published date onto each journal post, upserting on every boot.
func seedJournalContent(db *gorm.DB) error {
	for _, c := range journalSeed {
		published := c.published
		updates := map[string]any{
			"translations": en(map[string]any{
				"title":   c.title,
				"excerpt": c.excerpt,
				"body":    c.body,
			}),
			"published_at": &published,
			// keep deprecated columns filled until the frontend drops them
			"title":        c.title,
			"excerpt":      c.excerpt,
			"published_on": c.published.Format("Jan 2, 2006"),
		}
		if err := db.Model(&models.JournalPost{}).
			Where("slug = ?", c.slug).Updates(updates).Error; err != nil {
			return err
		}
	}
	return nil
}
