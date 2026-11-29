package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSummarizeCountries(t *testing.T) {
	users := []countryUser{
		{Call: "IU3AAA", DXCC: 248, Years: []int{2026}},
		{Call: "IU3BBB", DXCC: 248, Years: []int{2026, 2027}},
		{Call: "F1CCC", DXCC: 227, Years: []int{2027}},
		{Call: "XX1ZZZ", Years: []int{2027}},
	}
	all := summarizeCountries(users, 0)
	if all.Operators != 4 || all.Countries != 2 || len(all.Years) != 2 || all.Years[0] != 2027 {
		t.Fatalf("da sempre: %+v", all)
	}
	if all.Items[0] != (countryCount{DXCC: 248, Count: 2}) || all.Items[1] != (countryCount{DXCC: 227, Count: 1}) {
		t.Fatalf("ordine: %+v", all.Items)
	}
	y := summarizeCountries(users, 2027)
	if y.Operators != 3 || y.Countries != 2 || y.Items[0].DXCC != 227 && y.Items[0].Count != 1 {
		t.Fatalf("2027: %+v", y)
	}
	if none := summarizeCountries(users, 2030); none.Operators != 0 || none.Countries != 0 || none.Items == nil {
		t.Fatalf("anno vuoto: %+v", none)
	}
	if empty := summarizeCountries(nil, 0); empty.Years == nil || empty.Items == nil {
		t.Fatal("senza dati devono restare elenchi vuoti, non null")
	}
}

func TestReadCountryUsersIgnoresBrokenFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "dxregia-countries.json")
	if readCountryUsers(path) != nil {
		t.Fatal("file assente")
	}
	os.WriteFile(path, []byte("{non json"), 0o600)
	if readCountryUsers(path) != nil {
		t.Fatal("file rotto")
	}
	os.WriteFile(path, []byte(`{"At":1,"Users":[{"Call":"IU3AAA","DXCC":248,"First":1,"Last":2,"Years":[2026]}]}`), 0o600)
	if users := readCountryUsers(path); len(users) != 1 || users[0].DXCC != 248 {
		t.Fatalf("lettura: %+v", users)
	}
}
