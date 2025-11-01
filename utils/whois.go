package utils

import (
	"log"
	"strings"
	"time"

	"github.com/likexian/whois"
)

type WhoisData struct {
	NameServer     string
	Owner          string
	AdminEmail     string
	ExpirationDate string
}

func GetWhois(host string) WhoisData {
	result, err := whois.Whois(host)
	if err != nil {
		log.Fatal(err)
	}

	lines := strings.Split(string(result), "\n")
	fields := make(map[string]string)
	for _, field := range lines {
		if strings.Contains(field, ":") {
			parts := strings.SplitN(field, ":", 2)
			k := strings.TrimSpace(parts[0])
			v := strings.TrimSpace(parts[1])
			fields[k] = v
		}
	}

	expires, err := time.Parse("20060102", fields["expires"])
	if err != nil {
		log.Fatal(err)
	}

	return WhoisData{
		NameServer:     fields["domain"],
		Owner:          fields["owner"],
		AdminEmail:     fields["e-mail"],
		ExpirationDate: expires.Format("02-01-2006"),
	}
}
