package main

import (
	"os"
	"strings"
	"time"
)

// timezone returns the location for the times in summary.md: the --timezone
// value, if given, or the machine's zone.
func timezone(flag string) (*time.Location, error) {
	if flag != "" {
		return time.LoadLocation(flag)
	}
	return localZone(os.LookupEnv, os.Readlink), nil
}

// localZone returns the machine's zone, the same one Go uses for time.Local, but
// with its IANA name, so the summary shows "America/Sao_Paulo" and not "Local".
// As in POSIX, TZ wins when set (empty means UTC); otherwise the name comes from
// the /etc/localtime link, which Linux, WSL and macOS point to .../zoneinfo/<name>.
// Without a name (Windows, a TZ that is not an IANA name, or a container without
// /etc/localtime), it returns time.Local as is.
func localZone(lookupEnv func(string) (string, bool), readlink func(string) (string, error)) *time.Location {
	if tz, set := lookupEnv("TZ"); set {
		name := strings.TrimPrefix(tz, ":")
		if name == "" {
			return time.UTC
		}
		if loc, err := time.LoadLocation(name); err == nil {
			return loc
		}
		return time.Local
	}
	if target, err := readlink("/etc/localtime"); err == nil {
		if i := strings.LastIndex(target, "zoneinfo/"); i >= 0 {
			name := target[i+len("zoneinfo/"):]
			name = strings.TrimPrefix(strings.TrimPrefix(name, "posix/"), "right/")
			if loc, err := time.LoadLocation(name); err == nil {
				return loc
			}
		}
	}
	return time.Local
}
