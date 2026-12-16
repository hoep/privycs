package main

import (
	"os"
	"regexp"
	"strconv"
	"testing"
	"time"
)

// The write budget must outlast the longest site wait and stay below nginx,
// or nginx answers 502 (server dropped the response) or 504 (nginx gave up).
func TestGatewayWriteTimeout_BetweenSiteWaitAndNginx(t *testing.T) {
	raw, err := os.ReadFile("../../install.sh")
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`proxy_read_timeout (\d+)s;`).FindSubmatch(raw)
	if m == nil {
		t.Fatal("install.sh sets no /api/ read timeout")
	}
	secs, _ := strconv.Atoi(string(m[1]))
	nginx := time.Duration(secs) * time.Second
	if gatewayWriteTimeout <= 300*time.Second || gatewayWriteTimeout >= nginx {
		t.Fatalf("write timeout %v must be above 300s and below nginx's %v", gatewayWriteTimeout, nginx)
	}
}
