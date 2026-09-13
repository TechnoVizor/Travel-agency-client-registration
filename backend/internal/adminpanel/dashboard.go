package adminpanel

import (
	"encoding/json"
	"fmt"
	htmltemplate "html/template"

	"github.com/GoAdminGroup/go-admin/context"
	tmpl "github.com/GoAdminGroup/go-admin/template"
	"github.com/GoAdminGroup/go-admin/template/types"
	"github.com/GoAdminGroup/themes/adminlte/components/infobox"
	"gorm.io/gorm"
)

// barChart renders a Chart.js v3 bar chart directly (the Go chartjs wrapper
// has no borderRadius setter), rounded to match the rest of the admin's
// card/button styling.
func barChart(id, color string, labels []string, data []float64) htmltemplate.HTML {
	labelsJSON, _ := json.Marshal(labels)
	dataJSON, _ := json.Marshal(data)
	return htmltemplate.HTML(fmt.Sprintf(`
<canvas id="%s" height="110"></canvas>
<script>
new Chart(document.getElementById('%s'), {
  type: 'bar',
  data: {
    labels: %s,
    datasets: [{
      data: %s,
      backgroundColor: '%s',
      borderRadius: 8,
      borderSkipped: false,
      maxBarThickness: 42
    }]
  },
  options: {
    responsive: true,
    plugins: { legend: { display: false } },
    scales: { y: { beginAtZero: true, ticks: { precision: 0 } } }
  }
});
</script>`, id, id, labelsJSON, dataJSON, color))
}

// NewDashboard builds the admin's custom index page: headline counts plus
// two rounded Chart.js bar charts (tour pricing, inquiries over time).
// Registered via engine.HTML("GET", "/admin/dashboard", adminpanel.NewDashboard(db)).
func NewDashboard(db *gorm.DB) func(ctx *context.Context) (types.Panel, error) {
	return func(ctx *context.Context) (types.Panel, error) {
		var clientCount, tourCount, inquiryCount, subscriberCount int64
		db.Table("clients").Count(&clientCount)
		db.Table("tours").Count(&tourCount)
		db.Table("inquiries").Count(&inquiryCount)
		db.Table("newsletter_subscribers").Count(&subscriberCount)

		components_ := tmpl.Default(ctx)
		col := components_.Col()
		boxSize := types.Size(3, 3, 3).XS(12)

		box1 := infobox.New().SetText("Clients").SetColor("aqua").SetNumber(htmltemplate.HTML(fmt.Sprintf("%d", clientCount))).SetIcon("fa fa-users").GetContent()
		box2 := infobox.New().SetText("Tours").SetColor("green").SetNumber(htmltemplate.HTML(fmt.Sprintf("%d", tourCount))).SetIcon("fa fa-map").GetContent()
		box3 := infobox.New().SetText("Inquiries").SetColor("yellow").SetNumber(htmltemplate.HTML(fmt.Sprintf("%d", inquiryCount))).SetIcon("fa fa-envelope").GetContent()
		box4 := infobox.New().SetText("Newsletter subscribers").SetColor("red").SetNumber(htmltemplate.HTML(fmt.Sprintf("%d", subscriberCount))).SetIcon("fa fa-paper-plane").GetContent()

		infoRow := components_.Row().SetContent(
			col.SetSize(boxSize).SetContent(box1).GetContent() +
				col.SetSize(boxSize).SetContent(box2).GetContent() +
				col.SetSize(boxSize).SetContent(box3).GetContent() +
				col.SetSize(boxSize).SetContent(box4).GetContent(),
		).GetContent()

		type tourRow struct {
			Slug       string
			PriceCents int
		}
		var tours []tourRow
		db.Table("tours").Select("slug, price_cents").Order("price_cents desc").Scan(&tours)
		priceLabels := make([]string, len(tours))
		priceData := make([]float64, len(tours))
		for i, t := range tours {
			priceLabels[i] = t.Slug
			priceData[i] = float64(t.PriceCents) / 100
		}
		priceChart := barChart("tourPrices", "#E34B26", priceLabels, priceData)
		priceBox := components_.Box().WithHeadBorder().SetHeader("Tour price ($)").SetBody(priceChart).GetContent()

		type dayRow struct {
			Day   string
			Count int
		}
		var days []dayRow
		db.Table("inquiries").
			Select("to_char(created_at, 'Mon DD') as day, count(*) as count").
			Where("created_at >= now() - interval '14 days'").
			Group("day, date(created_at)").
			Order("date(created_at)").
			Scan(&days)
		dayLabels := make([]string, len(days))
		dayData := make([]float64, len(days))
		for i, d := range days {
			dayLabels[i] = d.Day
			dayData[i] = float64(d.Count)
		}
		inquiryChart := barChart("inquiriesByDay", "#003447", dayLabels, dayData)
		inquiryBox := components_.Box().WithHeadBorder().SetHeader("Inquiries, last 14 days").SetBody(inquiryChart).GetContent()

		chartRow := components_.Row().SetContent(
			col.SetSize(types.SizeMD(6)).SetContent(priceBox).GetContent() +
				col.SetSize(types.SizeMD(6)).SetContent(inquiryBox).GetContent(),
		).GetContent()

		return types.Panel{
			Content:     infoRow + chartRow,
			Title:       "Dashboard",
			Description: "Overview",
		}, nil
	}
}
