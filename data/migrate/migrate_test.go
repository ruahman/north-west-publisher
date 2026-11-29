package migrate

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"north-west-publisher/data/couch"
)

// fakeCouch is an in-memory stand-in for the few CouchDB endpoints we use.
func fakeCouch(t *testing.T) *couch.Client {
	t.Helper()
	var mu sync.Mutex
	dbs := map[string]map[string]bool{}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
		switch {
		case r.URL.Path == "/":
			w.WriteHeader(http.StatusOK)
		case len(parts) == 1 && r.Method == http.MethodPut:
			if _, ok := dbs[parts[0]]; ok {
				w.WriteHeader(http.StatusPreconditionFailed)
				return
			}
			dbs[parts[0]] = map[string]bool{}
			w.WriteHeader(http.StatusCreated)
		case len(parts) == 1 && r.Method == http.MethodDelete:
			delete(dbs, parts[0])
			w.WriteHeader(http.StatusOK)
		case len(parts) == 2 && r.Method == http.MethodGet:
			if dbs[parts[0]][parts[1]] {
				w.Write([]byte(`{"_rev":"1-abc","appliedAt":"2026-01-01T00:00:00Z"}`))
				return
			}
			w.WriteHeader(http.StatusNotFound)
		case len(parts) == 2 && r.Method == http.MethodDelete:
			if r.URL.Query().Get("rev") != "1-abc" || !dbs[parts[0]][parts[1]] {
				w.WriteHeader(http.StatusConflict)
				return
			}
			delete(dbs[parts[0]], parts[1])
			w.WriteHeader(http.StatusOK)
		case len(parts) == 2 && r.Method == http.MethodPut:
			dbs[parts[0]][parts[1]] = true
			w.WriteHeader(http.StatusCreated)
		default:
			w.WriteHeader(http.StatusBadRequest)
		}
	}))
	t.Cleanup(srv.Close)
	return &couch.Client{BaseURL: srv.URL, User: "u", Password: "p", HTTP: srv.Client()}
}

func TestRunAppliesInOrderAndSkipsApplied(t *testing.T) {
	c := fakeCouch(t)
	var order []string
	step := func(id string) Migration {
		return Migration{ID: id, Up: func(context.Context, *couch.Client) error {
			order = append(order, id)
			return nil
		}}
	}
	ms := []Migration{step("0001_a"), step("0002_b")}

	n, err := Run(context.Background(), c, ms, &bytes.Buffer{})
	if err != nil || n != 2 {
		t.Fatalf("first run: n=%d err=%v", n, err)
	}
	n, err = Run(context.Background(), c, ms, &bytes.Buffer{})
	if err != nil || n != 0 {
		t.Fatalf("second run: n=%d err=%v", n, err)
	}
	if got := strings.Join(order, ","); got != "0001_a,0002_b" {
		t.Fatalf("order = %s", got)
	}
}

func TestRunStopsAtFirstFailureAndDoesNotRecordIt(t *testing.T) {
	c := fakeCouch(t)
	ran := false
	ms := []Migration{
		{ID: "0001_bad", Up: func(context.Context, *couch.Client) error { return errors.New("boom") }},
		{ID: "0002_never", Up: func(context.Context, *couch.Client) error { ran = true; return nil }},
	}
	n, err := Run(context.Background(), c, ms, &bytes.Buffer{})
	if err == nil || n != 0 {
		t.Fatalf("want failure, got n=%d err=%v", n, err)
	}
	if ran {
		t.Fatal("migration after the failing one must not run")
	}
	var out bytes.Buffer
	if err := Status(context.Background(), c, ms, &out); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), "applied") {
		t.Fatalf("failed migration was recorded:\n%s", out.String())
	}
}

func TestRollbackRevertsNewestFirstAndAllowsReapply(t *testing.T) {
	c := fakeCouch(t)
	var log []string
	step := func(id string) Migration {
		return Migration{
			ID: id,
			Up: func(context.Context, *couch.Client) error { log = append(log, "up "+id); return nil },
			Down: func(context.Context, *couch.Client) error {
				log = append(log, "down "+id)
				return nil
			},
		}
	}
	ms := []Migration{step("0001_a"), step("0002_b"), step("0003_c")}
	ctx := context.Background()
	if _, err := Run(ctx, c, ms, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}

	log = nil
	n, err := Rollback(ctx, c, ms, 2, &bytes.Buffer{})
	if err != nil || n != 2 {
		t.Fatalf("rollback: n=%d err=%v", n, err)
	}
	if got := strings.Join(log, ","); got != "down 0003_c,down 0002_b" {
		t.Fatalf("order = %s", got)
	}

	// Reverted migrations are pending again and re-apply; 0001 stayed applied.
	log = nil
	if n, err := Run(ctx, c, ms, &bytes.Buffer{}); err != nil || n != 2 {
		t.Fatalf("re-run: n=%d err=%v", n, err)
	}
	if got := strings.Join(log, ","); got != "up 0002_b,up 0003_c" {
		t.Fatalf("re-run order = %s", got)
	}
}

func TestRollbackFailsWithoutDownAndKeepsRecord(t *testing.T) {
	c := fakeCouch(t)
	ms := []Migration{{ID: "0001_a", Up: func(context.Context, *couch.Client) error { return nil }}}
	ctx := context.Background()
	if _, err := Run(ctx, c, ms, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	n, err := Rollback(ctx, c, ms, 1, &bytes.Buffer{})
	if err == nil || n != 0 {
		t.Fatalf("want error, got n=%d err=%v", n, err)
	}
	var out bytes.Buffer
	if err := Status(ctx, c, ms, &out); err != nil || !strings.Contains(out.String(), "applied") {
		t.Fatalf("record should remain applied:\n%s err=%v", out.String(), err)
	}
}

func TestRollbackWithNothingApplied(t *testing.T) {
	c := fakeCouch(t)
	ms := []Migration{{ID: "0001_a", Down: func(context.Context, *couch.Client) error { return nil }}}
	var out bytes.Buffer
	n, err := Rollback(context.Background(), c, ms, 1, &out)
	if err != nil || n != 0 || !strings.Contains(out.String(), "nothing to revert") {
		t.Fatalf("n=%d err=%v out=%q", n, err, out.String())
	}
}

func TestStatusShowsAppliedAndPending(t *testing.T) {
	c := fakeCouch(t)
	noop := func(context.Context, *couch.Client) error { return nil }
	first := []Migration{{ID: "0001_a", Up: noop}}
	both := []Migration{{ID: "0001_a", Up: noop}, {ID: "0002_b", Up: noop}}
	ctx := context.Background()
	if _, err := Run(ctx, c, first, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}

	var out bytes.Buffer
	if err := Status(ctx, c, both, &out); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 2 {
		t.Fatalf("output:\n%s", out.String())
	}
	if !strings.HasPrefix(lines[0], "applied  0001_a") || !strings.Contains(lines[0], "2026-01-01T00:00:00Z") {
		t.Fatalf("line 0 = %q", lines[0])
	}
	if lines[1] != "pending  0002_b" {
		t.Fatalf("line 1 = %q", lines[1])
	}
}

func TestRegisteredReturnsSortedCopy(t *testing.T) {
	saved := registry
	t.Cleanup(func() { registry = saved })
	registry = nil
	Register(Migration{ID: "0002_b"})
	Register(Migration{ID: "0001_a"})

	got := Registered()
	if len(got) != 2 || got[0].ID != "0001_a" || got[1].ID != "0002_b" {
		t.Fatalf("Registered() = %+v", got)
	}
	got[0].ID = "mutated"
	if registry[1].ID == "mutated" || Registered()[0].ID != "0001_a" {
		t.Fatal("Registered() must return a copy")
	}
}

func TestRollbackRejectsNonPositiveSteps(t *testing.T) {
	c := fakeCouch(t)
	for _, steps := range []int{0, -1} {
		if _, err := Rollback(context.Background(), c, nil, steps, &bytes.Buffer{}); err == nil {
			t.Fatalf("steps=%d: want error", steps)
		}
	}
}

func TestRollbackStopsWhenDownFails(t *testing.T) {
	c := fakeCouch(t)
	ok := func(context.Context, *couch.Client) error { return nil }
	ms := []Migration{
		{ID: "0001_a", Up: ok, Down: ok},
		{ID: "0002_b", Up: ok, Down: func(context.Context, *couch.Client) error { return errors.New("nope") }},
	}
	ctx := context.Background()
	if _, err := Run(ctx, c, ms, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	n, err := Rollback(ctx, c, ms, 2, &bytes.Buffer{})
	if err == nil || n != 0 {
		t.Fatalf("want failure on newest, got n=%d err=%v", n, err)
	}
	var out bytes.Buffer
	if err := Status(ctx, c, ms, &out); err != nil || strings.Contains(out.String(), "pending") {
		t.Fatalf("both should still be applied:\n%s err=%v", out.String(), err)
	}
}
