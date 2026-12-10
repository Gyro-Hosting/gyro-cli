package cli

// gyro external-ref get <REF> (API GET /cloud/external-refs/{ref}). IS-20261207-06: a reference with ':' never
// reaches the API on a URL path (HTML 404 from the web server) -> list filter GET /cloud/services?external_ref=.
// "." and ".." are refused before any request.

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"

	"github.com/Gyro-Hosting/gyro-cli/internal/api"
	"github.com/Gyro-Hosting/gyro-cli/internal/i18n"
	"github.com/Gyro-Hosting/gyro-cli/internal/spec"
)

const opFindByExternalRef = "findByExternalRef"

func externalRefViaList(ref string) bool { return strings.Contains(ref, ":") }

func externalRefDot(ref string) bool {
	t := strings.TrimSpace(ref)
	return t == "." || t == ".."
}

func externalRefDotErr() error {
	return &ExitErr{ExitUsage, fmt.Errorf("%s", i18n.S(`external_ref cannot be "." or ".."`, `external_ref "." ya da ".." olamaz`))}
}

type externalRefOut struct {
	ExternalRef string `json:"external_ref"`
	ServiceID   int64  `json:"service_id"`
	Type        string `json:"type"`
	Status      string `json:"status"`
	ProductLine string `json:"product_line"`
}

type externalRefItem struct {
	ID          int64   `json:"id"`
	Type        string  `json:"type"`
	Status      string  `json:"status"`
	ProductLine string  `json:"product_line"`
	ExternalRef *string `json:"external_ref"`
}

func (a *App) externalRefByList(ctx context.Context, c *api.Client, op *spec.Op, ref string) error {
	q := url.Values{}
	q.Set("external_ref", ref)
	q.Set("limit", "1")
	resp, err := c.Do(ctx, api.Request{Method: "GET", Path: "/cloud/services", Query: q})
	if err != nil {
		return err
	}
	items, err := api.Items(resp.Data, "items")
	if err != nil {
		return err
	}
	for _, raw := range items {
		var it externalRefItem
		if json.Unmarshal(raw, &it) != nil || it.ExternalRef == nil || *it.ExternalRef != ref {
			continue
		}
		b, err := json.Marshal(externalRefOut{ref, it.ID, it.Type, it.Status, it.ProductLine})
		if err != nil {
			return err
		}
		return a.printOpResult(op, &api.Response{Status: 200, Data: b, RequestID: resp.RequestID})
	}
	return &api.Error{Status: 404, Code: "external_ref_not_found", Message: "No service with this external_ref.", Method: "GET", Path: "/cloud/services?external_ref=" + url.QueryEscape(ref)}
}
