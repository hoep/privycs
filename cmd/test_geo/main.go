package main

import (
	"fmt"
	"log"
	"net"

	"github.com/oschwald/geoip2-golang"
)

func main() {
	db, err := geoip2.Open("/opt/privycs/data/geolocation/GeoLite2-City.mmdb")
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = db.Close() }()

	ips := []string{"151.95.152.239", "45.33.233.133"}

	for _, ipStr := range ips {
		ip := net.ParseIP(ipStr)
		record, err := db.City(ip)
		if err != nil {
			fmt.Printf("%s: ERROR - %v\n", ipStr, err)
			continue
		}

		fmt.Printf("%s:\n", ipStr)
		fmt.Printf("  Country: %s (%s)\n", record.Country.Names["en"], record.Country.IsoCode)
		fmt.Printf("  City: %s\n", record.City.Names["en"])
		fmt.Printf("  Coordinates: %.4f, %.4f\n", record.Location.Latitude, record.Location.Longitude)
		fmt.Printf("\n")
	}
}
