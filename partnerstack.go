// Package partnerstack is a PartnerStack v2 API client for Laravel for Go: partnerships,
// customers, transactions, deals, actions, rewards, leads, groups and webhooks.
package partnerstack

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

// Config holds the package settings, read from PARTNERSTACK_* env vars.
type Config struct {
	PublicKey string // PARTNERSTACK_PUBLIC_KEY, basic auth user
	SecretKey string // PARTNERSTACK_SECRET_KEY, basic auth password
	BaseURL   string // PARTNERSTACK_BASE_URL, default https://api.partnerstack.com/api/v2
}

// DefaultConfig is the config without env vars.
func DefaultConfig() Config {
	return Config{BaseURL: "https://api.partnerstack.com/api/v2"}
}

// APIError is a non-2xx answer: the body's message or error, else the body.
type APIError struct {
	Status  int
	Message string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("partnerstack API error (%d): %s", e.Status, e.Message)
}

// PartnerStack is the package and the client.
type PartnerStack struct {
	configure []func(cfg *Config)
	config    Config
}

// New returns the package. Configure functions run after the env is read.
func New(configure ...func(cfg *Config)) *PartnerStack {
	return &PartnerStack{configure: configure}
}

// WithConfig returns a client for cfg, without the package's env reading.
func WithConfig(cfg Config) *PartnerStack {
	return &PartnerStack{config: cfg}
}

// Register reads PARTNERSTACK_* and installs the client.
func (p *PartnerStack) Register(app *laravel.Registrar) error {
	env := app.Env()
	cfg := DefaultConfig()
	cfg.PublicKey = env.String("PARTNERSTACK_PUBLIC_KEY", "")
	cfg.SecretKey = env.String("PARTNERSTACK_SECRET_KEY", "")
	cfg.BaseURL = env.String("PARTNERSTACK_BASE_URL", cfg.BaseURL)
	for _, configure := range p.configure {
		configure(&cfg)
	}
	p.config = cfg
	app.Services(p)
	return nil
}

// From returns the PartnerStack installed on ctx's application.
func From(ctx context.Context) *PartnerStack {
	return laravel.ServicesOf[*PartnerStack](ctx)
}

func (p *PartnerStack) call(ctx context.Context, method, uri string, query url.Values, body any) (any, error) {
	client := httpclient.BaseURL(strings.TrimRight(p.config.BaseURL, "/")).
		BasicAuth(p.config.PublicKey, p.config.SecretKey).
		AcceptJSON()
	if len(query) > 0 {
		client = client.Query(query)
	}
	if body != nil {
		client = client.JSON(body)
	}
	res, err := client.Send(ctx, method, uri)
	if err != nil {
		return nil, err
	}
	var decoded any
	_ = json.Unmarshal(res.Body, &decoded)
	if res.Failed() {
		message := string(res.Body)
		if object, ok := decoded.(Object); ok {
			for _, key := range []string{"message", "error"} {
				if text, ok := object[key].(string); ok {
					message = text
					break
				}
			}
		}
		return nil, &APIError{Status: res.Status, Message: message}
	}
	if decoded == nil {
		decoded = Object{}
	}
	return decoded, nil
}

// Get sends a GET with query parameters.
func (p *PartnerStack) Get(ctx context.Context, uri string, query url.Values) (any, error) {
	return p.call(ctx, "GET", uri, query, nil)
}

// Post sends a POST with a JSON body.
func (p *PartnerStack) Post(ctx context.Context, uri string, body any) (any, error) {
	return p.call(ctx, "POST", uri, nil, body)
}

// Patch sends a PATCH with a JSON body.
func (p *PartnerStack) Patch(ctx context.Context, uri string, body any) (any, error) {
	return p.call(ctx, "PATCH", uri, nil, body)
}

// Delete sends a DELETE.
func (p *PartnerStack) Delete(ctx context.Context, uri string) (any, error) {
	return p.call(ctx, "DELETE", uri, nil, nil)
}

// Resource is CRUD on one PartnerStack collection, addressed by object key. Not every
// collection supports every verb; PartnerStack answers those with an error.
type Resource struct {
	client *PartnerStack
	path   string
}

func (p *PartnerStack) resource(path string) Resource { return Resource{p, path} }

// Partnerships is /partnerships.
func (p *PartnerStack) Partnerships() Resource { return p.resource("/partnerships") }

// Customers is /customers.
func (p *PartnerStack) Customers() Resource { return p.resource("/customers") }

// Transactions is /transactions.
func (p *PartnerStack) Transactions() Resource { return p.resource("/transactions") }

// Deals is /deals; Delete archives the deal.
func (p *PartnerStack) Deals() Resource { return p.resource("/deals") }

// Actions is /actions.
func (p *PartnerStack) Actions() Resource { return p.resource("/actions") }

// Rewards is /rewards.
func (p *PartnerStack) Rewards() Resource { return p.resource("/rewards") }

// Leads is /leads.
func (p *PartnerStack) Leads() Resource { return p.resource("/leads") }

// Groups is /groups.
func (p *PartnerStack) Groups() Resource { return p.resource("/groups") }

// Webhooks is /webhooks.
func (p *PartnerStack) Webhooks() Resource { return p.resource("/webhooks") }

func (r Resource) item(key string) string { return r.path + "/" + url.PathEscape(key) }

// List gets the collection.
func (r Resource) List(ctx context.Context, query url.Values) (any, error) {
	return r.client.Get(ctx, r.path, query)
}

// Find gets one object by key.
func (r Resource) Find(ctx context.Context, key string) (any, error) {
	return r.client.Get(ctx, r.item(key), nil)
}

// Create posts a new object.
func (r Resource) Create(ctx context.Context, data Object) (any, error) {
	return r.client.Post(ctx, r.path, data)
}

// Update patches one object by key.
func (r Resource) Update(ctx context.Context, key string, data Object) (any, error) {
	return r.client.Patch(ctx, r.item(key), data)
}

// Delete deletes one object by key.
func (r Resource) Delete(ctx context.Context, key string) (any, error) {
	return r.client.Delete(ctx, r.item(key))
}
