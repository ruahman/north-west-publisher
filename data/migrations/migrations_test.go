package migrations

import (
	"context"
	"net/http"
	"net/http/httptest"
	"regexp"
	"slices"
	"sync"
	"testing"

	"north-west-publisher/data/couch"
	"north-west-publisher/data/migrate"
)

var idPattern = regexp.MustCompile(`^\d{4}_[a-z0-9_]+$`)

func TestRegisteredMigrationsAreWellFormed(t *testing.T) {
	ms := migrate.Registered()
	if len(ms) == 0 {
		t.Fatal("no migrations registered")
	}
	seen := map[string]bool{}
	for _, m := range ms {
		if !idPattern.MatchString(m.ID) {
			t.Errorf("ID %q should look like 0001_snake_case", m.ID)
		}
		if seen[m.ID] {
			t.Errorf("duplicate ID %q", m.ID)
		}
		seen[m.ID] = true
		if m.Up == nil {
			t.Errorf("%s has no Up", m.ID)
		}
		if m.Down == nil {
			t.Errorf("%s has no Down", m.ID)
		}
	}
	ids := make([]string, len(ms))
	for i, m := range ms {
		ids[i] = m.ID
	}
	if !slices.IsSorted(ids) {
		t.Errorf("Registered() not sorted: %v", ids)
	}
}

// recorder is a fake CouchDB that remembers which requests it saw.
func recorder(t *testing.T) (*couch.Client, func() []string) {
	t.Helper()
	var mu sync.Mutex
	var seen []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		seen = append(seen, r.Method+" "+r.URL.Path)
		mu.Unlock()
		if r.Method == http.MethodPut {
			w.WriteHeader(http.StatusCreated)
		}
	}))
	t.Cleanup(srv.Close)
	c := &couch.Client{BaseURL: srv.URL, HTTP: srv.Client()}
	return c, func() []string {
		mu.Lock()
		defer mu.Unlock()
		return slices.Clone(seen)
	}
}

func find(t *testing.T, id string) migrate.Migration {
	t.Helper()
	for _, m := range migrate.Registered() {
		if m.ID == id {
			return m
		}
	}
	t.Fatalf("migration %s not registered", id)
	return migrate.Migration{}
}

func TestSystemDatabasesUpCreatesBoth(t *testing.T) {
	c, requests := recorder(t)
	m := find(t, "0001_system_databases")
	if err := m.Up(context.Background(), c); err != nil {
		t.Fatal(err)
	}
	want := []string{"PUT /_users", "PUT /_replicator"}
	if got := requests(); !slices.Equal(got, want) {
		t.Fatalf("requests = %v, want %v", got, want)
	}
}

func TestSystemDatabasesDownDeletesBoth(t *testing.T) {
	c, requests := recorder(t)
	m := find(t, "0001_system_databases")
	if err := m.Down(context.Background(), c); err != nil {
		t.Fatal(err)
	}
	want := []string{"DELETE /_replicator", "DELETE /_users"}
	if got := requests(); !slices.Equal(got, want) {
		t.Fatalf("requests = %v, want %v", got, want)
	}
}

func TestSystemDatabasesUpPropagatesErrors(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	}))
	t.Cleanup(srv.Close)
	c := &couch.Client{BaseURL: srv.URL, HTTP: srv.Client()}
	if err := find(t, "0001_system_databases").Up(context.Background(), c); err == nil {
		t.Fatal("want error when CouchDB rejects the request")
	}
}
