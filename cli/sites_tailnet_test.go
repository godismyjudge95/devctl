package cli

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSitesTailnet_IsRegistered(t *testing.T) {
	assertCmd(t, cmdCheck{name: "sites:tailnet", wantArgs: true})
	assertCmd(t, cmdCheck{name: "sites:tailnet:rm", wantArgs: true})
}

func TestSitesTailnet_PublishesAndRemoves(t *testing.T) {
	var calls []string
	var port any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		route := r.Method + " " + r.URL.Path
		if route == "GET /api/sites" {
			w.Write([]byte(`[{"id":"app-test","domain":"app.test","root_path":"/srv/app"}]`))
			return
		}
		calls = append(calls, route)
		var body map[string]any
		if b, _ := io.ReadAll(r.Body); len(b) > 0 {
			_ = json.Unmarshal(b, &body)
			port = body["port"]
		}
		switch route {
		case "PUT /api/sites/app-test/tailnet":
			w.Write([]byte(`{"id":"app-test","domain":"app.test","tailnet":{"port":8443,"local_port":41000,"url":"https://m.ts.net:8443"}}`))
		case "DELETE /api/sites/app-test/tailnet":
			w.Write([]byte(`{"id":"app-test","domain":"app.test"}`))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	c := &Client{base: srv.URL, http: srv.Client()}

	if err := Find("sites:tailnet").Handler(c, []string{"app.test", "--port=8443"}, true); err != nil {
		t.Fatal(err)
	}
	if port != float64(8443) {
		t.Errorf("port in body = %v, want 8443", port)
	}
	if err := Find("sites:tailnet:rm").Handler(c, []string{"app.test"}, true); err != nil {
		t.Fatal(err)
	}
	want := []string{"PUT /api/sites/app-test/tailnet", "DELETE /api/sites/app-test/tailnet"}
	if len(calls) != 2 || calls[0] != want[0] || calls[1] != want[1] {
		t.Errorf("calls = %v, want %v", calls, want)
	}
	if err := Find("sites:tailnet").Handler(c, nil, true); err == nil {
		t.Error("no domain: want a usage error")
	}
}
