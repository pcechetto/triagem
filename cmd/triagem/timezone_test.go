package main

import (
	"errors"
	"testing"
	"time"
)

func TestLocalZone(t *testing.T) {
	noLink := func(string) (string, error) { return "", errors.New("no link") }
	link := func(target string) func(string) (string, error) {
		return func(string) (string, error) { return target, nil }
	}
	env := func(vars map[string]string) func(string) (string, bool) {
		return func(k string) (string, bool) { v, ok := vars[k]; return v, ok }
	}
	local := time.Local.String() // "Local", or the name in TZ when the test runs with one
	cases := []struct {
		name     string
		env      map[string]string
		readlink func(string) (string, error)
		want     string
	}{
		{"Linux link", nil, link("/usr/share/zoneinfo/America/Sao_Paulo"), "America/Sao_Paulo"},
		{"macOS link", nil, link("/var/db/timezone/zoneinfo/Europe/Lisbon"), "Europe/Lisbon"},
		{"posix prefix", nil, link("/usr/share/zoneinfo/posix/Asia/Tokyo"), "Asia/Tokyo"},
		{"TZ wins over the link", map[string]string{"TZ": "America/New_York"}, link("/usr/share/zoneinfo/Europe/Lisbon"), "America/New_York"},
		{"TZ with colon", map[string]string{"TZ": ":Europe/Berlin"}, noLink, "Europe/Berlin"},
		{"empty TZ is UTC", map[string]string{"TZ": ""}, link("/usr/share/zoneinfo/Europe/Lisbon"), "UTC"},
		{"TZ that is not an IANA name", map[string]string{"TZ": "BRT3"}, link("/usr/share/zoneinfo/Europe/Lisbon"), local},
		{"link outside zoneinfo", nil, link("/etc/zones/custom"), local},
		{"no TZ and no link (Windows)", nil, noLink, local},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := localZone(env(c.env), c.readlink).String(); got != c.want {
				t.Errorf("zone %q, want %q", got, c.want)
			}
		})
	}
}

func TestTimezoneFlag(t *testing.T) {
	loc, err := timezone("Asia/Tokyo")
	if err != nil || loc.String() != "Asia/Tokyo" {
		t.Fatalf("timezone(Asia/Tokyo) = %v, %v", loc, err)
	}
	if _, err := timezone("Mars/Olympus"); err == nil {
		t.Error("invalid zone accepted")
	}
	at := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	if got := at.In(loc).Format("15:04"); got != "21:00" {
		t.Errorf("12:00 UTC in Asia/Tokyo = %s, want 21:00", got)
	}
	if local, err := timezone(""); err != nil || local == nil {
		t.Fatalf("timezone(\"\") = %v, %v", local, err)
	}
}
