package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"sort"
	"strings"
	"testing"
)

func TestHealthAndDemo(t *testing.T) {
	h := handler()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"agente":"ara1060"`) ||
		!strings.Contains(rec.Body.String(), "10600") {
		t.Fatalf("health: %d %s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	var demo struct {
		Result MonitorResult `json:"result"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &demo); err != nil || len(demo.Result.Corridors) != 6 {
		t.Fatalf("demo: %v corridors=%d", err, len(demo.Result.Corridors))
	}
}

func TestMonitorEndpoint(t *testing.T) {
	h := handler()
	body := `{"corridors":[{"name":"Rua A","mode":"bus","speed_kmh":12,"target_kmh":30,"buses_per_hour":20,"bike_count":100,"incidents":0}]}`
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("POST", "/api/monitor", strings.NewReader(body)))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"status":"alert"`) {
		t.Fatalf("monitor: %d %s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("POST", "/api/monitor", strings.NewReader("{bad")))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("bad json must be 400, got %d", rec.Code)
	}
}

func TestPageTrilingualEqualKeys(t *testing.T) {
	for _, frag := range []string{`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`, "localStorage", "ara1060-lang"} {
		if !strings.Contains(paginaHTML, frag) {
			t.Errorf("page missing %s", frag)
		}
	}
	start := strings.Index(paginaHTML, "/*I18N_START*/") + len("/*I18N_START*/")
	end := strings.Index(paginaHTML, "/*I18N_END*/")
	var dicts map[string]map[string]string
	if err := json.Unmarshal([]byte(paginaHTML[start:end]), &dicts); err != nil {
		t.Fatal(err)
	}
	keys := func(lang string) []string {
		var ks []string
		for k := range dicts[lang] {
			ks = append(ks, k)
		}
		sort.Strings(ks)
		return ks
	}
	en, pt, es := keys("en"), keys("pt"), keys("es")
	if len(en) < 15 || strings.Join(en, ",") != strings.Join(pt, ",") || strings.Join(en, ",") != strings.Join(es, ",") {
		t.Fatalf("i18n keys differ: en=%v pt=%v es=%v", en, pt, es)
	}
}

func TestReadmesCrossLink(t *testing.T) {
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		data, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("missing %s", f)
		}
		s := string(data)
		if !strings.Contains(s, "README.pt-BR.md") || !strings.Contains(s, "README.es.md") ||
			!strings.Contains(s, "assets/demo.gif") {
			t.Errorf("%s must cross-link READMEs and show demo.gif", f)
		}
	}
}
