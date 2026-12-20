# Eklund Labs Monitoring for Laravel Go

Sends what a [Laravel Go](https://laravel.com/go) application does to
[Eklund Labs Monitoring](https://monitoring.eklundlabs.dev): requests, queued
jobs, commands, scheduled tasks, queries, cache calls, outgoing requests,
emails, logs and errors.

Laravel traces all of that itself. This package points the traces at your
site in Monitoring and adds commands to connect the application and test the
connection.

## Install

```sh
go get github.com/eklundlabs/monitoring-laravel-go
```

Add the package in `bootstrap/app.go`:

```go
import monitoring "github.com/eklundlabs/monitoring-laravel-go"

func Options() laravel.Options {
	return laravel.Options{
		Packages: []laravel.Package{monitoring.New()},
		// ...
	}
}
```

Then connect the application with the setup code from the site's page in
Monitoring. The command writes `EKLUNDLABS_MONITORING_KEY` to `.env` and
sends a test ping:

```sh
go run . eklundlabs-monitoring:install elms_...
```

Set the same key where the application is deployed. Without a key the
package does nothing.

## Users

To see which user a request or an error came from, append `Identify` after
the middleware that authenticates the user:

```go
Middleware: func(m *laravel.Middleware, cfg *config.Config) {
	m.Web.Append(auth.Session[models.User]{})
	m.Web.Append(monitoring.Identify{})
},
```

## Configuration

| Variable | Default | |
| --- | --- | --- |
| `EKLUNDLABS_MONITORING_KEY` | | The site's key. |
| `EKLUNDLABS_MONITORING_ENV` | `APP_ENV` | The environment shown in Monitoring. |
| `EKLUNDLABS_MONITORING_RELEASE` | | The release, such as a version or commit. Errors are grouped by it. |
| `EKLUNDLABS_MONITORING_ENABLED` | `true` | Set to `false` to send nothing, in tests for example. |
| `EKLUNDLABS_MONITORING_URL` | `https://monitoring.eklundlabs.dev` | Where Monitoring runs. |

Laravel exports traces to one place. An application that sets
`OTEL_EXPORTER_OTLP_ENDPOINT` or `OTEL_EXPORTER_OTLP_TRACES_ENDPOINT` keeps
exporting there, and nothing reaches Monitoring. Sampling follows
`OTEL_TRACES_SAMPLER`.

## Commands

```sh
go run . eklundlabs-monitoring:install <code>   # connect with a setup code
go run . eklundlabs-monitoring:test             # send a test ping
```

## Requirements

Laravel Go 0.4 or later.
