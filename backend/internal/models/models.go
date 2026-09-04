// Package models holds the GORM entities shared by the REST API and the admin panel.
package models

import "time"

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
	ID           uint      `gorm:"primaryKey" json:"id"`
	Slug         string    `gorm:"size:80;uniqueIndex;not null" json:"slug"`
	Title        string    `gorm:"size:160;not null" json:"title"`
	Country      string    `gorm:"size:80;not null" json:"country"`
	DurationDays int       `gorm:"not null" json:"durationDays"`
	GroupType    string    `gorm:"size:60" json:"groupType"`
	PriceCents   int       `gorm:"not null" json:"priceCents"`
	Rating       float64   `gorm:"not null;default:0" json:"rating"`
	PhotoURL     string    `gorm:"size:500" json:"photoUrl"`
	Featured     bool      `gorm:"not null;default:false" json:"featured"`
	CreatedAt    time.Time `json:"createdAt"`
	UpdatedAt    time.Time `json:"updatedAt"`
}

// Experience is a short, bookable activity.
type Experience struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	Slug       string    `gorm:"size:80;uniqueIndex;not null" json:"slug"`
	Title      string    `gorm:"size:160;not null" json:"title"`
	Location   string    `gorm:"size:120;not null" json:"location"`
	PriceLabel string    `gorm:"size:60" json:"priceLabel"`
	IsNew      bool      `gorm:"not null;default:false" json:"isNew"`
	PhotoURL   string    `gorm:"size:500" json:"photoUrl"`
	CreatedAt  time.Time `json:"createdAt"`
	UpdatedAt  time.Time `json:"updatedAt"`
}

// JournalPost is an editorial entry for the "From the journal" section.
type JournalPost struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Slug        string    `gorm:"size:120;uniqueIndex;not null" json:"slug"`
	Title       string    `gorm:"size:200;not null" json:"title"`
	PublishedOn string    `gorm:"size:40;not null" json:"publishedOn"`
	Excerpt     string    `gorm:"size:400" json:"excerpt"`
	PhotoURL    string    `gorm:"size:500" json:"photoUrl"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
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
		&Inquiry{},
		&WishlistItem{},
		&TripHistoryEntry{},
	}
}
