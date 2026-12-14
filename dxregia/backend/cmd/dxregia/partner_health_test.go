package main

import (
	"math"
	"testing"
	"time"
)

func TestComputeHealthCountsOnlyObservedTime(t *testing.T) {
	now := time.Unix(1_000_000, 0)
	h := func(minutes int64) int64 { return now.Unix() - minutes*60 }
	events := []healthEvent{
		{At: h(1000), Kind: healthResumed},
		{Call: "A", At: h(1000), Kind: healthUp, Out: true},
		{Call: "A", At: h(600), Kind: healthDown},  // 400 minuti collegato
		{Call: "A", At: h(500), Kind: healthUp},    // 100 minuti scollegato
		{At: h(400), Kind: healthGap},              // 100 minuti collegato, poi DXRegia spento
		{At: h(100), Kind: healthResumed},          // 300 minuti non osservati
		{Call: "A", At: h(100), Kind: healthUp},    // 100 minuti collegato fino ad adesso
	}
	got := computeHealth(events, "A", now)
	// osservati: 1000-400 = 600 minuti + 100 = 700; collegato: 400 + 100 + 100 = 600
	want := 600.0 * 100 / 700
	if math.Abs(got.Uptime7-want) > 0.01 || math.Abs(got.Uptime30-want) > 0.01 {
		t.Fatalf("uptime %.2f/%.2f, want %.2f", got.Uptime7, got.Uptime30, want)
	}
	if got.Drops7 != 1 || got.Drops30 != 1 || got.Longest30 != 100*60 || !got.Up || got.Direction != "Ingresso" {
		t.Fatalf("health: %+v", got)
	}
}

func TestComputeHealthUnknownPartnerHasNoData(t *testing.T) {
	got := computeHealth([]healthEvent{{At: 100, Kind: healthResumed}}, "B", time.Unix(1000, 0))
	if got.Uptime7 != -1 || got.Uptime30 != -1 || got.Known || got.Up {
		t.Fatalf("health: %+v", got)
	}
}

func TestComputeHealthOngoingOutageCounts(t *testing.T) {
	now := time.Unix(1_000_000, 0)
	events := []healthEvent{
		{At: now.Unix() - 7200, Kind: healthResumed},
		{Call: "A", At: now.Unix() - 7200, Kind: healthUp},
		{Call: "A", At: now.Unix() - 3600, Kind: healthDown},
	}
	got := computeHealth(events, "A", now)
	if got.Up || got.Longest30 != 3600 || got.Drops7 != 1 || math.Abs(got.Uptime7-50) > 0.01 {
		t.Fatalf("health: %+v", got)
	}
}

func TestRecordPartnerHealthWritesOnlyChanges(t *testing.T) {
	root := t.TempDir()
	healthState.Lock()
	healthState.started = false
	healthState.Unlock()
	partners := map[string]partner{"A": {}, "B": {}}
	snap := presence{PartnerConnect: true, Channels: []presenceChannel{{Call: "A", Kind: "node", State: "normal", Outbound: true}}}
	now := time.Unix(2_000_000, 0)
	recordPartnerHealth(root, snap, partners, now)
	recordPartnerHealth(root, snap, partners, now.Add(5*time.Second))
	events := readHealthEvents(root)
	if len(events) != 3 { // ripresa + A collegato + B scollegato
		t.Fatalf("events: %+v", events)
	}
	snap.Channels = nil
	recordPartnerHealth(root, snap, partners, now.Add(10*time.Second))
	if events := readHealthEvents(root); len(events) != 4 || events[3].Call != "A" || events[3].Kind != healthDown {
		t.Fatalf("events: %+v", events)
	}
	noData := presence{}
	recordPartnerHealth(root, noData, partners, now.Add(15*time.Second))
	if len(readHealthEvents(root)) != 4 {
		t.Fatal("senza lo stato di Mojo non si deve scrivere niente")
	}
}
