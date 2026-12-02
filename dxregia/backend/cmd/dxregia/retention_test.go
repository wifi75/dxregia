package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestContactRetentionPurgesOldRequestsEvenIfStillQueued(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, ".dxregia-contacts.json")
	old := time.Now().Add(-contactRetention - 24*time.Hour)
	request := func(id string, at time.Time, status string) contactRequest {
		return contactRequest{contactInput: contactInput{Kind: "message", Message: "ciao"}, ID: id, ReceivedAt: at, MailStatus: status}
	}
	seed := []contactRequest{
		request("old-queued", old, "In coda"), // la posta è stata tolta: non deve restare per sempre
		request("old-sent", old, "Notifica inviata al sysop"),
		request("recent-queued", time.Now().Add(-time.Hour), "In coda"),
	}
	if err := saveContacts(path, seed); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if err := registerContacts(ctx, http.NewServeMux(), root, &sysopAuth{}); err != nil {
		t.Fatal(err)
	}
	var kept []contactRequest
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &kept); err != nil {
		t.Fatal(err)
	}
	if len(kept) != 1 || kept[0].ID != "recent-queued" {
		t.Fatalf("only the recent request must survive the purge: %+v", kept)
	}
}

func TestExpireRegistrationsKeepsCompletedAndRecentOnes(t *testing.T) {
	now := time.Now()
	longAgo := now.Add(-registrationRetention - time.Hour)
	items := map[string]registration{
		"I1OLD":  {Call: "I1OLD", Status: regPending, RequestedAt: longAgo},
		"I2OLD":  {Call: "I2OLD", Status: regExpired, RequestedAt: longAgo},
		"I3OLD":  {Call: "I3OLD", Status: regRefused, RequestedAt: longAgo},
		"I4DONE": {Call: "I4DONE", Status: regDone, RequestedAt: longAgo},
		"I5WAIT": {Call: "I5WAIT", Status: regQueued, RequestedAt: longAgo},
		"I6NEW":  {Call: "I6NEW", Status: regPending, RequestedAt: now.Add(-time.Hour)},
	}
	if !expireRegistrations(items, now) {
		t.Fatal("old unfinished registrations must be removed")
	}
	if len(items) != 3 || items["I4DONE"].Call == "" || items["I5WAIT"].Call == "" || items["I6NEW"].Call == "" {
		t.Fatalf("completed, queued and recent registrations must stay: %+v", items)
	}
	if expireRegistrations(items, now) {
		t.Fatal("nothing left to remove")
	}
}

func TestStaticAssetErrorsAreNotCachedForAYear(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "assets"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "assets", "app-abc123.js"), []byte("console.log(1)"), 0644); err != nil {
		t.Fatal(err)
	}
	handler := staticFiles(dir)
	get := func(target string) *httptest.ResponseRecorder {
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, httptest.NewRequest("GET", target, nil))
		return recorder
	}
	if response := get("/assets/app-abc123.js"); response.Code != http.StatusOK || response.Header().Get("Cache-Control") != "public, max-age=31536000, immutable" {
		t.Fatalf("an existing hashed file keeps its long cache: %d %q", response.Code, response.Header().Get("Cache-Control"))
	}
	for _, target := range []string{"/assets/missing.js", "/assets/"} {
		if response := get(target); response.Code != http.StatusNotFound || response.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("%s: a 404 must not be cached: %d %q", target, response.Code, response.Header().Get("Cache-Control"))
		}
	}
}
