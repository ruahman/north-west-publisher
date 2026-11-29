package couch

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// newClient returns a client pointed at a test server running h.
func newClient(t *testing.T, h http.HandlerFunc) *Client {
	t.Helper()
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	return &Client{BaseURL: srv.URL, User: "admin", Password: "secret", HTTP: srv.Client()}
}

func TestFromEnvDefaults(t *testing.T) {
	t.Setenv("COUCHDB_URL", "")
	t.Setenv("COUCHDB_USER", "")
	t.Setenv("COUCHDB_PASSWORD", "")
	c := FromEnv()
	if c.BaseURL != "http://127.0.0.1:5984" || c.User != "admin" || c.Password != "admin" {
		t.Fatalf("defaults = %+v", c)
	}
}

func TestFromEnvOverrides(t *testing.T) {
	t.Setenv("COUCHDB_URL", "http://db.example:5984")
	t.Setenv("COUCHDB_USER", "me")
	t.Setenv("COUCHDB_PASSWORD", "pw")
	c := FromEnv()
	if c.BaseURL != "http://db.example:5984" || c.User != "me" || c.Password != "pw" {
		t.Fatalf("overrides = %+v", c)
	}
}

func TestRequestsSendBasicAuthAndJSON(t *testing.T) {
	var gotUser, gotPass, gotType string
	c := newClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotUser, gotPass, _ = r.BasicAuth()
		gotType = r.Header.Get("Content-Type")
		w.WriteHeader(http.StatusCreated)
	})
	if err := c.PutDoc(context.Background(), "db", "id", map[string]string{"a": "b"}); err != nil {
		t.Fatal(err)
	}
	if gotUser != "admin" || gotPass != "secret" {
		t.Fatalf("auth = %q/%q", gotUser, gotPass)
	}
	if gotType != "application/json" {
		t.Fatalf("content type = %q", gotType)
	}
}

func TestBaseURLTrailingSlashIsIgnored(t *testing.T) {
	var path string
	c := newClient(t, func(w http.ResponseWriter, r *http.Request) {
		path = r.URL.Path
		w.WriteHeader(http.StatusCreated)
	})
	c.BaseURL += "/"
	if err := c.EnsureDB(context.Background(), "things"); err != nil {
		t.Fatal(err)
	}
	if path != "/things" {
		t.Fatalf("path = %q", path)
	}
}

func TestEnsureDB(t *testing.T) {
	tests := []struct {
		name    string
		status  int
		wantErr bool
	}{
		{"created", http.StatusCreated, false},
		{"accepted", http.StatusAccepted, false},
		{"already exists", http.StatusPreconditionFailed, false},
		{"unauthorized", http.StatusUnauthorized, true},
		{"server error", http.StatusInternalServerError, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var method, path string
			c := newClient(t, func(w http.ResponseWriter, r *http.Request) {
				method, path = r.Method, r.URL.Path
				w.WriteHeader(tt.status)
			})
			err := c.EnsureDB(context.Background(), "_users")
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tt.wantErr)
			}
			if method != http.MethodPut || path != "/_users" {
				t.Fatalf("request = %s %s", method, path)
			}
		})
	}
}

func TestEnsureDBEscapesName(t *testing.T) {
	var raw string
	c := newClient(t, func(w http.ResponseWriter, r *http.Request) {
		raw = r.URL.EscapedPath()
		w.WriteHeader(http.StatusCreated)
	})
	if err := c.EnsureDB(context.Background(), "a/b"); err != nil {
		t.Fatal(err)
	}
	if raw != "/a%2Fb" {
		t.Fatalf("escaped path = %q", raw)
	}
}

func TestDeleteDB(t *testing.T) {
	tests := []struct {
		name    string
		status  int
		wantErr bool
	}{
		{"deleted", http.StatusOK, false},
		{"accepted", http.StatusAccepted, false},
		{"already gone", http.StatusNotFound, false},
		{"forbidden", http.StatusForbidden, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var method string
			c := newClient(t, func(w http.ResponseWriter, r *http.Request) {
				method = r.Method
				w.WriteHeader(tt.status)
			})
			err := c.DeleteDB(context.Background(), "x")
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tt.wantErr)
			}
			if method != http.MethodDelete {
				t.Fatalf("method = %s", method)
			}
		})
	}
}

func TestDeleteDocSendsRev(t *testing.T) {
	var method, path, rev string
	c := newClient(t, func(w http.ResponseWriter, r *http.Request) {
		method, path, rev = r.Method, r.URL.Path, r.URL.Query().Get("rev")
		w.WriteHeader(http.StatusOK)
	})
	if err := c.DeleteDoc(context.Background(), "migrations", "0001", "3-abc"); err != nil {
		t.Fatal(err)
	}
	if method != http.MethodDelete || path != "/migrations/0001" || rev != "3-abc" {
		t.Fatalf("request = %s %s rev=%q", method, path, rev)
	}
}

func TestDeleteDocConflict(t *testing.T) {
	c := newClient(t, func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, `{"error":"conflict"}`, http.StatusConflict)
	})
	err := c.DeleteDoc(context.Background(), "db", "id", "1-x")
	if err == nil || !strings.Contains(err.Error(), "409") {
		t.Fatalf("err = %v", err)
	}
}

func TestGetDoc(t *testing.T) {
	c := newClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/db/found":
			w.Write([]byte(`{"_rev":"1-a","name":"x"}`))
		case "/db/missing":
			w.WriteHeader(http.StatusNotFound)
		default:
			w.WriteHeader(http.StatusInternalServerError)
		}
	})
	ctx := context.Background()

	var doc struct {
		Rev  string `json:"_rev"`
		Name string `json:"name"`
	}
	ok, err := c.GetDoc(ctx, "db", "found", &doc)
	if err != nil || !ok || doc.Rev != "1-a" || doc.Name != "x" {
		t.Fatalf("found: ok=%v err=%v doc=%+v", ok, err, doc)
	}

	ok, err = c.GetDoc(ctx, "db", "found", nil)
	if err != nil || !ok {
		t.Fatalf("nil out: ok=%v err=%v", ok, err)
	}

	ok, err = c.GetDoc(ctx, "db", "missing", &doc)
	if err != nil || ok {
		t.Fatalf("missing: ok=%v err=%v", ok, err)
	}

	ok, err = c.GetDoc(ctx, "db", "boom", &doc)
	if err == nil || ok {
		t.Fatalf("server error: ok=%v err=%v", ok, err)
	}
}

func TestGetDocBadJSON(t *testing.T) {
	c := newClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`not json`))
	})
	var doc map[string]any
	ok, err := c.GetDoc(context.Background(), "db", "id", &doc)
	if err == nil {
		t.Fatalf("want decode error, got ok=%v", ok)
	}
}

func TestPutDocStatuses(t *testing.T) {
	tests := []struct {
		status  int
		wantErr bool
	}{
		{http.StatusCreated, false},
		{http.StatusAccepted, false},
		{http.StatusConflict, true},
		{http.StatusBadRequest, true},
	}
	for _, tt := range tests {
		c := newClient(t, func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(tt.status)
		})
		err := c.PutDoc(context.Background(), "db", "id", map[string]int{"n": 1})
		if (err != nil) != tt.wantErr {
			t.Fatalf("status %d: err = %v", tt.status, err)
		}
	}
}

func TestPutDocUnmarshalableBody(t *testing.T) {
	c := newClient(t, func(w http.ResponseWriter, r *http.Request) {
		t.Error("request should not be sent")
	})
	if err := c.PutDoc(context.Background(), "db", "id", make(chan int)); err == nil {
		t.Fatal("want marshal error")
	}
}

func TestWaitReadyRetriesUntilServerAnswers(t *testing.T) {
	var calls atomic.Int32
	c := newClient(t, func(w http.ResponseWriter, r *http.Request) {
		if calls.Add(1) < 2 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusOK)
	})
	if err := c.WaitReady(context.Background(), 10*time.Second); err != nil {
		t.Fatal(err)
	}
	if calls.Load() != 2 {
		t.Fatalf("calls = %d", calls.Load())
	}
}

func TestWaitReadyTimesOut(t *testing.T) {
	c := newClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	})
	err := c.WaitReady(context.Background(), 0)
	if err == nil || !strings.Contains(err.Error(), "not ready") {
		t.Fatalf("err = %v", err)
	}
}

func TestWaitReadyHonorsContextCancel(t *testing.T) {
	c := newClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	})
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := c.WaitReady(ctx, time.Minute); err == nil {
		t.Fatal("want error from canceled context")
	}
}

func TestUnreachableServerReturnsError(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	c := &Client{BaseURL: srv.URL, HTTP: srv.Client()}
	srv.Close()
	if err := c.EnsureDB(context.Background(), "x"); err == nil {
		t.Fatal("want connection error")
	}
}
