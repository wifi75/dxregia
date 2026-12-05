package main

import (
	"bufio"
	"encoding/json"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

func spotContinents(root string) map[int]string {
	cty, err := os.Open(spotDataPath(root, "cty.dat"))
	if err != nil {
		return nil
	}
	defer cty.Close()
	byPrefix := make(map[string]string)
	scanner := bufio.NewScanner(cty)
	for scanner.Scan() {
		line := scanner.Text()
		if line == "" || line[0] == ' ' || line[0] == '\t' {
			continue
		}
		fields := strings.Split(line, ":")
		if len(fields) < 9 {
			continue
		}
		continent := strings.TrimSpace(fields[3])
		switch continent {
		case "AF", "AN", "AS", "EU", "NA", "OC", "SA":
			byPrefix[strings.TrimLeft(strings.TrimSpace(fields[7]), "*")] = continent
		}
	}
	prefixes, err := os.Open(spotDataPath(root, "prefix_data.pl"))
	if err != nil {
		return nil
	}
	defer prefixes.Close()
	byEntity := make(map[int]string)
	scanner = bufio.NewScanner(prefixes)
	for scanner.Scan() {
		fields := prefixEntity.FindStringSubmatch(scanner.Text())
		if fields == nil {
			continue
		}
		code, err := strconv.Atoi(fields[2])
		if err != nil || byEntity[code] != "" {
			continue
		}
		if suffix := strings.LastIndexByte(fields[1], '-'); suffix >= 0 {
			if continent := byPrefix[fields[1][suffix+1:]]; continent != "" {
				byEntity[code] = continent
			}
		}
	}
	return byEntity
}

func registerClusterStats(mux *http.ServeMux, root string) {
	if root == "" {
		return
	}
	names, continents := spotEntities(root), spotContinents(root)
	var lock sync.Mutex
	type cached struct {
		GeneratedAt time.Time
		Date        string
		Spots       spotsReport
	}
	cache := map[int]cached{}
	get := func(days int) cached {
		now := time.Now().UTC()
		date := now.Format(time.DateOnly)
		lock.Lock()
		defer lock.Unlock()
		entry := cache[days]
		if entry.Date != date || now.Sub(entry.GeneratedAt) >= 30*time.Second {
			entry = cached{GeneratedAt: now, Date: date, Spots: analyzeSpots(root, days, now, names, continents)}
			cache[days] = entry
		}
		return entry
	}
	mux.HandleFunc("GET /api/cluster-stats", func(w http.ResponseWriter, r *http.Request) {
		days, _ := strconv.Atoi(r.URL.Query().Get("days"))
		if days != 7 && days != 30 {
			days = 0
		}
		entry := get(days)
		// Confronto di oggi con la media dei sei giorni precedenti, sempre sull'archivio dei sette giorni.
		var compare struct {
			Today, Yesterday uint64
			Average          float64
			Days             int
		}
		if week := get(7).Spots.Days; len(week) == 8 || len(week) == 7 {
			compare.Today = week[len(week)-1].Spots
			compare.Yesterday = week[len(week)-2].Spots
			var sum uint64
			for _, day := range week[:len(week)-1] {
				sum += day.Spots
			}
			compare.Days = len(week) - 1
			compare.Average = float64(sum) / float64(compare.Days)
		}
		report := struct {
			GeneratedAt time.Time
			Date        string
			Period      int
			Spots       spotsReport
			Compare     any
		}{entry.GeneratedAt, entry.Date, days, entry.Spots, compare}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "public, max-age=15")
		json.NewEncoder(w).Encode(report)
	})
}
