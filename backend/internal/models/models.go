// Package models holds the GORM entities shared by the REST API and the admin panel.
package models

import (
	"time"

	"gorm.io/datatypes"
)

// Localised text on catalog models is stored as JSONB shaped
//
//	{ "<locale>": { "<field>": <string | array | object> } }
//
// Handlers flatten the requested locale onto the response (see
// httpapi/i18n.go), falling back to "en" per field.

// Client is a registered travel-agency customer.
type Client struct {
	ID                uint         `gorm:"primaryKey" json:"id"`
	FullName          string       `gorm:"size:160;not null" json:"fullName"`
	Email             string       `gorm:"size:255;uniqueIndex;not null" json:"email"`
	PasswordHash      string       `gorm:"size:255;not null" json:"-"`
	Travelers         int          `gorm:"not null;default:2" json:"travelers"`
	EmailVerified     bool         `gorm:"not null;default:false" json:"emailVerified"`
	VerificationToken string       `gorm:"size:64" json:"-"`
	AvatarURL         string       `gorm:"size:500" json:"avatarUrl"`
	Preferences       []Preference `gorm:"constraint:OnDelete:CASCADE" json:"preferences,omitempty"`
	CreatedAt         time.Time    `json:"createdAt"`
	UpdatedAt         time.Time    `json:"updatedAt"`
}

// Preference is one travel interest a client selected at registration
// (beach | mountain | city | culture | safari | wellness).
type Preference struct {
	ID       uint   `gorm:"primaryKey" json:"id"`
	ClientID uint   `gorm:"index;not null" json:"clientId"`
	Key      string `gorm:"size:32;not null" json:"key"`
}

// Tour is a small-group or tailor-made trip shown in the catalog.
type Tour struct {
	ID           uint    `gorm:"primaryKey" json:"id"`
	Slug         string  `gorm:"size:80;uniqueIndex;not null" json:"slug"`
	DurationDays int     `gorm:"not null" json:"durationDays"`
	PriceCents   int     `gorm:"not null" json:"priceCents"`
	Rating       float64 `gorm:"not null;default:0" json:"rating"`
	// ReviewCount is Viator's real review count for the synced product -
	// there's no local review pool backing it (see BookingURL below).
	ReviewCount int    `gorm:"not null;default:0" json:"reviewCount"`
	PhotoURL    string `gorm:"size:500" json:"photoUrl"`
	Featured    bool   `gorm:"not null;default:false" json:"featured"`
	// BookingURL is the real Viator product page. Reviews shown for a tour
	// are Viator's own (via Rating/ReviewCount above), not a local
	// traveller-submitted pool - there's nothing of ours to post one to.
	BookingURL string `gorm:"size:500" json:"bookingUrl,omitempty"`

	// Non-localised structured content.
	Gallery  datatypes.JSON `gorm:"type:jsonb;not null;default:'[]'" json:"gallery"`
	Lat      *float64       `json:"lat,omitempty"`
	Lng      *float64       `json:"lng,omitempty"`
	Category string         `gorm:"size:32;index" json:"category"` // one of PREFERENCE_OPTIONS ids: beach|mountain|city|culture|safari|wellness

	// Localised text: title, country, groupType, summary, highlights,
	// included, excluded, itinerary, meetingPoint, whatToBring, faqs.
	Translations datatypes.JSON `gorm:"type:jsonb;not null;default:'{}'" json:"-"`

	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// Experience is a short, bookable activity.
type Experience struct {
	ID       uint   `gorm:"primaryKey" json:"id"`
	Slug     string `gorm:"size:80;uniqueIndex;not null" json:"slug"`
	IsNew    bool   `gorm:"not null;default:false" json:"isNew"`
	PhotoURL string `gorm:"size:500" json:"photoUrl"`

	// Localised text: title, location, priceLabel.
	Translations datatypes.JSON `gorm:"type:jsonb;not null;default:'{}'" json:"-"`

	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// JournalPost is an editorial entry for the "From the journal" section.
type JournalPost struct {
	ID          uint       `gorm:"primaryKey" json:"id"`
	Slug        string     `gorm:"size:120;uniqueIndex;not null" json:"slug"`
	PublishedAt *time.Time `json:"publishedAt"`
	PhotoURL    string     `gorm:"size:500" json:"photoUrl"`

	// Localised text: title, excerpt, body.
	Translations datatypes.JSON `gorm:"type:jsonb;not null;default:'{}'" json:"-"`

	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// Review is one traveller review shown on a tour page. Seeded rows are
// persona content (ClientID nil); rows created through POST
// /tours/:slug/reviews carry the author's ClientID, capped at one per
// (tour, client) by idx_review_client_tour. Rating is numeric(2,1) so
// half-star scores (4.5) round-trip.
type Review struct {
	ID         uint    `gorm:"primaryKey" json:"id"`
	TourID     uint    `gorm:"index;not null;uniqueIndex:idx_review_client_tour" json:"tourId"`
	ClientID   *uint   `gorm:"uniqueIndex:idx_review_client_tour" json:"clientId,omitempty"`
	AuthorName string  `gorm:"size:120;not null" json:"authorName"`
	Country    string  `gorm:"size:80" json:"country"`
	Rating     float64 `gorm:"type:numeric(2,1);not null" json:"rating"`
	Date       string  `gorm:"size:40" json:"date"`
	Text       string  `gorm:"type:text;not null" json:"text"`
	// Lang is the ISO 639-1 code detected from Text at write time ("" when
	// detection was inconclusive). The frontend shows a "Translate" control
	// when it differs from the viewer's locale.
	Lang      string    `gorm:"size:8" json:"lang,omitempty"`
	CreatedAt time.Time `json:"createdAt"`
}

// ContentBlock holds marketing / UI copy, keyed by namespace + key. Value
// is JSONB shaped { "<locale>": <string | array | object> }; the
// /messages/:locale endpoint flattens it into a next-intl message tree.
type ContentBlock struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	Namespace string         `gorm:"size:60;uniqueIndex:idx_cb_ns_key;not null" json:"namespace"`
	Key       string         `gorm:"size:120;uniqueIndex:idx_cb_ns_key;not null" json:"key"`
	Value     datatypes.JSON `gorm:"type:jsonb;not null" json:"value"`
	UpdatedAt time.Time      `json:"updatedAt"`
}

// Inquiry is a message sent through the contact form.
type Inquiry struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Name      string    `gorm:"size:160;not null" json:"name"`
	Email     string    `gorm:"size:255;not null" json:"email"`
	Message   string    `gorm:"type:text;not null" json:"message"`
	TourID    *uint     `gorm:"index" json:"tourId,omitempty"`
	CreatedAt time.Time `json:"createdAt"`
}

// WishlistItem is a tour a client has saved for later.
type WishlistItem struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	ClientID  uint      `gorm:"uniqueIndex:idx_wishlist_client_tour;not null" json:"clientId"`
	TourID    uint      `gorm:"uniqueIndex:idx_wishlist_client_tour;not null" json:"tourId"`
	Tour      Tour      `json:"tour"`
	CreatedAt time.Time `json:"createdAt"`
}

// TripHistoryEntry records a tour a client has actually been on. Assigned by
// staff in the admin panel, since there's no self-serve booking flow yet.
type TripHistoryEntry struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	ClientID  uint      `gorm:"index;not null" json:"clientId"`
	TourID    uint      `gorm:"not null" json:"tourId"`
	Tour      Tour      `json:"tour"`
	VisitedOn string    `gorm:"size:40" json:"visitedOn"`
	CreatedAt time.Time `json:"createdAt"`
}

// TableName keeps the admin URL/table short (GORM's default pluralization
// would otherwise land on trip_history_entries).
func (TripHistoryEntry) TableName() string { return "trip_history" }

// Booking is a reservation request a client makes for a tour. Created
// through POST /me/bookings; there's no online payment yet, so staff
// confirm or cancel it from the admin panel.
type Booking struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	ClientID  uint      `gorm:"index;not null" json:"clientId"`
	TourID    uint      `gorm:"not null" json:"tourId"`
	Tour      Tour      `json:"tour"`
	Travelers int       `gorm:"not null;default:1" json:"travelers"`
	StartDate string    `gorm:"size:10;not null" json:"startDate"`                // ISO yyyy-mm-dd
	Status    string    `gorm:"size:20;not null;default:'pending'" json:"status"` // pending|confirmed|cancelled
	CreatedAt time.Time `json:"createdAt"`
}

// ExchangeRate is one "1 USD = Rate <Code>" factor, refreshed daily from
// the ECB reference feed (see internal/currency). Every priceCents in the
// catalog is USD; the USD row always has Rate 1.
type ExchangeRate struct {
	Code      string    `gorm:"primaryKey;size:3" json:"code"` // ISO 4217, e.g. "EUR"
	Rate      float64   `gorm:"not null" json:"rate"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// AllModels is the migration set consumed by database.Migrate.
func AllModels() []any {
	return []any{
		&Client{},
		&Preference{},
		&Tour{},
		&Experience{},
		&JournalPost{},
		&Review{},
		&ContentBlock{},
		&Inquiry{},
		&WishlistItem{},
		&TripHistoryEntry{},
		&Booking{},
		&ExchangeRate{},
	}
}
