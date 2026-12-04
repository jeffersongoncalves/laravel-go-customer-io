package customerio_test

import (
	"encoding/json"
	"errors"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"

	customerio "github.com/jeffersongoncalves/laravel-go-customer-io"
)

func newApp(t *testing.T) *laraveltest.Client {
	t.Helper()
	return laraveltest.New(t, laravel.Options{Packages: []laravel.Package{customerio.New()}},
		laraveltest.Env(map[string]string{
			"CUSTOMERIO_SITE_ID": "site", "CUSTOMERIO_API_KEY": "key", "CUSTOMERIO_APP_KEY": "app",
		}))
}

func TestTrackAndAppAPIsUseTheirAuth(t *testing.T) {
	client := newApp(t)
	fake := httpclienttest.New(client).Respond("*", httpclienttest.JSON(map[string]any{}))
	cio := customerio.From(client.Context())
	ctx := client.Context()

	if _, err := cio.TrackEvent(ctx, "user 1", "purchased", nil); err != nil {
		t.Fatal(err)
	}
	if _, err := cio.SendEmail(ctx, customerio.Object{"transactional_message_id": 3}); err != nil {
		t.Fatal(err)
	}

	fake.AssertSent(func(req *httpclienttest.Request) bool {
		var body map[string]any
		_ = json.Unmarshal(req.Body, &body)
		_, hasData := body["data"]
		return req.Method == "POST" && req.URL == "https://track.customer.io/api/v1/customers/user%201/events" &&
			req.HasHeader("Authorization", "Basic c2l0ZTprZXk=") && body["name"] == "purchased" && !hasData
	})
	fake.AssertSent(func(req *httpclienttest.Request) bool {
		return req.Method == "POST" && req.URL == "https://api.customer.io/v1/send/email" &&
			req.HasHeader("Authorization", "Bearer app")
	})
}

func TestErrorMessages(t *testing.T) {
	client := newApp(t)
	httpclienttest.New(client).
		Respond("*/campaigns/1", httpclienttest.JSON(map[string]any{"meta": map[string]any{"error": "campaign not found"}}).WithStatus(404)).
		Respond("*/send/email", httpclienttest.JSON(map[string]any{"errors": []any{map[string]any{"message": "to is required"}}}).WithStatus(400)).
		Respond("*/campaigns", httpclienttest.Text("").WithStatus(500))
	cio := customerio.From(client.Context())

	var apiErr *customerio.APIError
	_, err := cio.Campaign(client.Context(), "1")
	if !errors.As(err, &apiErr) || apiErr.Status != 404 || apiErr.Message != "campaign not found" {
		t.Errorf("err = %v", err)
	}
	_, err = cio.SendEmail(client.Context(), customerio.Object{})
	if !errors.As(err, &apiErr) || apiErr.Message != "to is required" {
		t.Errorf("err = %v", err)
	}
	_, err = cio.Campaigns(client.Context())
	if !errors.As(err, &apiErr) || apiErr.Message != "Customer.io API error (HTTP 500)." {
		t.Errorf("err = %v", err)
	}
}
