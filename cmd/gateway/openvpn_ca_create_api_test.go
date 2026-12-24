package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

func TestCreateOpenVPNCARequest_Normalize(t *testing.T) {
	ok := createOpenVPNCAAPIRequest{Name: " Main ", AgentID: "a", KeyType: "rsa", ValidityDays: 700, Country: "de"}
	if problem := ok.normalize(); problem != "" {
		t.Fatal(problem)
	}
	if ok.Name != "Main" || ok.CommonName != "Main" || ok.DaysValid != 700 || ok.KeySize != 4096 || ok.Country != "DE" {
		t.Errorf("got %+v", ok)
	}
	for name, change := range map[string]func(*createOpenVPNCAAPIRequest){
		"no site":    func(r *createOpenVPNCAAPIRequest) { r.AgentID = "" },
		"ecdsa":      func(r *createOpenVPNCAAPIRequest) { r.KeyType = "ecdsa" },
		"key size":   func(r *createOpenVPNCAAPIRequest) { r.KeySize = 384 },
		"validity":   func(r *createOpenVPNCAAPIRequest) { r.DaysValid = -1 },
		"country":    func(r *createOpenVPNCAAPIRequest) { r.Country = "Germany" },
		"line break": func(r *createOpenVPNCAAPIRequest) { r.Organization = "a\nb" },
	} {
		req := createOpenVPNCAAPIRequest{Name: "Main", AgentID: "a"}
		change(&req)
		if req.normalize() == "" {
			t.Errorf("%s: accepted", name)
		}
	}
}

func TestHandleCreateOpenVPNCA(t *testing.T) {
	create := func(g *Gateway) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		g.HandleCreateOpenVPNCA(w, httptest.NewRequest(http.MethodPost, "/",
			strings.NewReader(`{"name":"Main","agent_id":"site","validity_days":700,"country":"DE"}`)))
		return w
	}
	caPEM, caKey := newTestCACov(t)
	newGateway := func(reply map[string]interface{}) (*Gateway, sqlmock.Sqlmock, <-chan map[string]interface{}) {
		g, mock := newIPSecPKITestGateway(t)
		g.agents = map[string]*AgentConnection{}
		mock.ExpectQuery(`FROM openvpn_certificate_authorities`).WillReturnRows(sqlmock.NewRows([]string{"id"}))
		return g, mock, answerServiceCommands(t, g, "site", reply)
	}

	g, _, _ := newGateway(map[string]interface{}{"success": false, "error": "no openssl"})
	if w := create(g); w.Code != http.StatusBadGateway || !strings.Contains(w.Body.String(), "no openssl") {
		t.Errorf("failure of the site: %d %s", w.Code, w.Body.String())
	}

	g, mock, sent := newGateway(map[string]interface{}{"success": true,
		"result": map[string]interface{}{"ca_cert": caPEM, "ca_key": caKey}})
	g.agentKeyManager = NewAgentKeyManager(nil, "test-master-key")
	mock.ExpectQuery(`INSERT INTO openvpn_certificate_authorities`).
		WillReturnError(sqlmock.ErrCancelled)
	if w := create(g); w.Code != http.StatusInternalServerError || strings.Contains(w.Body.String(), "PRIVATE KEY") {
		t.Errorf("not stored: %d %s", w.Code, w.Body.String())
	}
	if data := <-sent; data["days_valid"] != float64(700) || data["country"] != "DE" {
		t.Errorf("sent %v", data)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}

	req := createOpenVPNCAAPIRequest{Name: "Main", AgentID: "site", KeySize: 4096}
	row, err := g.openVPNCAFromAgent(&req, &GatewayMessage{Data: map[string]interface{}{
		"result": map[string]interface{}{"ca_cert": caPEM, "ca_key": caKey}}})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(row.CAKeyEncrypted, "PRIVATE KEY") || row.CommonName != parseCertificatePEM(caPEM).Subject.CommonName {
		t.Errorf("row %+v", row)
	}
}
