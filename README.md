![Laravel Go Customer.io](banners/laravel-go-customer-io.png)

# Laravel Go Customer.io

[![Release](https://img.shields.io/github/v/release/jeffersongoncalves/laravel-go-customer-io?style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-customer-io/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/jeffersongoncalves/laravel-go-customer-io/tests.yml?branch=main&label=tests&style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-customer-io/actions/workflows/tests.yml)
[![License](https://img.shields.io/github/license/jeffersongoncalves/laravel-go-customer-io?style=flat-square)](LICENSE.md)

[Customer.io](https://customer.io) client for [Laravel for Go](https://laravel.com/go). It covers both Customer.io APIs:

- **Track API:** identify customers, delete customers and track events.
- **App API:** read customer attributes, list campaigns, read campaign metrics, trigger campaigns and send transactional email.

The client is built on the framework's HTTP client, so `httpclienttest` fakes work in your tests.

Go port of [jeffersongoncalves/laravel-customer-io](https://github.com/jeffersongoncalves/laravel-customer-io).

> Laravel for Go is in beta (0.x). This package follows it and may break with it until 1.0.

## Installation

```bash
go get github.com/jeffersongoncalves/laravel-go-customer-io
```

```go
import customerio "github.com/jeffersongoncalves/laravel-go-customer-io"

laravel.Options{
	Packages: []laravel.Package{customerio.New()},
}
```

## Configuration

| Env | Default |
|---|---|
| `CUSTOMERIO_SITE_ID` | none (Track API basic auth user) |
| `CUSTOMERIO_API_KEY` | none (Track API basic auth password) |
| `CUSTOMERIO_APP_KEY` | none (App API bearer token) |
| `CUSTOMERIO_TRACK_URL` | `https://track.customer.io/api/v1` |
| `CUSTOMERIO_APP_URL` | `https://api.customer.io/v1` |

For the EU region, set `CUSTOMERIO_TRACK_URL` to `https://track-eu.customer.io/api/v1` and `CUSTOMERIO_APP_URL` to `https://api-eu.customer.io/v1`.

## Usage

```go
func signup(r *web.Request) *web.Response {
	cio := customerio.From(r)

	cio.Identify(r, "42", customerio.Object{"email": "ada@acme.com", "plan": "pro"})
	cio.TrackEvent(r, "42", "purchased", customerio.Object{"total": 49})
	cio.Customer(r, "42")
	cio.DeleteCustomer(r, "42")

	cio.Campaigns(r)
	cio.CampaignMetrics(r, "7")
	cio.TriggerCampaign(r, "7", customerio.Object{"emails": []string{"ada@acme.com"}})
	cio.SendEmail(r, customerio.Object{"transactional_message_id": 3, "to": "ada@acme.com"})
	// ...
}
```

To reach any other endpoint, use `cio.Call(ctx, customerio.Track or customerio.App, method, path, body)`. To build a client without the package's env reading, use `customerio.WithConfig(cfg)`.

## Errors

Every call returns the decoded JSON (`any`). Where the PHP package throws `CustomerIoException`, this package returns an error:

- **Non-2xx answer:** `*customerio.APIError{Status, Message, Body}`. `Message` is `meta.error`, else `errors[0].message`, else a generic text. `Body` is the decoded error body.
- **Transport failure:** the HTTP client's own error.

## Testing

```bash
go test ./...
```

## License

The MIT License (MIT). See [LICENSE](LICENSE.md).
