![Laravel Go PartnerStack](banners/laravel-go-partnerstack.png)

# Laravel Go PartnerStack

[![Release](https://img.shields.io/github/v/release/jeffersongoncalves/laravel-go-partnerstack?style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-partnerstack/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/jeffersongoncalves/laravel-go-partnerstack/tests.yml?branch=main&label=tests&style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-partnerstack/actions/workflows/tests.yml)
[![License](https://img.shields.io/github/license/jeffersongoncalves/laravel-go-partnerstack?style=flat-square)](LICENSE.md)

[PartnerStack](https://partnerstack.com) v2 API client for [Laravel for Go](https://laravel.com/go). It covers:

- partnerships
- customers
- transactions
- deals
- actions
- rewards
- leads
- groups
- webhooks

The client is built on the framework's HTTP client, so `httpclienttest` fakes work in your tests.

Go port of [jeffersongoncalves/laravel-partnerstack](https://github.com/jeffersongoncalves/laravel-partnerstack).

> Laravel for Go is in beta (0.x). This package follows it and may break with it until 1.0.

## Installation

```bash
go get github.com/jeffersongoncalves/laravel-go-partnerstack
```

```go
import partnerstack "github.com/jeffersongoncalves/laravel-go-partnerstack"

laravel.Options{
	Packages: []laravel.Package{partnerstack.New()},
}
```

## Configuration

| Env | Default |
|---|---|
| `PARTNERSTACK_PUBLIC_KEY` | none (basic auth user) |
| `PARTNERSTACK_SECRET_KEY` | none (basic auth password) |
| `PARTNERSTACK_BASE_URL` | `https://api.partnerstack.com/api/v2` |

## Usage

Every collection has the same five calls: `List`, `Find`, `Create`, `Update` and `Delete`. Objects are addressed by their PartnerStack `key`.

```go
func partners(r *web.Request) *web.Response {
	ps := partnerstack.From(r)

	ps.Partnerships().List(r, url.Values{"limit": {"25"}})
	ps.Customers().Create(r, partnerstack.Object{"partner_key": "pk-1", "email": "ada@acme.com"})
	ps.Deals().Update(r, "deal-1", partnerstack.Object{"amount": 1000})
	ps.Deals().Delete(r, "deal-1") // archives the deal
	ps.Webhooks().Find(r, "wh-1")
	// ...
}
```

Not every collection supports every verb. PartnerStack answers an unsupported one with an error. For any other endpoint, use `ps.Get`, `ps.Post`, `ps.Patch` or `ps.Delete`.

`partnerstack.WithConfig(cfg)` builds a client without the package's env reading.

## Errors

Every call returns the decoded JSON (`any`). The PHP package throws `PartnerStackException`. Here you get an error instead:

- `*partnerstack.APIError{Status, Message}` for a non-2xx answer. `Message` is the body's `message` or `error`, else the raw body.
- The HTTP client's own errors for transport failures.

## Testing

```bash
go test ./...
```

## License

The MIT License (MIT). See [LICENSE](LICENSE.md).
