// Package customerio is a Customer.io client for Laravel for Go: the Track API (identify,
// delete, events) and the App API (customer attributes, campaigns, transactional email).
package customerio

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/httpclient"
)

// Object is a JSON object.
type Object = map[string]any

// Config holds the package settings, read from CUSTOMERIO_* env vars.
type Config struct {
	SiteID   string // CUSTOMERIO_SITE_ID, Track API basic auth user
	APIKey   string // CUSTOMERIO_API_KEY, Track API basic auth password
	AppKey   string // CUSTOMERIO_APP_KEY, App API bearer token
	TrackURL string // CUSTOMERIO_TRACK_URL, default https://track.customer.io/api/v1
	AppURL   string // CUSTOMERIO_APP_URL, default https://api.customer.io/v1
}

// DefaultConfig is the config without env vars.
func DefaultConfig() Config {
	return Config{
		TrackURL: "https://track.customer.io/api/v1",
		AppURL:   "https://api.customer.io/v1",
	}
}

// API selects which Customer.io API a raw call goes to.
type API int

const (
	Track API = iota // track.customer.io, basic auth
	App              // api.customer.io, bearer token
)

// APIError is a non-2xx answer: meta.error, else errors[0].message, else a generic text.
// Body holds the decoded error body.
type APIError struct {
	Status  int
	Message string
	Body    any
}

func (e *APIError) Error() string {
	return fmt.Sprintf("customer.io API error (%d): %s", e.Status, e.Message)
}

// CustomerIo is the package and the client.
type CustomerIo struct {
	configure []func(cfg *Config)
	config    Config
}

// New returns the package. Configure functions run after the env is read.
func New(configure ...func(cfg *Config)) *CustomerIo {
	return &CustomerIo{configure: configure}
}

// WithConfig returns a client for cfg, without the package's env reading.
func WithConfig(cfg Config) *CustomerIo {
	return &CustomerIo{config: cfg}
}

// Register reads CUSTOMERIO_* and installs the client.
func (c *CustomerIo) Register(app *laravel.Registrar) error {
	env := app.Env()
	cfg := DefaultConfig()
	cfg.SiteID = env.String("CUSTOMERIO_SITE_ID", "")
	cfg.APIKey = env.String("CUSTOMERIO_API_KEY", "")
	cfg.AppKey = env.String("CUSTOMERIO_APP_KEY", "")
	cfg.TrackURL = env.String("CUSTOMERIO_TRACK_URL", cfg.TrackURL)
	cfg.AppURL = env.String("CUSTOMERIO_APP_URL", cfg.AppURL)
	for _, configure := range c.configure {
		configure(&cfg)
	}
	c.config = cfg
	app.Services(c)
	return nil
}

// From returns the CustomerIo installed on ctx's application.
func From(ctx context.Context) *CustomerIo {
	return laravel.ServicesOf[*CustomerIo](ctx)
}

func errorMessage(body any, status int) string {
	if object, ok := body.(Object); ok {
		if meta, ok := object["meta"].(Object); ok {
			if text, ok := meta["error"].(string); ok {
				return text
			}
		}
		if errs, ok := object["errors"].([]any); ok && len(errs) > 0 {
			if first, ok := errs[0].(Object); ok {
				if text, ok := first["message"].(string); ok {
					return text
				}
			}
		}
	}
	return fmt.Sprintf("Customer.io API error (HTTP %d).", status)
}

// Call sends a request to one of the two APIs and decodes the JSON answer.
func (c *CustomerIo) Call(ctx context.Context, api API, method, path string, body any) (any, error) {
	var client *httpclient.Client
	if api == Track {
		client = httpclient.BaseURL(strings.TrimRight(c.config.TrackURL, "/")).
			BasicAuth(c.config.SiteID, c.config.APIKey)
	} else {
		client = httpclient.BaseURL(strings.TrimRight(c.config.AppURL, "/")).
			Token(c.config.AppKey)
	}
	client = client.AcceptJSON()
	if body != nil {
		client = client.JSON(body)
	}
	res, err := client.Send(ctx, method, path)
	if err != nil {
		return nil, err
	}
	var decoded any
	_ = json.Unmarshal(res.Body, &decoded)
	if res.Failed() {
		return nil, &APIError{Status: res.Status, Message: errorMessage(decoded, res.Status), Body: decoded}
	}
	if decoded == nil {
		decoded = Object{}
	}
	return decoded, nil
}

func customer(id string, rest string) string {
	return "/customers/" + url.PathEscape(id) + rest
}

// Identify creates or updates a customer (Track API).
func (c *CustomerIo) Identify(ctx context.Context, customerID string, attributes Object) (any, error) {
	if attributes == nil {
		attributes = Object{}
	}
	return c.Call(ctx, Track, "PUT", customer(customerID, ""), attributes)
}

// Customer gets a customer's attributes (App API).
func (c *CustomerIo) Customer(ctx context.Context, customerID string) (any, error) {
	return c.Call(ctx, App, "GET", customer(customerID, "/attributes"), nil)
}

// DeleteCustomer deletes a customer (Track API).
func (c *CustomerIo) DeleteCustomer(ctx context.Context, customerID string) (any, error) {
	return c.Call(ctx, Track, "DELETE", customer(customerID, ""), nil)
}

// TrackEvent records an event for a customer (Track API); empty data is left out.
func (c *CustomerIo) TrackEvent(ctx context.Context, customerID, name string, data Object) (any, error) {
	body := Object{"name": name}
	if len(data) > 0 {
		body["data"] = data
	}
	return c.Call(ctx, Track, "POST", customer(customerID, "/events"), body)
}

// Campaigns lists campaigns (App API).
func (c *CustomerIo) Campaigns(ctx context.Context) (any, error) {
	return c.Call(ctx, App, "GET", "/campaigns", nil)
}

// Campaign gets one campaign (App API).
func (c *CustomerIo) Campaign(ctx context.Context, id string) (any, error) {
	return c.Call(ctx, App, "GET", "/campaigns/"+url.PathEscape(id), nil)
}

// CampaignMetrics gets a campaign's metrics (App API).
func (c *CustomerIo) CampaignMetrics(ctx context.Context, id string) (any, error) {
	return c.Call(ctx, App, "GET", "/campaigns/"+url.PathEscape(id)+"/metrics", nil)
}

// TriggerCampaign triggers an API-triggered broadcast (App API).
func (c *CustomerIo) TriggerCampaign(ctx context.Context, id string, payload Object) (any, error) {
	return c.Call(ctx, App, "POST", "/campaigns/"+url.PathEscape(id)+"/triggers", payload)
}

// SendEmail sends a transactional email (App API).
func (c *CustomerIo) SendEmail(ctx context.Context, payload Object) (any, error) {
	return c.Call(ctx, App, "POST", "/send/email", payload)
}
