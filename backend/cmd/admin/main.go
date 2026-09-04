// Command admin runs the GoAdmin back-office for the travel agency.
package main

import (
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
)

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func main() {
	gin.SetMode(gin.ReleaseMode)
	r := gin.Default()
	eng := engine.Default()

	cfg := config.Config{
		Databases: config.DatabaseList{
			"default": {
				Host:        env("PGHOST", "localhost"),
				Port:        env("PGPORT", "5432"),
				User:        env("PGUSER", "travel"),
				Pwd:         env("PGPASSWORD", "travel"),
				Name:        env("PGDATABASE", "travel_agency"),
				MaxIdleConn: 5,
				MaxOpenConn: 10,
				Driver:      config.DriverPostgresql,
			},
		},
		UrlPrefix: "admin",
		Store: config.Store{
			Path:   "./uploads",
			Prefix: "uploads",
		},
		Language: language.EN,
		IndexUrl: "/",
		Debug:    false,
		Title:    "Farhaven Admin",
	}

	template.AddComp(chartjs.NewChart())

	if err := eng.AddConfig(&cfg).
		AddGenerators(adminpanel.Generators).
		Use(r); err != nil {
		log.Fatalf("admin engine: %v", err)
	}

	port := env("ADMIN_PORT", "9033")
	log.Printf("Admin listening on :%s/admin", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("admin server: %v", err)
	}
}
