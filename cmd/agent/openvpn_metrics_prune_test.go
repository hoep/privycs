package main

import "testing"

// A deleted interface has no config file; discovery only walks existing files,
// so it must be pruned explicitly or the collector polls it until restart.
func TestOpenVPNMetricsCollector_PrunesDeletedInterfaces(t *testing.T) {
	c := uc7OvpnMetricsNewCollector()
	c.interfaces["ovpn-office"] = &OpenVPNInterfaceState{Name: "ovpn-office"}
	c.interfaces["ovpn-old"] = &OpenVPNInterfaceState{Name: "ovpn-old"}

	c.mutex.Lock()
	c.pruneDeletedInterfaces(map[string]bool{"ovpn-office": true})
	c.mutex.Unlock()

	if _, ok := c.interfaces["ovpn-old"]; ok {
		t.Error("interface without config file must be removed")
	}
	if _, ok := c.interfaces["ovpn-office"]; !ok {
		t.Error("interface with config file must be kept")
	}
}

func TestOpenVPNMetricsCollector_PrunesAllWhenNoConfigs(t *testing.T) {
	c := uc7OvpnMetricsNewCollector()
	c.interfaces["ovpn-old"] = &OpenVPNInterfaceState{Name: "ovpn-old"}
	c.mutex.Lock()
	c.pruneDeletedInterfaces(map[string]bool{})
	c.mutex.Unlock()
	if len(c.interfaces) != 0 {
		t.Errorf("want no tracked interfaces, got %d", len(c.interfaces))
	}
}
