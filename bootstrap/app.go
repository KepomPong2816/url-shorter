package bootstrap

import (
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/mysql"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/jobs"
	"app/listeners"
	"app/mails"
	appmw "app/middleware"
	"app/models"
	"app/resources"
	"app/routes"
	"app/services"
)

func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			Web:       routes.Web,
			API:       routes.API,
			APIPrefix: "/api/v1",
			Channels:  routes.Channels,
			Health:    "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			m.Web.Append(auth.Session[models.User]{})
			m.Web.Append(appmw.TrackVisit{})

			m.Web.Append(inertia.Middleware{
				Share:          share,
				ErrorPage:      "Error",
				EncryptHistory: true,
			})
		},
		Views: resources.Views,

		Drivers:    []db.Driver{mysql.Driver, sqlite.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,

		Commands:  commands.All,
		Schedule:  commands.Schedule,
		Listeners: listeners.All,
		Jobs:      jobs.All,

		Register: func(app *laravel.Registrar) error {
			app.Mailer("mailtrap", &mails.Mailtrap{
				Token:     app.Env().String("MAILTRAP_API_TOKEN", ""),
				Sandbox:   app.Env().Bool("MAILTRAP_USE_SANDBOX", false),
				SandboxID: int64(app.Env().Int("MAILTRAP_SANDBOX_ID", 0)),
				Category:  app.Env().String("MAILTRAP_CATEGORY", "email_verification"),
			})

			return nil
		},

		Services: laravel.BuildServices(services.New),
	}
}

func share(r *web.Request) (inertia.Props, error) {
	cfg := config.From(r)

	return inertia.Props{
		"name":   cfg.App.Name,
		"appUrl": strings.TrimRight(cfg.App.URL, "/"),
		"status": r.Session().Get("status"),
		"auth": map[string]any{
			"user": models.CurrentUser(r),
		},
	}, nil
}
