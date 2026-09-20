// Package models holds the GORM entities shared by the REST API and the admin panel.
package models

import (
	"encoding/json"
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
	ID           uint   `gorm:"primaryKey" json:"id"`
	FullName     string `gorm:"size:160;not null" json:"fullName"`
	Email        string `gorm:"size:255;uniqueIndex;not null" json:"email"`
	PasswordHash string `gorm:"size:255;not null" json:"-"`
	Travelers    int    `gorm:"not null;default:2" json:"travelers"`
	// TokenVersion is embedded in every issued JWT and checked on every
	// authenticated request; bumping it (password change, "sign out
	// everywhere") invalidates every token issued before the bump.
	TokenVersion int    `gorm:"not null;default:0" json:"-"`
	AvatarURL    string `gorm:"size:500" json:"avatarUrl"`
	// GoogleSub is Google's stable account id (the ID token "sub" claim), set
	// once the account signs in with Google. NULL for password-only accounts;
	// the unique index allows any number of NULLs. Never serialized.
	GoogleSub   *string      `gorm:"size:255;uniqueIndex" json:"-"`
	Preferences []Preference `gorm:"constraint:OnDelete:CASCADE" json:"preferences,omitempty"`
	CreatedAt   time.Time    `json:"createdAt"`
	UpdatedAt   time.Time    `json:"updatedAt"`
}

// MarshalJSON adds googleLinked (derived from GoogleSub, which is never
// serialized itself) so every response that carries a Client - register,
// login, me, google - tells the frontend whether the account signs in with
// Google, in one place instead of at each handler.
func (c Client) MarshalJSON() ([]byte, error) {
	type plain Client // no methods, so no recursion into this one
	return json.Marshal(struct {
		plain
		GoogleLinked bool `json:"googleLinked"`
	}{plain(c), c.GoogleSub != nil})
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

// NewsletterSubscriber is an email address captured via the footer signup
// form. UniqueIndex on Email so a repeat submission of the same address is
// a harmless no-op rather than a duplicate row.
type NewsletterSubscriber struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Email     string    `gorm:"size:255;not null;uniqueIndex" json:"email"`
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
	ID        uint   `gorm:"primaryKey" json:"id"`
	ClientID  uint   `gorm:"index;not null" json:"clientId"`
	TourID    uint   `gorm:"not null" json:"tourId"`
	Tour      Tour   `json:"tour"`
	Travelers int    `gorm:"not null;default:1" json:"travelers"`
	StartDate string `gorm:"size:10;not null" json:"startDate"`                // ISO yyyy-mm-dd
	Status    string `gorm:"size:20;not null;default:'pending'" json:"status"` // pending|confirmed|cancelled
	// PriceCents is the total for the whole party (tour.PriceCents *
	// Travelers), snapshotted at booking time so a later change to the
	// tour's price doesn't rewrite the price of an existing reservation.
	// Always USD; converted to the caller's ?currency= at response time,
	// same as every other priceCents field (see httpapi/currency.go).
	PriceCents int       `gorm:"not null;default:0" json:"priceCents"`
	CreatedAt  time.Time `json:"createdAt"`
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
		&ContentBlock{},
		&Inquiry{},
		&NewsletterSubscriber{},
		&WishlistItem{},
		&TripHistoryEntry{},
		&Booking{},
		&ExchangeRate{},
	}
}
