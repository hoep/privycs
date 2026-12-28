package main

import (
	"errors"
	"fmt"
	"slices"
)

// checkExpertOptions validates the options of the expert form. They used to be
// dropped without a word: the interface was created with the defaults.
func (req *CreateIPSecInterfaceRequest) checkExpertOptions() error {
	for _, port := range []int{req.LocalPort, req.RemotePort} {
		if port != 0 && port != 500 {
			return errors.New("the IKE ports cannot be changed: strongSwan uses UDP 500 and 4500 for all interfaces of a site")
		}
	}
	for _, a := range []struct {
		name    string
		value   **string
		allowed []string
	}{
		{"start_action", &req.StartAction, []string{"none", "trap", "start"}},
		{"close_action", &req.CloseAction, []string{"none", "trap", "restart"}},
		{"dpd_action", &req.DPDAction, []string{"none", "clear", "trap", "restart"}},
	} {
		v := ptrToString(*a.value)
		if v == "" {
			*a.value = nil
		} else if !slices.Contains(a.allowed, v) {
			return fmt.Errorf("invalid %s: %s", a.name, v)
		}
	}
	// swanctl has one timer for the IKE SA, rekey_time; the site sets it
	// from ike_lifetime.
	if ptrToString(req.RekeyTime) != "" {
		if ptrToString(req.IKELifetime) != "" && *req.IKELifetime != *req.RekeyTime {
			return errors.New("IKE lifetime and rekey time are the same setting; fill in only one of them")
		}
		req.IKELifetime = req.RekeyTime
	}
	return nil
}

// addIPSecActions puts the stored actions into a start or restart command.
func addIPSecActions(data map[string]interface{}, iface *IPSecInterface) {
	for name, value := range map[string]*string{
		"start_action": iface.StartAction, "close_action": iface.CloseAction, "dpd_action": iface.DPDAction,
	} {
		if value != nil {
			data[name] = *value
		}
	}
}
