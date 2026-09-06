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
// httpapi/i18n.go), falling back to "en" per field. The plain string
// columns (Title, Country, ...) stay for one release as a read fallback
// and are dropped in a later migration once the frontend no longer reads
// them.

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
	PhotoURL     string  `gorm:"size:500" json:"photoUrl"`
	Featured     bool    `gorm:"not null;default:false" json:"featured"`

	// Non-localised structured content.
	Gallery  datatypes.JSON `gorm:"type:jsonb;not null;default:'[]'" json:"gallery"`
	Lat      *float64       `json:"lat,omitempty"`
	Lng      *float64       `json:"lng,omitempty"`
	Category string         `gorm:"size:32;index" json:"category"` // one of PREFERENCE_OPTIONS ids: beach|mountain|city|culture|safari|wellness

	// Localised text: title, country, groupType, summary, highlights,
	// included, excluded, itinerary, meetingPoint, whatToBring, faqs.
	Translations datatypes.JSON `gorm:"type:jsonb;not null;default:'{}'" json:"-"`

	// Deprecated read-fallback columns (dropped in a later migration).
	Title     string `gorm:"size:160" json:"title"`
	Country   string `gorm:"size:80" json:"country"`
	GroupType string `gorm:"size:60" json:"groupType"`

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

	// Deprecated read-fallback columns.
	Title      string `gorm:"size:160" json:"title"`
	Location   string `gorm:"size:120" json:"location"`
	PriceLabel string `gorm:"size:60" json:"priceLabel"`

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

	// Deprecated read-fallback columns.
	Title       string `gorm:"size:200" json:"title"`
	PublishedOn string `gorm:"size:40" json:"publishedOn"`
	Excerpt     string `gorm:"size:400" json:"excerpt"`

	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// Review is one traveller review shown on a tour page. Persona content, so
// the text is not localised per row.
type Review struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	TourID     uint      `gorm:"index;not null" json:"tourId"`
	AuthorName string    `gorm:"size:120;not null" json:"authorName"`
	Country    string    `gorm:"size:80" json:"country"`
	Rating     int       `gorm:"not null" json:"rating"`
	Date       string    `gorm:"size:40" json:"date"`
	Text       string    `gorm:"type:text;not null" json:"text"`
	CreatedAt  time.Time `json:"createdAt"`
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
	}
}
