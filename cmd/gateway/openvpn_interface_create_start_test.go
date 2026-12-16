package main

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"
)

type recordedCommand struct {
	command string
	args    map[string]interface{}
}

// fakeAgentSender records the commands and fails the one named failOn.
func fakeAgentSender(failOn string, calls *[]recordedCommand) agentCommandFunc {
	return func(agentID, command string, args map[string]interface{}, _ time.Duration) (map[string]interface{}, error) {
		*calls = append(*calls, recordedCommand{command, args})
		if command == failOn {
			return nil, errors.New("agent command failed: boom")
		}
		return map[string]interface{}{"success": true}, nil
	}
}

type fakeStatusRepo struct{ statuses []string }

func (f *fakeStatusRepo) UpdateStatus(_ context.Context, _ int, status string, _ *int) error {
	f.statuses = append(f.statuses, status)
	return nil
}

func newCreatedOpenVPN() *OpenVPNInterface {
	iface := &OpenVPNInterface{}
	iface.ID = 7
	iface.AgentID = "site-1"
	iface.InterfaceName = "ovpn-new"
	iface.Status = "inactive"
	return iface
}

func TestBringUpNewOpenVPNInterface_StartsThenEnables(t *testing.T) {
	var calls []recordedCommand
	repo := &fakeStatusRepo{}
	created := newCreatedOpenVPN()

	if err := bringUpNewOpenVPNInterface(context.Background(), fakeAgentSender("", &calls), repo, created); err != nil {
		t.Fatal(err)
	}
	if len(calls) != 2 || calls[0].command != "openvpn_start" || calls[1].command != "openvpn_set_autostart" {
		t.Fatalf("want start then set_autostart, got %+v", calls)
	}
	if calls[1].args["autostart"] != true || calls[1].args["interface_name"] != "ovpn-new" {
		t.Fatalf("set_autostart args wrong: %v", calls[1].args)
	}
	if created.Status != "active" || !reflect.DeepEqual(repo.statuses, []string{"active"}) {
		t.Fatalf("status not recorded: %q %v", created.Status, repo.statuses)
	}
}

func TestBringUpNewOpenVPNInterface_StartFails(t *testing.T) {
	var calls []recordedCommand
	repo := &fakeStatusRepo{}
	created := newCreatedOpenVPN()

	err := bringUpNewOpenVPNInterface(context.Background(), fakeAgentSender("openvpn_start", &calls), repo, created)
	if err == nil || !strings.Contains(err.Error(), "could not be started") {
		t.Fatalf("want a start error, got %v", err)
	}
	if len(calls) != 1 || created.Status != "inactive" || len(repo.statuses) != 0 {
		t.Fatalf("nothing may follow a failed start: calls=%+v status=%q", calls, created.Status)
	}
}

func TestBringUpNewOpenVPNInterface_EnableFails(t *testing.T) {
	var calls []recordedCommand
	created := newCreatedOpenVPN()

	err := bringUpNewOpenVPNInterface(context.Background(), fakeAgentSender("openvpn_set_autostart", &calls), &fakeStatusRepo{}, created)
	if err == nil || !strings.Contains(err.Error(), "not enabled to start at boot") {
		t.Fatalf("want an enable error, got %v", err)
	}
	if created.Status != "active" {
		t.Fatalf("the started interface must stay active, got %q", created.Status)
	}
}

func TestOpenVPNCreateResponse_Warning(t *testing.T) {
	iface := OpenVPNInterfaceResponse{}
	if got := openvpnCreateResponse(iface, ""); !reflect.DeepEqual(got, iface) {
		t.Fatalf("without a warning the interface is returned as is, got %T", got)
	}
	body, ok := openvpnCreateResponse(iface, "could not be started").(map[string]interface{})
	if !ok || body["warning"] != "could not be started" {
		t.Fatalf("warning missing: %v", body)
	}
}
