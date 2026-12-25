//go:build integration

package httpserver

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/orpheus-agents/orpheus-space/internal/api"
	"github.com/orpheus-agents/orpheus-space/internal/config"
	"github.com/orpheus-agents/orpheus-space/internal/core"
	"github.com/orpheus-agents/orpheus-space/internal/schedule"
	"github.com/orpheus-agents/orpheus-space/internal/store"
	"github.com/orpheus-agents/orpheus-space/internal/testutil"
)

func TestCatalogProxyAndSelectionContract(t *testing.T) {
	calls, status := 0, 200
	empty := true
	templateHarness := "codex"
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if r.Header.Get("Authorization") != "Bearer service-key" || r.Header.Get("Cookie") != "" {
			t.Error("upstream credentials or cookies are incorrect")
		}
		if r.URL.Query().Get("cursor") == "expired" {
			w.WriteHeader(422)
			_, _ = w.Write([]byte(`{"error":{"code":"invalid_cursor","message":"private upstream details","details":[{"path":["query","cursor"],"code":"invalid_value"},{"path":["query","private"],"code":"invalid_value"}]}}`))
			return
		}
		w.WriteHeader(status)
		if status != 200 {
			_, _ = w.Write([]byte(`{"error":{"code":"unauthorized","message":"private upstream details"}}`))
			return
		}
		switch r.URL.Path {
		case "/api/v1/profiles":
			_, _ = w.Write([]byte(`{"items":[{"id":"00000000-0000-0000-0000-000000000001","name":"default","description":"Default profile","harness":"codex","model":"gpt-test","codex":{},"instructions":"Be concise","account_id":"00000000-0000-0000-0000-000000000002","account_name":"Account","account_active":true,"active":true,"available":true}],"next_cursor":null,"prev_cursor":null}`))
		case "/api/v1/templates":
			_, _ = w.Write([]byte(`{"items":[{"id":"00000000-0000-0000-0000-000000000001","name":"sandbox","template_name":"sandbox","harnesses":["` + templateHarness + `"],"tag":null,"description":null,"active":true}],"next_cursor":null,"prev_cursor":null}`))
		case "/api/v1/services":
			if !empty && r.URL.Query().Get("cursor") == "page" && r.URL.Query().Encode() != "code=a&code=b&cursor=page&limit=1" {
				t.Error(r.URL.RawQuery)
			}
			if empty {
				_, _ = w.Write([]byte(`{"items":[],"next_cursor":null,"prev_cursor":null}`))
				return
			}
			_, _ = w.Write([]byte(`{"items":[{"id":"00000000-0000-0000-0000-000000000003","delivery":"broker","broker":{"auth":"bearer"},"code":"gitlab-registry","name":"GitLab Registry","description":"Pull images","env_names":["GITLAB_REGISTRY_TOKEN"]}],"next_cursor":"more","prev_cursor":null}`))
		default:
			t.Error("unexpected upstream path", r.URL.Path)
		}
	}))
	defer upstream.Close()
	c, err := core.New(upstream.URL, "service-key")
	if err != nil {
		t.Fatal(err)
	}
	cfg := config.Config{Auth: config.BrowserAuth{Mode: "api_only"}, PublicAPIKeys: []string{"user-key"}, MaxRequestBytes: 4096}
	s := &Server{Config: cfg, Core: c, Store: &store.Store{Pool: testutil.Database(t), DefaultProfile: "default", DefaultTemplate: "sandbox", Catalog: c}}
	h, err := Handler(s)
	if err != nil {
		t.Fatal(err)
	}
	headers := map[string]string{"Authorization": "Bearer user-key", "Cookie": "unrelated=private-browser-value"}
	request(t, h, "GET", "/api/v1/profiles", "", nil, 401)
	request(t, h, "GET", "/api/v1/services", "", nil, 401)
	if calls != 0 {
		t.Fatal("unauthorized request reached upstream")
	}
	raw := request(t, h, "GET", "/api/v1/profiles", "", headers, 200)
	var profiles api.Profiles
	if err = json.Unmarshal(raw.Body.Bytes(), &profiles); err != nil || len(profiles.Items) != 1 || !profiles.Items[0].IsDefault || !profiles.Items[0].Description.IsSpecified() || profiles.Items[0].Description.IsNull() || profiles.Items[0].Instructions != "Be concise" {
		t.Fatal(profiles, err)
	}
	raw = request(t, h, "GET", "/api/v1/templates", "", headers, 200)
	var templates api.Templates
	if err = json.Unmarshal(raw.Body.Bytes(), &templates); err != nil || !templates.Items[0].IsDefault || !templates.Items[0].Description.IsNull() {
		t.Fatal(templates, err)
	}
	raw = request(t, h, "GET", "/api/v1/services", "", headers, 200)
	if strings.TrimSpace(raw.Body.String()) != `{"items":[],"next_cursor":null,"prev_cursor":null}` {
		t.Fatal(raw.Body.String())
	}
	empty = false
	for _, q := range []string{"?search=+", "?limit=201", "?code=a&search=b", "?search=x&search=y"} {
		request(t, h, "GET", "/api/v1/services"+q, "", headers, 422)
	}
	bad := request(t, h, "GET", "/api/v1/services?cursor=expired", "", headers, 422)
	if body := bad.Body.String(); !strings.Contains(body, "invalid_cursor") || !strings.Contains(body, `["query","cursor"]`) || strings.Contains(body, "private") {
		t.Fatal(body)
	}
	page := request(t, h, "GET", "/api/v1/services?code=a&code=b&cursor=page&limit=1", "", headers, 200)
	if !strings.Contains(page.Body.String(), `"next_cursor":"more"`) || !strings.Contains(page.Body.String(), `"prev_cursor":null`) {
		t.Fatal(page.Body.String())
	}
	raw = request(t, h, "GET", "/api/v1/services", "", headers, 200)
	if strings.Contains(raw.Body.String(), "delivery") || strings.Contains(raw.Body.String(), "broker") {
		t.Fatal(raw.Body.String())
	}
	var services api.Services
	if err = json.Unmarshal(raw.Body.Bytes(), &services); err != nil || len(services.Items) != 1 || services.Items[0].ID.String() != "00000000-0000-0000-0000-000000000003" || services.Items[0].Code != "gitlab-registry" || services.Items[0].Name != "GitLab Registry" || services.Items[0].Description != "Pull images" || len(services.Items[0].EnvNames) != 1 || services.Items[0].EnvNames[0] != "GITLAB_REGISTRY_TOKEN" {
		t.Fatal(services, err)
	}
	s.Store.DefaultProfile = "removed"
	raw = request(t, h, "GET", "/api/v1/profiles", "", headers, 200)
	if err = json.Unmarshal(raw.Body.Bytes(), &profiles); err != nil || profiles.Items[0].IsDefault {
		t.Fatal(profiles, err)
	}
	s.Store.DefaultProfile = "default"
	const body = `{"name":"task","prompt":"work","cron":"* * * * *","timezone":"UTC"}`
	created := request(t, h, "POST", "/api/v1/schedules", body, headers, 201)
	var task schedule.Schedule
	if err = json.Unmarshal(created.Body.Bytes(), &task); err != nil || task.Profile != "default" || task.Template != "sandbox" {
		t.Fatal(task, err)
	}
	templateHarness = "opencode"
	for _, tc := range []struct{ method, path, data string }{
		{"POST", "/api/v1/schedules", body},
		{"PATCH", "/api/v1/schedules/" + task.ID.String(), `{"name":"new task"}`},
	} {
		failed := request(t, h, tc.method, tc.path, tc.data, headers, 422)
		var envelope struct{ Error schedule.Problem }
		if err = json.Unmarshal(failed.Body.Bytes(), &envelope); err != nil || len(envelope.Error.Details) != 1 || envelope.Error.Details[0].Code != "incompatible_harness" || strings.Join(envelope.Error.Details[0].Path, ".") != "body.template" {
			t.Fatal(failed.Body.String(), err)
		}
	}
	templateHarness = "codex"
	for _, operation := range []string{"POST", "PATCH"} {
		path := "/api/v1/schedules"
		if operation == "PATCH" {
			path += "/" + task.ID.String()
		}
		for _, field := range []string{"profile", "template"} {
			for _, value := range []string{`null`, `""`, `"unknown"`, `"a\u0000"`} {
				input := `{"` + field + `":` + value + `}`
				if operation == "POST" {
					input = strings.TrimSuffix(body, "}") + `,"` + field + `":` + value + `}`
				}
				before := calls
				got := request(t, h, operation, path, input, headers, 422)
				if field == "template" && value == `"a\u0000"` && calls != before {
					t.Fatal("invalid template reached core")
				}
				var problem api.Problem
				if err = json.Unmarshal(got.Body.Bytes(), &problem); err != nil || len(problem.Error.Details) != 1 || strings.Join(problem.Error.Details[0].Path, ".") != "body."+field {
					t.Fatal(got.Body.String(), err)
				}
			}
		}
	}
	for _, code := range []int{401, 403, 500} {
		status = code
		for _, name := range []string{"profiles", "templates", "services"} {
			got := request(t, h, "GET", "/api/v1/"+name, "", headers, 503)
			if !strings.Contains(got.Body.String(), "core_unavailable") || strings.Contains(got.Body.String(), "private upstream") {
				t.Fatal(got.Body.String())
			}
		}
	}
	before := calls
	for _, path := range []string{"/api/v1/schedules", "/api/v1/schedules/settings", "/api/v1/schedules/" + task.ID.String(), "/api/v1/schedules/" + task.ID.String() + "/occurrences"} {
		request(t, h, "GET", path, "", headers, 200)
	}
	request(t, h, "PATCH", "/api/v1/schedules/"+task.ID.String(), `{"status":"paused"}`, headers, 200)
	if calls != before {
		t.Fatal("local reads or pause called Orpheus")
	}
}
