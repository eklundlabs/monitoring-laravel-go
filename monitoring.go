// Package monitoring sends what a Laravel Go application does to Eklund Labs
// Monitoring: requests, queued jobs, commands, scheduled tasks, queries,
// cache calls, outgoing requests, emails, logs and errors.
//
// Laravel traces all of that itself. This package points the traces at the
// site whose key is in EKLUNDLABS_MONITORING_KEY and adds commands to connect
// an application and test the connection.
package monitoring

import (
	"os"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/web"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

// Version is the version of this package, which Monitoring shows on the
// site's page.
const Version = "0.1.0"

const defaultURL = "https://monitoring.eklundlabs.dev"

// Monitoring is the package. Install it with laravel.Options.Packages.
type Monitoring struct {
	url      string
	key      string
	env      string
	basePath string
}

// New returns the package.
func New() *Monitoring {
	return &Monitoring{}
}

// Register installs the package in an application.
func (m *Monitoring) Register(app *laravel.Registrar) error {
	env, cfg := app.Env(), app.Config()

	m.url = strings.TrimRight(env.String("EKLUNDLABS_MONITORING_URL", defaultURL), "/")
	m.key = env.String("EKLUNDLABS_MONITORING_KEY", "")
	m.env = env.String("EKLUNDLABS_MONITORING_ENV", string(cfg.App.Env))
	m.basePath = cfg.App.BasePath

	app.Commands(&install{m}, &test{m})

	if m.key == "" || !env.Bool("EKLUNDLABS_MONITORING_ENABLED", true) {
		return nil
	}

	// An application that already exports its traces somewhere keeps doing
	// so: Laravel exports to one place.
	if cfg.Tracing.Endpoint == "" {
		cfg.Tracing.Endpoint = m.url + "/ingest/otlp/v1/traces"
		cfg.Tracing.Headers = map[string]string{"Authorization": "Bearer " + m.key}
	}

	describe := func(name, value string) {
		if value == "" {
			return
		}
		if cfg.Tracing.ResourceAttributes == nil {
			cfg.Tracing.ResourceAttributes = map[string]string{}
		}
		if _, set := cfg.Tracing.ResourceAttributes[name]; !set {
			cfg.Tracing.ResourceAttributes[name] = value
		}
	}
	host, _ := os.Hostname()
	describe("eklundlabs.package", sdk())
	// errors are placed by file, named from the application's root
	describe("eklundlabs.root", m.basePath)
	describe("deployment.environment.name", m.env)
	describe("service.version", env.String("EKLUNDLABS_MONITORING_RELEASE", ""))
	describe("host.name", host)

	return nil
}

func sdk() string {
	return "monitoring-laravel-go@" + Version
}

// Identify is middleware that records which user a request came from, so
// Monitoring can show the requests and errors of one user. Append it after
// the middleware that authenticates the user:
//
//	m.Web.Append(auth.Session[models.User]{})
//	m.Web.Append(monitoring.Identify{})
//
// A package's own middleware runs before the application's, where the user
// isn't known yet, which is why the application adds this one itself.
type Identify struct{}

func (Identify) Handle(r *web.Request, next web.Next) *web.Response {
	res := next(r)

	if id := auth.ID(r); id != "" {
		trace.SpanFromContext(r).SetAttributes(attribute.String("enduser.id", id))
	}

	return res
}
