package main

// Unit tests for applyConnectTokenOwner (connect_token_owner.go): a token with
// an owner assigns the enrolled peer to that user, router-mode tokens and
// tokens without an owner leave the peer alone. g.agents is an empty map, so
// the background network-access sync touches no agent and no DB.

import (
	"context"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

const connectOwnerUpdateSQL = `UPDATE wireguard_peers SET user_id = \$1, updated_at = NOW\(\) WHERE id = \$2`

func newConnectOwnerGateway(t *testing.T) (*Gateway, sqlmock.Sqlmock) {
	t.Helper()
	g, mock := newConnectEnrollGateway(t)
	g.agents = map[string]*AgentConnection{}
	return g, mock
}

func TestConnectTokenOwner_AssignsPeerToTokenUser(t *testing.T) {
	t.Parallel()
	g, mock := newConnectOwnerGateway(t)
	mock.ExpectExec(connectOwnerUpdateSQL).
		WithArgs("u1", 99).
		WillReturnResult(sqlmock.NewResult(0, 1))

	g.applyConnectTokenOwner(context.Background(), 99, &ConnectEnrollmentToken{UserID: "u1"})

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}

func TestConnectTokenOwner_SkipsRouterModeAndNoOwner(t *testing.T) {
	t.Parallel()
	cases := map[string]*ConnectEnrollmentToken{
		"router mode": {UserID: "u1", RouterMode: true},
		"no owner":    {UserID: ""},
	}
	for name, tok := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			g, mock := newConnectOwnerGateway(t)
			// Queued but must stay unmet: the UPDATE may not run.
			mock.ExpectExec(connectOwnerUpdateSQL).
				WillReturnResult(sqlmock.NewResult(0, 1))

			g.applyConnectTokenOwner(context.Background(), 99, tok)

			if err := mock.ExpectationsWereMet(); err == nil {
				t.Error("peer owner UPDATE ran, but must not for this token")
			}
		})
	}
}
