package main

import (
	"context"
	"strings"
	"testing"
)

func TestPrivacyMode(t *testing.T) {
	t.Setenv("USAGE_STATISTICS_DIR", t.TempDir())
	t.Cleanup(closeStore)
	ctx := context.Background()
	rec := Record{
		ID: "old", APIKey: "fixture-key", Model: "model", Source: "fixture-source",
		AuthID: "fixture-id", AuthIndex: "index", Failed: true, FailureStatusCode: 429,
		FailureBody: "fixture-body", Tokens: TokenStats{InputTokens: 7},
	}
	if err := configurePlugin(nil); err != nil {
		t.Fatal(err)
	}
	if err := currentStore().Insert(ctx, rec); err != nil {
		t.Fatal(err)
	}

	private := []byte(`{"config_yaml":"privacy_mode: true"}`)
	if err := configurePlugin(private); err != nil {
		t.Fatal(err)
	}
	rec.ID = "new"
	if err := currentStore().Insert(ctx, rec); err != nil {
		t.Fatal(err)
	}
	var label, source, authID, body string
	err := currentStore().db.QueryRow(`SELECT api_key, source, auth_id, failure_body
		FROM usage_records WHERE id = 'new'`).Scan(&label, &source, &authID, &body)
	if err != nil || !strings.HasPrefix(label, "Key-") || source != "" || authID != "" || body != "" {
		t.Fatalf("unexpected stored fields: %q %q %q %q, err = %v", label, source, authID, body, err)
	}

	// Old and new rows must share a label even after the database is reopened.
	closeStore()
	if err := configurePlugin(private); err != nil {
		t.Fatal(err)
	}
	usage, err := currentStore().Query(ctx, QueryRange{})
	if err != nil || len(usage) != 1 || len(usage[label]["model"]) != 2 {
		t.Fatalf("unexpected private groups: %v, err = %v", usage, err)
	}
	for _, d := range usage[label]["model"] {
		if d.Source != "" || d.AuthID != "" || d.FailureBody != "" ||
			d.AuthIndex != "index" || !d.Failed || d.FailureStatusCode != 429 || d.Tokens.InputTokens != 7 {
			t.Fatalf("unexpected private detail: %+v", d)
		}
	}

	if err := configurePlugin(nil); err != nil {
		t.Fatal(err)
	}
	usage, err = currentStore().Query(ctx, QueryRange{})
	if err != nil || len(usage[rec.APIKey]["model"]) != 1 || len(usage[label]["model"]) != 1 {
		t.Fatalf("unexpected groups after disabling privacy: %v, err = %v", usage, err)
	}
}
