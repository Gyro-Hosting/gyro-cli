package cli

// GORUNUR test c1 (Mimar, IS-20261207-06). Bu dosyayi DEGISTIRME.

import (
	"net/http"
	"strings"
	"testing"
)

func TestExternalRefColonList(t *testing.T) {
	setup(t)
	m, srv := newMock(t)
	m.routes["GET /cloud/services"] = func(w http.ResponseWriter, r *http.Request, b map[string]any) {
		j(w, 200, map[string]any{"data": map[string]any{"items": []any{map[string]any{"id": 17001, "type": "server", "status": "active", "product_line": "cloud_server", "external_ref": "crm:1"}}}})
	}
	r := run(t, srv, map[string]string{"GYRO_LANG": "en"}, "", false, "external-ref", "get", "crm:1", "-o", "json")
	if r.code != 0 || !strings.Contains(r.out, `"service_id": 17001`) {
		t.Fatalf("code %d out %s err %s", r.code, r.out, r.err)
	}
	if c := m.find("GET", "/cloud/services"); c == nil || !strings.Contains(c.Query, "external_ref=crm%3A1") {
		t.Fatalf("liste suzgeci cagrilmadi")
	}
}

func TestExternalRefDotRefused(t *testing.T) {
	setup(t)
	m, srv := newMock(t)
	r := run(t, srv, map[string]string{"GYRO_LANG": "en"}, "", false, "external-ref", "get", ".")
	if r.code != ExitUsage || len(m.calls) != 0 {
		t.Fatalf("code %d calls %d err %s", r.code, len(m.calls), r.err)
	}
}
