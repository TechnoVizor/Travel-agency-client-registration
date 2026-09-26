// Package pdf renders the single-page "trip postcard" (task #36): a branded
// keepsake with the tour photo, a warm note, before-you-go reminders and a
// QR code back to the tour page. Not an itinerary dump - Viator-synced tours
// barely have an itinerary - just something nice to keep.
package pdf

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/jpeg"
	_ "image/png" // register PNG decoder for source photos
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/go-pdf/fpdf"
	qrcode "github.com/skip2/go-qrcode"
	"golang.org/x/image/draw"
)

// photoMaxEdge is the longest side a gallery photo is scaled down to before
// it goes in the PDF. Source images are 720px+ and shown ~40mm tall; the
// full-res bytes make a viewer re-decode a huge image on every scroll frame.
const photoMaxEdge = 480

// Postcard is everything the card needs. Title/Country come pre-localised.
type Postcard struct {
	Title   string
	Country string
	Days    int
	// PhotoURLs are the tour gallery, fetched server-side. Ones that won't
	// download are skipped, not an error. Rendered as a proportional photo
	// strip - one image alone is not blown up to the page width.
	PhotoURLs []string
	// TourURL is the QR target - the public page for this tour.
	TourURL string
}

// maxPhotos caps gallery images so the file stays a reasonable download.
const maxPhotos = 4

// Latin core fonts only for now; Cyrillic would need an embedded TTF. Dash
// bullets rather than "•" for the same reason.
var beforeYouGo = []string{
	"Check visa and entry rules with your government's official source before you travel - not a forum.",
	"Confirm the meeting point, time and pickup with the tour operator through your Viator booking. Farhaven cannot answer for the tour.",
	"Carry a paper and a digital copy of your Viator booking confirmation, passport and insurance. Store them apart.",
	"Travel insurance isn't optional. Make sure it covers medical care and cancellation.",
	"For weather, health and safety advisories, trust official channels over social media.",
}

const (
	pageW  = 210.0
	margin = 18.0
	bodyW  = pageW - 2*margin // 174mm
)

// Render builds the postcard. A photo that won't fetch is dropped; the rest
// of the card still renders.
func Render(ctx context.Context, p Postcard) ([]byte, error) {
	pdf := fpdf.New("P", "mm", "A4", "")
	pdf.SetMargins(margin, 16, margin)
	pdf.SetAutoPageBreak(true, 16)
	pdf.AddPage()
	tr := pdf.UnicodeTranslatorFromDescriptor("") // Latin-1

	ink := func() { pdf.SetTextColor(25, 31, 27) }
	muted := func() { pdf.SetTextColor(110, 112, 108) }

	// Wordmark
	ink()
	pdf.SetFont("Helvetica", "B", 15)
	pdf.CellFormat(bodyW, 9, "FARHAVEN", "", 1, "L", false, 0, "")
	pdf.Ln(2)

	// Photo strip: every gallery image that downloads, laid out at a fixed
	// height with proportional width and wrapped into rows. A single image
	// gets a modest centred thumbnail, not a full-width stretch.
	if imgs := fetchImages(ctx, p.PhotoURLs, maxPhotos); len(imgs) > 0 {
		drawPhotoStrip(pdf, imgs)
		pdf.Ln(5)
	}

	// Title + meta
	ink()
	pdf.SetFont("Helvetica", "B", 17)
	pdf.MultiCell(bodyW, 8, tr(p.Title), "", "L", false)
	muted()
	pdf.SetFont("Helvetica", "", 10)
	pdf.CellFormat(bodyW, 6, tr(meta(p)), "", 1, "L", false, 0, "")
	pdf.Ln(3)

	// Wish + warm line
	ink()
	pdf.SetFont("Helvetica", "I", 15)
	pdf.MultiCell(bodyW, 7, tr(p.Country+" is waiting."), "", "L", false)
	pdf.Ln(1)
	pdf.SetFont("Helvetica", "", 11)
	pdf.MultiCell(bodyW, 6, tr("Pack light, arrive curious. The best parts of a trip are the ones you didn't plan - leave room for them."), "", "L", false)
	pdf.Ln(4)

	// Before you go
	muted()
	pdf.SetFont("Helvetica", "B", 8)
	pdf.CellFormat(bodyW, 5, "BEFORE YOU GO", "", 1, "L", false, 0, "")
	ink()
	pdf.SetFont("Helvetica", "", 9)
	for _, b := range beforeYouGo {
		pdf.MultiCell(bodyW, 5, tr("-  "+b), "", "L", false)
		pdf.Ln(1)
	}
	pdf.Ln(3)

	// QR + caption
	qrY := pdf.GetY()
	if png, err := qrcode.Encode(p.TourURL, qrcode.Medium, 256); err == nil {
		pdf.RegisterImageOptionsReader("qr", fpdf.ImageOptions{ImageType: "PNG"}, bytes.NewReader(png))
		pdf.ImageOptions("qr", margin, qrY, 30, 30, false, fpdf.ImageOptions{ImageType: "PNG"}, 0, "")
	}
	pdf.SetXY(margin+34, qrY+2)
	ink()
	pdf.SetFont("Helvetica", "", 10)
	pdf.MultiCell(bodyW-34, 5, tr("Point your camera here to open this tour's page, where you will find the link to book it on Viator."), "", "L", false)
	pdf.SetY(qrY + 32)
	pdf.Ln(6)

	// Footer
	muted()
	pdf.SetFont("Helvetica", "", 8)
	pdf.CellFormat(bodyW, 5, "FARHAVEN - tour ideas from Viator. Booking and payment happen on Viator.", "", 1, "L", false, 0, "")
	pdf.CellFormat(bodyW, 5, "Farhaven does not sell tours, take payments or run the trips listed here.", "", 1, "L", false, 0, "")
	pdf.SetFont("Helvetica", "I", 8)
	pdf.CellFormat(bodyW, 5, "Safe travels, and see you out there.", "", 1, "L", false, 0, "")

	if err := pdf.Error(); err != nil {
		return nil, fmt.Errorf("render postcard: %w", err)
	}
	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		return nil, fmt.Errorf("output postcard: %w", err)
	}
	return buf.Bytes(), nil
}

func meta(p Postcard) string {
	if p.Days <= 0 {
		return p.Country
	}
	unit := "days"
	if p.Days == 1 {
		unit = "day"
	}
	return fmt.Sprintf("%s  -  %d %s", p.Country, p.Days, unit)
}

type photo struct {
	data []byte
	typ  string // "JPG" | "PNG"
}

// drawPhotoStrip lays the images out left-to-right at a fixed height, width
// scaled to keep each one's aspect ratio, wrapping to a new row when the
// current one is full. One image gets a taller, centred thumbnail.
func drawPhotoStrip(pdf *fpdf.Fpdf, imgs []photo) {
	const gap = 3.0

	if len(imgs) == 1 {
		info := pdf.RegisterImageOptionsReader("ph0", fpdf.ImageOptions{ImageType: imgs[0].typ}, bytes.NewReader(imgs[0].data))
		ratio := info.Width() / info.Height()
		h := 62.0
		w := h * ratio
		if w > bodyW {
			w = bodyW
			h = w / ratio
		}
		x := margin + (bodyW-w)/2
		y := pdf.GetY()
		pdf.ImageOptions("ph0", x, y, w, h, false, fpdf.ImageOptions{ImageType: imgs[0].typ}, 0, "")
		pdf.SetY(y + h)
		return
	}

	const rowH = 42.0
	x, y := margin, pdf.GetY()
	for i, im := range imgs {
		name := fmt.Sprintf("ph%d", i)
		info := pdf.RegisterImageOptionsReader(name, fpdf.ImageOptions{ImageType: im.typ}, bytes.NewReader(im.data))
		w := rowH * info.Width() / info.Height()
		if w > bodyW {
			w = bodyW
		}
		if x > margin && x+w > margin+bodyW {
			x = margin
			y += rowH + gap
		}
		pdf.ImageOptions(name, x, y, w, rowH, false, fpdf.ImageOptions{ImageType: im.typ}, 0, "")
		x += w + gap
	}
	pdf.SetY(y + rowH)
}

func fetchImages(ctx context.Context, urls []string, max int) []photo {
	out := make([]photo, 0, max)
	for _, u := range urls {
		if len(out) >= max {
			break
		}
		b, typ := fetchImage(ctx, u)
		if b == nil {
			continue
		}
		b, typ = downscale(b, typ, photoMaxEdge)
		out = append(out, photo{b, typ})
	}
	return out
}

// downscale re-encodes an image so its longest side is at most maxEdge,
// keeping aspect. Anything already small enough, or that won't decode, is
// returned untouched.
func downscale(data []byte, typ string, maxEdge int) ([]byte, string) {
	src, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return data, typ
	}
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	longest := w
	if h > w {
		longest = h
	}
	if longest <= maxEdge {
		return data, typ
	}
	scale := float64(maxEdge) / float64(longest)
	nw, nh := int(float64(w)*scale), int(float64(h)*scale)
	dst := image.NewRGBA(image.Rect(0, 0, nw, nh))
	draw.CatmullRom.Scale(dst, dst.Bounds(), src, b, draw.Over, nil)

	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, dst, &jpeg.Options{Quality: 78}); err != nil {
		return data, typ
	}
	return buf.Bytes(), "JPG"
}

// fetchImage returns the bytes plus an fpdf image type ("JPG"/"PNG"), or nil.
func fetchImage(ctx context.Context, url string) ([]byte, string) {
	if url == "" {
		return nil, ""
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, ""
	}
	// The Viator/TripAdvisor CDN 403s a request with no browser signature.
	req.Header.Set("User-Agent", "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0 Safari/537.36")
	resp, err := (&http.Client{Timeout: 8 * time.Second}).Do(req)
	if err != nil {
		return nil, ""
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, ""
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil || len(b) < 128 {
		return nil, ""
	}
	if strings.Contains(resp.Header.Get("Content-Type"), "png") {
		return b, "PNG"
	}
	return b, "JPG"
}
