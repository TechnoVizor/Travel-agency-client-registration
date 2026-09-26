// Command admin runs the GoAdmin back-office for the travel agency.
package main

import (
	htmltemplate "html/template"
	"log"
	"os"

	_ "github.com/GoAdminGroup/go-admin/adapter/gin"
	_ "github.com/GoAdminGroup/go-admin/modules/db/drivers/postgres"
	_ "github.com/GoAdminGroup/themes/adminlte"

	"github.com/GoAdminGroup/go-admin/engine"
	"github.com/GoAdminGroup/go-admin/modules/config"
	"github.com/GoAdminGroup/go-admin/modules/language"
	"github.com/GoAdminGroup/go-admin/template"
	"github.com/GoAdminGroup/go-admin/template/chartjs"
	"github.com/gin-gonic/gin"

	"github.com/technovizor/travel-agency/internal/adminpanel"
	appconfig "github.com/technovizor/travel-agency/internal/config"
	"github.com/technovizor/travel-agency/internal/database"
)

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// farhavenCSS restyles the stock AdminLTE dashboard (sidebar, header, cards,
// buttons, forms, tables) with the Rausch/ink palette and rounded corners used
// on the main site. Injected via CustomHeadHtml; the standalone login screen
// is a separately compiled template with no theming hook, so it is untouched.
const farhavenCSS = `<style>
  :root {
    color-scheme: light;
    --rausch: #E34B26;
    --rausch-active: #c23a1a;
    --text: #1a1a1a;
    --text-muted: #595959;
    --canvas: #F4EFEE;
    --hairline: #CDBBB9;
    --hairline-soft: #e3d7d5;
    --surface-soft: #efe6e4;
  }

  body, .content-wrapper, .wrapper { background: var(--canvas) !important; color-scheme: light; }

  /* Header: light, like the main site's nav bar */
  .main-header, .main-header .navbar { background: #fff !important; border-bottom: 1px solid var(--hairline); }
  .main-header .logo { background: #fff !important; color: var(--text) !important; border-bottom: 1px solid var(--hairline); border-right: 1px solid var(--hairline); }
  .main-header .logo:hover { background: var(--surface-soft) !important; }
  .main-header .navbar .sidebar-toggle { color: var(--text) !important; }
  .main-header .navbar .sidebar-toggle:hover { background: var(--surface-soft) !important; color: var(--text) !important; }
  .main-header .navbar .nav > li > a { color: var(--text) !important; }
  .main-header .navbar .nav > li > a:hover,
  .main-header .navbar .nav > li.open > a,
  .main-header .navbar .nav > li.active > a {
    background: var(--surface-soft) !important;
    color: var(--text) !important;
  }
  .main-header .navbar .nav > li > a:hover i,
  .main-header .navbar .nav > li > a i { color: var(--text) !important; }

  /* Avatars: drop the default blue robot art, keep it neutral */
  .user-panel img, .navbar-custom-menu img, .main-header img {
    filter: grayscale(1) brightness(0.85);
  }

  /* Sidebar: light, rausch for the active/hover state */
  .main-sidebar, .left-side, .sidebar { background: #fff !important; border-right: 1px solid var(--hairline); }
  .user-panel .info, .user-panel .info a { color: var(--text) !important; }
  .sidebar-menu > li > a {
    color: var(--text-muted) !important;
    margin: 2px 10px;
    border-radius: 8px !important;
    border-left: none !important;
  }
  .sidebar-menu > li.header { background: #fff !important; color: var(--text-muted) !important; }
  .sidebar-menu > li:hover > a { background: var(--surface-soft) !important; color: var(--text) !important; }
  .sidebar-menu > li.active > a,
  .sidebar-menu > li.active > a:hover {
    background: var(--rausch) !important;
    color: #fff !important;
    border-radius: 8px !important;
  }
  .sidebar-menu > li.treeview.active > a { background: var(--surface-soft) !important; color: var(--text) !important; }
  .sidebar-menu .treeview-menu { background: #fff !important; }
  .sidebar-menu .treeview-menu > li > a { color: var(--text-muted) !important; border-radius: 8px; margin: 2px 10px 2px 20px; }
  .sidebar-menu .treeview-menu > li.active > a, .sidebar-menu .treeview-menu > li > a:hover {
    background: var(--rausch) !important; color: #fff !important;
  }

  /* Cards */
  .box {
    background: #fff !important;
    border: 1px solid var(--hairline) !important;
    border-radius: 14px !important;
    box-shadow: 0 2px 6px rgba(0,0,0,.04), 0 4px 8px rgba(0,0,0,.06) !important;
    overflow: hidden;
  }
  .box-header { border-bottom: 1px solid var(--hairline-soft) !important; }
  .box.box-primary, .box.box-solid.box-primary { border-color: var(--rausch) !important; }
  .box.box-solid.box-primary > .box-header { background: var(--rausch) !important; color: #fff !important; }
  .box-header.with-border { border-top-left-radius: 14px; border-top-right-radius: 14px; }

  /* Buttons */
  .btn { border-radius: 8px !important; }
  .btn-primary { background: var(--rausch) !important; border-color: var(--rausch) !important; }
  .btn-primary:hover, .btn-primary:focus, .btn-primary:active { background: var(--rausch-active) !important; border-color: var(--rausch-active) !important; }

  /* Forms */
  .form-control { border: 1px solid var(--hairline) !important; border-radius: 8px !important; box-shadow: none !important; color: var(--text) !important; }
  .form-control:focus { border-color: var(--text) !important; box-shadow: none !important; }

  /* Dropdown menus + native selects: force light regardless of OS/browser dark mode */
  select, .dropdown-menu { color-scheme: light; background: #fff !important; color: var(--text) !important; }
  .dropdown-menu > li > a { color: var(--text) !important; }
  .dropdown-menu > li > a:hover { background: var(--surface-soft) !important; color: var(--text) !important; }
  .dropdown-menu .user-header, .dropdown-menu .user-footer, .dropdown-menu .user-body {
    background: #fff !important; color: var(--text) !important; border-bottom: 1px solid var(--hairline-soft);
  }
  .dropdown-menu .user-header p, .dropdown-menu .user-header small { color: var(--text-muted) !important; }

  /* Links */
  a { color: var(--text); }
  a:hover { color: var(--rausch); }

  /* Badges, labels, pagination */
  .label-primary, .badge { background: var(--rausch) !important; border-radius: 9999px !important; }
  .pagination > li > a, .pagination > li > span { border-radius: 8px !important; margin: 0 2px; border-color: var(--hairline) !important; color: var(--text) !important; }
  .pagination > .active > a, .pagination > .active > span { background: var(--rausch) !important; border-color: var(--rausch) !important; color: #fff !important; }

  /* Tables */
  .table > thead > tr > th { background: var(--surface-soft) !important; color: var(--text) !important; border-bottom: 1px solid var(--hairline) !important; }
  .table-hover > tbody > tr:hover { background: var(--surface-soft) !important; }

  .content-header h1, .content-header > .breadcrumb { color: var(--text); }
</style>`

func main() {
	gin.SetMode(gin.ReleaseMode)
	r := gin.Default()
	eng := engine.Default()

	cfg := config.Config{
		Databases: config.DatabaseList{
			"default": {
				Host:         env("PGHOST", "localhost"),
				Port:         env("PGPORT", "5432"),
				User:         env("PGUSER", "travel"),
				Pwd:          env("PGPASSWORD", "travel"),
				Name:         env("PGDATABASE", "travel_agency"),
				MaxIdleConns: 5,
				MaxOpenConns: 10,
				Driver:       config.DriverPostgresql,
			},
		},
		UrlPrefix: "admin",
		Store: config.Store{
			Path:   "./uploads",
			Prefix: "uploads",
		},
		Language:       language.EN,
		IndexUrl:       "/dashboard",
		Debug:          false,
		Title:          "Farhaven Admin",
		Logo:           htmltemplate.HTML(`<b>Farhaven</b>`),
		MiniLogo:       htmltemplate.HTML(`<b>F</b>`),
		CustomHeadHtml: htmltemplate.HTML(farhavenCSS),
	}

	template.AddComp(chartjs.NewChart())

	// GoAdmin never mounts a route at the bare prefix ("/admin") — IndexUrl only
	// controls the post-login redirect target. Add it ourselves so the plain
	// link works too.
	r.GET("/admin", func(c *gin.Context) {
		c.Redirect(302, "/admin/dashboard")
	})

	if err := eng.AddConfig(&cfg).
		AddGenerators(adminpanel.Generators).
		Use(r); err != nil {
		log.Fatalf("admin engine: %v", err)
	}

	// Serves uploads made through the image-picker fields (photo_url on
	// tours/experiences/journal_posts). Must live outside the "admin" group —
	// Store.Prefix builds URLs like "/uploads/xxx.jpg", not "/admin/uploads/...".
	if err := os.MkdirAll("./uploads", 0o755); err != nil {
		log.Fatalf("create uploads dir: %v", err)
	}
	r.Static("/uploads", "./uploads")

	appDB, err := database.Open(appconfig.Load().DatabaseURL)
	if err != nil {
		log.Fatalf("dashboard db connection: %v", err)
	}
	adminpanel.RotateDefaultAdminPassword(appDB)
	eng.HTML("GET", "/admin/dashboard", adminpanel.NewDashboard(appDB))

	port := env("ADMIN_PORT", "9033")
	log.Printf("Admin listening on :%s/admin", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("admin server: %v", err)
	}
}
