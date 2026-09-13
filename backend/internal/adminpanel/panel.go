// Package adminpanel defines the GoAdmin table generators for the back-office.
//
// Note: GoAdmin's generator API occasionally shifts between minor releases. This
// file targets github.com/GoAdminGroup/go-admin v1.2.25. If the admin image
// fails to compile, align the version in go.mod with the installed API.
package adminpanel

import (
	"os"
	"strings"

	"github.com/GoAdminGroup/go-admin/context"
	"github.com/GoAdminGroup/go-admin/modules/db"
	"github.com/GoAdminGroup/go-admin/plugins/admin/modules/table"
	"github.com/GoAdminGroup/go-admin/template/types"
	"github.com/GoAdminGroup/go-admin/template/types/form"
	"golang.org/x/crypto/bcrypt"
)

// photoURLFilter runs after the image-picker upload. GoAdmin saves the file
// to Store.Path and hands us back the bare filename, so turn that into the
// full public URL the site's <Image> actually needs. A pasted absolute URL
// (or an unchanged existing value) passes through untouched.
func photoURLFilter(value types.PostFieldModel) interface{} {
	v := value.Value.Value()
	if v == "" {
		return value.Row["photo_url"]
	}
	if strings.HasPrefix(v, "http://") || strings.HasPrefix(v, "https://") {
		return v
	}
	base := os.Getenv("PUBLIC_ADMIN_URL")
	if base == "" {
		base = "http://localhost:9033"
	}
	return strings.TrimRight(base, "/") + "/uploads/" + v
}

// Generators is the table set mounted by the admin engine.
var Generators = table.GeneratorList{
	"clients":       clientsTable,
	"preferences":   preferencesTable,
	"tours":         toursTable,
	"experiences":   experiencesTable,
	"journal_posts": journalTable,
	"inquiries":     inquiriesTable,
	"trip_history":  tripHistoryTable,
	"bookings":      bookingsTable,
}

var boolOptions = types.FieldOptions{
	{Text: "Yes", Value: "true"},
	{Text: "No", Value: "false"},
}

var bookingStatusOptions = types.FieldOptions{
	{Text: "Pending", Value: "pending"},
	{Text: "Confirmed", Value: "confirmed"},
	{Text: "Cancelled", Value: "cancelled"},
}

var categoryOptions = types.FieldOptions{
	{Text: "Beach & coastal", Value: "beach"},
	{Text: "Mountain & trekking", Value: "mountain"},
	{Text: "City breaks", Value: "city"},
	{Text: "Cultural & heritage", Value: "culture"},
	{Text: "Wildlife & safari", Value: "safari"},
	{Text: "Luxury & wellness", Value: "wellness"},
}

func clientsTable(ctx *context.Context) table.Table {
	t := table.NewDefaultTable(ctx, table.DefaultConfigWithDriver("postgresql"))

	info := t.GetInfo().HideFilterArea()
	info.AddField("ID", "id", db.Int).FieldSortable()
	info.AddField("Full name", "full_name", db.Varchar)
	info.AddField("Email", "email", db.Varchar)
	info.AddField("Travelers", "travelers", db.Int)
	info.AddField("Registered", "created_at", db.Timestamp)
	info.SetTable("clients").SetTitle("Clients").SetDescription("Registered clients")

	fl := t.GetForm()
	fl.AddField("Full name", "full_name", db.Varchar, form.Text).FieldMust()
	fl.AddField("Email", "email", db.Varchar, form.Email).FieldMust()
	fl.AddField("Travelers", "travelers", db.Int, form.Number).FieldDefault("2")
	fl.AddField("New password", "password_hash", db.Varchar, form.Password).
		FieldHelpMsg("Leave blank to keep the current password").
		FieldPostFilterFn(func(value types.PostFieldModel) interface{} {
			v := value.Value.Value()
			if v == "" {
				return value.Row["password_hash"]
			}
			b, err := bcrypt.GenerateFromPassword([]byte(v), bcrypt.DefaultCost)
			if err != nil {
				return value.Row["password_hash"]
			}
			return string(b)
		})
	fl.SetTable("clients").SetTitle("Clients").SetDescription("Registered clients")

	return t
}

func preferencesTable(ctx *context.Context) table.Table {
	t := table.NewDefaultTable(ctx, table.DefaultConfigWithDriver("postgresql"))

	info := t.GetInfo().HideFilterArea()
	info.AddField("ID", "id", db.Int).FieldSortable()
	info.AddField("Client", "client_id", db.Int)
	info.AddField("Interest", "key", db.Varchar)
	info.SetTable("preferences").SetTitle("Preferences").SetDescription("Travel interests per client")

	fl := t.GetForm()
	fl.AddField("Client ID", "client_id", db.Int, form.Number).FieldMust()
	fl.AddField("Interest", "key", db.Varchar, form.SelectSingle).
		FieldOptions(types.FieldOptions{
			{Text: "Beach & coastal", Value: "beach"},
			{Text: "Mountain & trekking", Value: "mountain"},
			{Text: "City breaks", Value: "city"},
			{Text: "Cultural & heritage", Value: "culture"},
			{Text: "Wildlife & safari", Value: "safari"},
			{Text: "Luxury & wellness", Value: "wellness"},
		}).FieldMust()
	fl.SetTable("preferences").SetTitle("Preferences").SetDescription("Travel interests per client")

	return t
}

func toursTable(ctx *context.Context) table.Table {
	t := table.NewDefaultTable(ctx, table.DefaultConfigWithDriver("postgresql"))

	info := t.GetInfo().HideFilterArea()
	info.AddField("ID", "id", db.Int).FieldSortable()
	info.AddField("Slug", "slug", db.Varchar)
	info.AddField("Days", "duration_days", db.Int)
	info.AddField("Category", "category", db.Varchar)
	info.AddField("Price (cents)", "price_cents", db.Int)
	info.AddField("Rating", "rating", db.Numeric)
	info.AddField("Featured", "featured", db.Bool)
	info.SetTable("tours").SetTitle("Tours").SetDescription("Trip catalogue")

	fl := t.GetForm()
	fl.AddField("Slug", "slug", db.Varchar, form.Text).FieldMust()
	fl.AddField("Duration (days)", "duration_days", db.Int, form.Number).FieldMust()
	fl.AddField("Category", "category", db.Varchar, form.SelectSingle).
		FieldOptions(categoryOptions).FieldDefault("beach")
	fl.AddField("Price (cents)", "price_cents", db.Int, form.Number).FieldMust()
	fl.AddField("Rating", "rating", db.Numeric, form.Text).FieldDefault("0")
	fl.AddField("Photo", "photo_url", db.Varchar, form.File).
		FieldPostFilterFn(photoURLFilter)
	fl.AddField("Featured", "featured", db.Bool, form.SelectSingle).
		FieldOptions(boolOptions).FieldDefault("false")
	fl.AddField("Translations (JSON)", "translations", db.JSON, form.TextArea).
		FieldHelpMsg(`Raw { "en": { "title": "...", "country": "...", "groupType": "...", "summary": "...", ... } }. No per-locale editor yet - edit the JSON directly.`)
	fl.SetTable("tours").SetTitle("Tours").SetDescription("Trip catalogue")

	return t
}

func experiencesTable(ctx *context.Context) table.Table {
	t := table.NewDefaultTable(ctx, table.DefaultConfigWithDriver("postgresql"))

	info := t.GetInfo().HideFilterArea()
	info.AddField("ID", "id", db.Int).FieldSortable()
	info.AddField("Slug", "slug", db.Varchar)
	info.AddField("New", "is_new", db.Bool)
	info.SetTable("experiences").SetTitle("Experiences").SetDescription("Short activities")

	fl := t.GetForm()
	fl.AddField("Slug", "slug", db.Varchar, form.Text).FieldMust()
	fl.AddField("Photo", "photo_url", db.Varchar, form.File).
		FieldPostFilterFn(photoURLFilter)
	fl.AddField("New", "is_new", db.Bool, form.SelectSingle).
		FieldOptions(boolOptions).FieldDefault("false")
	fl.AddField("Translations (JSON)", "translations", db.JSON, form.TextArea).
		FieldHelpMsg(`Raw { "en": { "title": "...", "location": "...", "priceLabel": "..." } }. No per-locale editor yet - edit the JSON directly.`)
	fl.SetTable("experiences").SetTitle("Experiences").SetDescription("Short activities")

	return t
}

func journalTable(ctx *context.Context) table.Table {
	t := table.NewDefaultTable(ctx, table.DefaultConfigWithDriver("postgresql"))

	info := t.GetInfo().HideFilterArea()
	info.AddField("ID", "id", db.Int).FieldSortable()
	info.AddField("Slug", "slug", db.Varchar)
	info.AddField("Published", "published_at", db.Timestamp)
	info.SetTable("journal_posts").SetTitle("Journal").SetDescription("Editorial posts")

	fl := t.GetForm()
	fl.AddField("Slug", "slug", db.Varchar, form.Text).FieldMust()
	fl.AddField("Published at", "published_at", db.Timestamp, form.Datetime)
	fl.AddField("Photo", "photo_url", db.Varchar, form.File).
		FieldPostFilterFn(photoURLFilter)
	fl.AddField("Translations (JSON)", "translations", db.JSON, form.TextArea).
		FieldHelpMsg(`Raw { "en": { "title": "...", "excerpt": "...", "body": "..." } }. No per-locale editor yet - edit the JSON directly.`)
	fl.SetTable("journal_posts").SetTitle("Journal").SetDescription("Editorial posts")

	return t
}

func inquiriesTable(ctx *context.Context) table.Table {
	t := table.NewDefaultTable(ctx, table.DefaultConfigWithDriver("postgresql"))

	info := t.GetInfo().HideFilterArea()
	info.AddField("ID", "id", db.Int).FieldSortable()
	info.AddField("Name", "name", db.Varchar)
	info.AddField("Email", "email", db.Varchar)
	info.AddField("Tour", "tour_id", db.Int)
	info.AddField("Received", "created_at", db.Timestamp).FieldSortable()
	info.SetTable("inquiries").SetTitle("Inquiries").SetDescription("Contact-form messages")

	fl := t.GetForm()
	fl.AddField("Name", "name", db.Varchar, form.Text).FieldMust()
	fl.AddField("Email", "email", db.Varchar, form.Email).FieldMust()
	fl.AddField("Tour ID", "tour_id", db.Int, form.Number)
	fl.AddField("Message", "message", db.Text, form.TextArea).FieldMust()
	fl.SetTable("inquiries").SetTitle("Inquiries").SetDescription("Contact-form messages")

	return t
}

func bookingsTable(ctx *context.Context) table.Table {
	t := table.NewDefaultTable(ctx, table.DefaultConfigWithDriver("postgresql"))

	info := t.GetInfo().HideFilterArea()
	info.AddField("ID", "id", db.Int).FieldSortable()
	info.AddField("Client ID", "client_id", db.Int)
	info.AddField("Tour ID", "tour_id", db.Int)
	info.AddField("Travelers", "travelers", db.Int)
	info.AddField("Start date", "start_date", db.Varchar)
	info.AddField("Status", "status", db.Varchar)
	info.AddField("Price (cents)", "price_cents", db.Int)
	info.AddField("Booked", "created_at", db.Timestamp).FieldSortable()
	info.SetTable("bookings").SetTitle("Bookings").SetDescription("Tour reservation requests")

	fl := t.GetForm()
	fl.AddField("Client ID", "client_id", db.Int, form.Number).FieldMust()
	fl.AddField("Tour ID", "tour_id", db.Int, form.Number).FieldMust()
	fl.AddField("Travelers", "travelers", db.Int, form.Number).FieldDefault("1")
	fl.AddField("Start date", "start_date", db.Varchar, form.Text).
		FieldHelpMsg(`ISO format, e.g. "2026-09-20"`).FieldMust()
	fl.AddField("Status", "status", db.Varchar, form.SelectSingle).
		FieldOptions(bookingStatusOptions).FieldDefault("pending")
	fl.AddField("Price (cents)", "price_cents", db.Int, form.Number).
		FieldHelpMsg("Total for the whole party, in USD cents (tour price × travelers).").
		FieldDefault("0")
	fl.SetTable("bookings").SetTitle("Bookings").SetDescription("Tour reservation requests")

	return t
}

func tripHistoryTable(ctx *context.Context) table.Table {
	t := table.NewDefaultTable(ctx, table.DefaultConfigWithDriver("postgresql"))

	info := t.GetInfo().HideFilterArea()
	info.AddField("ID", "id", db.Int).FieldSortable()
	info.AddField("Client ID", "client_id", db.Int)
	info.AddField("Tour ID", "tour_id", db.Int)
	info.AddField("Visited on", "visited_on", db.Varchar)
	info.SetTable("trip_history").SetTitle("Trip history").SetDescription("Tours a client has actually been on")

	fl := t.GetForm()
	fl.AddField("Client ID", "client_id", db.Int, form.Number).FieldMust()
	fl.AddField("Tour ID", "tour_id", db.Int, form.Number).FieldMust()
	fl.AddField("Visited on", "visited_on", db.Varchar, form.Text).
		FieldHelpMsg("Free text, e.g. \"Jun 2026\"")
	fl.SetTable("trip_history").SetTitle("Trip history").SetDescription("Tours a client has actually been on")

	return t
}
