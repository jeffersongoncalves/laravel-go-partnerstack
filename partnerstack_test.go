package partnerstack_test

import (
	"errors"
	"net/url"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"

	partnerstack "github.com/jeffersongoncalves/laravel-go-partnerstack"
)

func newApp(t *testing.T, env map[string]string) *laraveltest.Client {
	t.Helper()
	return laraveltest.New(t, laravel.Options{Packages: []laravel.Package{partnerstack.New()}},
		laraveltest.Env(env))
}

func TestCrudMapsToVerbsAndPaths(t *testing.T) {
	client := newApp(t, map[string]string{"PARTNERSTACK_PUBLIC_KEY": "pk", "PARTNERSTACK_SECRET_KEY": "sk"})
	fake := httpclienttest.New(client).Respond("*", httpclienttest.JSON(map[string]any{"data": map[string]any{}}))
	ps := partnerstack.From(client.Context())
	ctx := client.Context()

	if _, err := ps.Customers().List(ctx, url.Values{"limit": {"5"}}); err != nil {
		t.Fatal(err)
	}
	if _, err := ps.Deals().Update(ctx, "d1", partnerstack.Object{"amount": 10}); err != nil {
		t.Fatal(err)
	}
	if _, err := ps.Deals().Delete(ctx, "d1"); err != nil {
		t.Fatal(err)
	}

	base := "https://api.partnerstack.com/api/v2"
	for _, want := range [][2]string{{"GET", base + "/customers?limit=5"}, {"PATCH", base + "/deals/d1"}, {"DELETE", base + "/deals/d1"}} {
		fake.AssertSent(func(req *httpclienttest.Request) bool {
			return req.Method == want[0] && req.URL == want[1] && req.HasHeader("Authorization", "Basic cGs6c2s=")
		})
	}
	fake.AssertSentCount(3)
}

func TestErrorsCarryTheMessage(t *testing.T) {
	client := newApp(t, map[string]string{"PARTNERSTACK_BASE_URL": "http://ps.test/v2"})
	httpclienttest.New(client).
		Respond("ps.test/v2/partnerships", httpclienttest.JSON(map[string]any{"message": "key is taken"}).WithStatus(422)).
		Respond("ps.test/v2/groups", httpclienttest.Text("upstream down").WithStatus(502))
	ps := partnerstack.From(client.Context())

	var apiErr *partnerstack.APIError
	_, err := ps.Partnerships().Create(client.Context(), partnerstack.Object{})
	if !errors.As(err, &apiErr) || apiErr.Status != 422 || apiErr.Message != "key is taken" {
		t.Errorf("err = %v", err)
	}
	_, err = ps.Groups().List(client.Context(), nil)
	if !errors.As(err, &apiErr) || apiErr.Status != 502 || apiErr.Message != "upstream down" {
		t.Errorf("err = %v", err)
	}
}
