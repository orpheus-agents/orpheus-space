package cli

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRootCatalogCommands(t *testing.T) {
	for _, name := range []string{"profiles", "templates", "services"} {
		t.Run(name, func(t *testing.T) {
			calls := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls++
				if r.Method != "GET" || r.URL.Path != "/api/v1/"+name || r.Header.Get("Authorization") != "Bearer key" {
					t.Error("unexpected catalog request")
				}
				_, _ = io.WriteString(w, `{"items":[]}`)
			}))
			defer server.Close()
			code, out, errout := invoke(t, server.URL, "key", "", name, "--json")
			if code != 0 || out != "{\"items\":[]}\n" || errout != "" || calls != 1 {
				t.Fatal(code, out, errout, calls)
			}
			code, _, _ = invoke(t, server.URL, "key", "", "schedule", name)
			if code != 1 || calls != 1 {
				t.Fatal("legacy nested catalog command accepted", code, calls)
			}
		})
	}
}

func TestTemplatePaginationFlags(t *testing.T) {
	calls := 0
	query := ""
	const body = `{"items":[{"name":"name","active":false}],"next_cursor":"next","prev_cursor":"prev"}`
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		query = r.URL.Query().Encode()
		_, _ = io.WriteString(w, body)
	}))
	t.Cleanup(server.Close)
	code, out, errout := invoke(t, server.URL, "key", "", "templates", "--active=false", "--harness", "opencode", "--name-contains", "a_b%", "--limit", "2", "--cursor", "cursor", "--json")
	if code != 0 || out != body+"\n" || errout != "" || query != "active=false&cursor=cursor&harness=opencode&limit=2&name_contains=a_b%25" {
		t.Fatal(code, out, errout, query)
	}
	code, _, _ = invoke(t, server.URL, "key", "", "templates", "--name", "team/name:tag")
	if code != 0 || query != "limit=50&name=team%2Fname%3Atag" {
		t.Fatal(code, query)
	}
	code, _, _ = invoke(t, server.URL, "key", "", "templates", "--name", "name", "--name-contains", "name")
	if code != 1 || calls != 2 {
		t.Fatal(code, calls)
	}
}

func TestProfilePaginationFlags(t *testing.T) {
	calls := 0
	query := ""
	const body = `{"items":[{"name":"name","active":false}],"next_cursor":"next","prev_cursor":"prev"}`
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		query = r.URL.Query().Encode()
		_, _ = io.WriteString(w, body)
	}))
	t.Cleanup(server.Close)
	code, out, errout := invoke(t, server.URL, "key", "", "profiles", "--active=false", "--available=false", "--name-contains", "a_b%", "--limit", "2", "--cursor", "cursor", "--json")
	if code != 0 || out != body+"\n" || errout != "" || query != "active=false&available=false&cursor=cursor&limit=2&name_contains=a_b%25" {
		t.Fatal(code, out, errout, query)
	}
	code, _, _ = invoke(t, server.URL, "key", "", "profiles", "--name", "team/name:tag")
	if code != 0 || query != "limit=50&name=team%2Fname%3Atag" {
		t.Fatal(code, query)
	}
	code, _, _ = invoke(t, server.URL, "key", "", "profiles", "--name", "name", "--name-contains", "name")
	if code != 1 || calls != 2 {
		t.Fatal(code, calls)
	}
}

func TestServicePaginationFlags(t *testing.T) {
	query := ""
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		query = r.URL.Query().Encode()
		_, _ = io.WriteString(w, `{"items":[],"next_cursor":null,"prev_cursor":"back"}`)
	}))
	t.Cleanup(server.Close)
	code, out, errout := invoke(t, server.URL, "key", "", "services", "--code", "b", "--code", "a", "--limit", "1", "--cursor", "token", "--json")
	if code != 0 || query != "code=b&code=a&cursor=token&limit=1" || out != `{"items":[],"next_cursor":null,"prev_cursor":"back"}`+"\n" {
		t.Fatal(code, out, errout, query)
	}
	if code, _, _ := invoke(t, server.URL, "key", "", "services", "--search", "a_b%"); code != 0 || query != "limit=50&search=a_b%25" {
		t.Fatal(code, query)
	}
	if code, _, _ := invoke(t, server.URL, "key", "", "services", "--search", "a", "--code", "a"); code != 1 {
		t.Fatal(code)
	}
}
