// Package couch is a minimal CouchDB HTTP client, just enough for migrations.
package couch

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

// Client talks to a CouchDB server over HTTP using basic auth.
type Client struct {
	BaseURL  string
	User     string
	Password string
	HTTP     *http.Client
}

// FromEnv builds a client from COUCHDB_URL, COUCHDB_USER and COUCHDB_PASSWORD,
// defaulting to the local dev server started by `just couchdb`.
func FromEnv() *Client {
	return &Client{
		BaseURL:  env("COUCHDB_URL", "http://127.0.0.1:5984"),
		User:     env("COUCHDB_USER", "admin"),
		Password: env("COUCHDB_PASSWORD", "admin"),
		HTTP:     &http.Client{Timeout: 15 * time.Second},
	}
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func (c *Client) do(ctx context.Context, method, path string, body any) (int, []byte, error) {
	var rdr io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return 0, nil, err
		}
		rdr = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, strings.TrimRight(c.BaseURL, "/")+path, rdr)
	if err != nil {
		return 0, nil, err
	}
	req.SetBasicAuth(c.User, c.Password)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	return resp.StatusCode, data, err
}

// WaitReady polls the server root until it answers or the timeout passes.
func (c *Client) WaitReady(ctx context.Context, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for {
		status, _, err := c.do(ctx, http.MethodGet, "/", nil)
		if err == nil && status == http.StatusOK {
			return nil
		}
		if time.Now().After(deadline) {
			if err == nil {
				err = fmt.Errorf("unexpected status %d", status)
			}
			return fmt.Errorf("couchdb not ready at %s: %w", c.BaseURL, err)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Second):
		}
	}
}

// EnsureDB creates the database if it does not exist yet. It is idempotent.
func (c *Client) EnsureDB(ctx context.Context, name string) error {
	status, body, err := c.do(ctx, http.MethodPut, "/"+url.PathEscape(name), nil)
	if err != nil {
		return err
	}
	switch status {
	case http.StatusCreated, http.StatusAccepted, http.StatusPreconditionFailed:
		return nil // created, or already exists
	}
	return fmt.Errorf("create database %q: status %d: %s", name, status, bytes.TrimSpace(body))
}

// DeleteDB removes a database. A database that is already gone is not an error.
func (c *Client) DeleteDB(ctx context.Context, name string) error {
	status, body, err := c.do(ctx, http.MethodDelete, "/"+url.PathEscape(name), nil)
	if err != nil {
		return err
	}
	switch status {
	case http.StatusOK, http.StatusAccepted, http.StatusNotFound:
		return nil
	}
	return fmt.Errorf("delete database %q: status %d: %s", name, status, bytes.TrimSpace(body))
}

// DeleteDoc removes the document at the given revision.
func (c *Client) DeleteDoc(ctx context.Context, db, id, rev string) error {
	path := "/" + url.PathEscape(db) + "/" + url.PathEscape(id) + "?rev=" + url.QueryEscape(rev)
	status, body, err := c.do(ctx, http.MethodDelete, path, nil)
	if err != nil {
		return err
	}
	if status == http.StatusOK || status == http.StatusAccepted {
		return nil
	}
	return fmt.Errorf("delete %s/%s: status %d: %s", db, id, status, bytes.TrimSpace(body))
}

// GetDoc loads a document into out. It reports false if the document is missing.
func (c *Client) GetDoc(ctx context.Context, db, id string, out any) (bool, error) {
	status, body, err := c.do(ctx, http.MethodGet, "/"+url.PathEscape(db)+"/"+url.PathEscape(id), nil)
	if err != nil {
		return false, err
	}
	switch status {
	case http.StatusOK:
		if out == nil {
			return true, nil
		}
		return true, json.Unmarshal(body, out)
	case http.StatusNotFound:
		return false, nil
	}
	return false, fmt.Errorf("get %s/%s: status %d: %s", db, id, status, bytes.TrimSpace(body))
}

// PutDoc creates a document. It fails if the document already exists, so
// migrations that must be re-runnable should check with GetDoc first.
func (c *Client) PutDoc(ctx context.Context, db, id string, doc any) error {
	status, body, err := c.do(ctx, http.MethodPut, "/"+url.PathEscape(db)+"/"+url.PathEscape(id), doc)
	if err != nil {
		return err
	}
	if status == http.StatusCreated || status == http.StatusAccepted {
		return nil
	}
	return fmt.Errorf("put %s/%s: status %d: %s", db, id, status, bytes.TrimSpace(body))
}
