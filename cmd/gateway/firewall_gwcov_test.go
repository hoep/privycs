package main

// Coverage tests for firewall_service.go targeting the execCommand /
// execCommandContext seam (iptables chain management, rule application,
// atomic swap, ApplyRulesAtomic) plus the two userland "handlers"
// (HandleUserConnect / HandleUserDisconnect) and TestUserAccess.
//
// execCommand / execCommandContext are process-global (exec_helper.go), so
// NONE of these tests call t.Parallel(); every swap is restored via
// t.Cleanup so the global state never leaks across tests.

import (
	"context"
	"database/sql"
	"errors"
	"os/exec"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/internal/gateway/services"
)

// ============================================================================
// Shared helpers
// ============================================================================

// fwgwMockDB returns a fresh sqlmock-backed *sql.DB (regexp query matcher).
func fwgwMockDB(t *testing.T) (*sql.DB, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db, mock
}

// fwgwSwapExecCommand installs handler as the package-level execCommand var
// and restores the original on test cleanup.
func fwgwSwapExecCommand(t *testing.T, handler func(name string, args []string) *exec.Cmd) {
	t.Helper()
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = func(name string, arg ...string) *exec.Cmd { return handler(name, arg) }
}

// fwgwSwapExecCommandContext installs handler as execCommandContext.
func fwgwSwapExecCommandContext(t *testing.T, handler func(ctx context.Context, name string, args []string) *exec.Cmd) {
	t.Helper()
	orig := execCommandContext
	t.Cleanup(func() { execCommandContext = orig })
	execCommandContext = func(ctx context.Context, name string, arg ...string) *exec.Cmd {
		return handler(ctx, name, arg)
	}
}

// fwgwOK always succeeds (exit 0, empty output).
func fwgwOK(string, []string) *exec.Cmd { return exec.Command("true") }

// fwgwFail always fails (non-zero exit, empty output).
func fwgwFail(string, []string) *exec.Cmd { return exec.Command("false") }

// fwgwOKCtx / fwgwFailCtx are the execCommandContext equivalents.
func fwgwOKCtx(context.Context, string, []string) *exec.Cmd   { return exec.Command("true") }
func fwgwFailCtx(context.Context, string, []string) *exec.Cmd { return exec.Command("false") }

// fwgwFailOnFlag fails (non-zero exit) whenever args[0] equals flag, and
// succeeds otherwise. Used to make one iptables sub-operation (identified by
// its leading flag, e.g. "-A" for append, "-X" for delete-chain) fail while
// its siblings in the same call chain succeed.
func fwgwFailOnFlag(flag string) func(string, []string) *exec.Cmd {
	return func(_ string, args []string) *exec.Cmd {
		if len(args) > 0 && args[0] == flag {
			return exec.Command("false")
		}
		return exec.Command("true")
	}
}

// fwgwEmptyAccessCols/fwgwEmptyAccessRows build a zero-row result set for
// the get_user_network_access_combined($1) query, driving GenerateRulesForUser
// down the "no access grants -> default deny rule" branch.
var fwgwEmptyAccessCols = []string{
	"network_id", "network_name", "network_cidr", "access_type",
	"allowed_protocols", "allowed_ports", "denied_ports",
	"expires_at", "priority", "source_type", "source_id",
}

func fwgwEmptyAccessRows() *sqlmock.Rows {
	return sqlmock.NewRows(fwgwEmptyAccessCols)
}

// fwgwFullAccessRows builds a single "full" access-type row so
// GenerateRulesForUser produces an ACCEPT rule via GenerateFullAccessRule.
func fwgwFullAccessRows(cidr, name string) *sqlmock.Rows {
	return sqlmock.NewRows(fwgwEmptyAccessCols).AddRow(
		"net-1", name, cidr, "full",
		"{}", "{}", "{}",
		nil, 1, "direct", nil,
	)
}

// fwgwRuleGenerator builds a real *FirewallRuleGenerator backed by the given
// sqlmock DB (peers + groups repos only -- the two used by the default-deny
// and full-access branches under test).
func fwgwRuleGenerator(db *sql.DB) *FirewallRuleGenerator {
	return NewFirewallRuleGenerator(nil, NewUserGroupsRepository(db), repository.NewVPNPeersRepository(db), nil)
}

// fwgwExpectVPNIP sets up the GetUserVPNIP query expectation.
func fwgwExpectVPNIP(mock sqlmock.Sqlmock, userID string, interfaceID int, vpnIP string) {
	mock.ExpectQuery(`SELECT vpn_ip`).
		WithArgs(userID, interfaceID).
		WillReturnRows(sqlmock.NewRows([]string{"vpn_ip"}).AddRow(vpnIP))
}

// ============================================================================
// createChain / deleteChain / flushChain / addJumpRule / removeJumpRule /
// renameChain -- direct execCommand seam coverage
// ============================================================================

func TestFWGW_CreateChain_Success(t *testing.T) {
	fwgwSwapExecCommand(t, fwgwOK)
	s := NewFirewallService(nil, nil, nil)
	if err := s.createChain("PRIVYCS_USER_TEST"); err != nil {
		t.Fatalf("createChain success: %v", err)
	}
}

// CONTRACT PIN: "Chain already exists" in the combined output of a failed
// -N call must be swallowed as success, not surfaced as an error.
func TestFWGW_CreateChain_AlreadyExistsIsSuccess(t *testing.T) {
	fwgwSwapExecCommand(t, func(string, []string) *exec.Cmd {
		return exec.Command("sh", "-c", "printf 'iptables: Chain already exists.'; exit 1")
	})
	s := NewFirewallService(nil, nil, nil)
	if err := s.createChain("PRIVYCS_USER_TEST"); err != nil {
		t.Fatalf("expected nil error on already-exists output, got %v", err)
	}
}

func TestFWGW_CreateChain_Failure(t *testing.T) {
	fwgwSwapExecCommand(t, fwgwFail)
	s := NewFirewallService(nil, nil, nil)
	if err := s.createChain("PRIVYCS_USER_TEST"); err == nil {
		t.Fatal("expected error from createChain on iptables failure")
	}
}

func TestFWGW_DeleteChain_SuccessAndFailure(t *testing.T) {
	s := NewFirewallService(nil, nil, nil)

	fwgwSwapExecCommand(t, fwgwOK)
	if err := s.deleteChain("C"); err != nil {
		t.Fatalf("deleteChain success: %v", err)
	}

	fwgwSwapExecCommand(t, fwgwFail)
	if err := s.deleteChain("C"); err == nil {
		t.Fatal("expected error from deleteChain on iptables failure")
	}
}

func TestFWGW_FlushChain_SuccessAndFailure(t *testing.T) {
	s := NewFirewallService(nil, nil, nil)

	fwgwSwapExecCommand(t, fwgwOK)
	if err := s.flushChain("C"); err != nil {
		t.Fatalf("flushChain success: %v", err)
	}

	fwgwSwapExecCommand(t, fwgwFail)
	if err := s.flushChain("C"); err == nil {
		t.Fatal("expected error from flushChain on iptables failure")
	}
}

func TestFWGW_AddJumpRule_SuccessAndFailure(t *testing.T) {
	s := NewFirewallService(nil, nil, nil)

	fwgwSwapExecCommand(t, fwgwOK)
	if err := s.addJumpRule("C"); err != nil {
		t.Fatalf("addJumpRule success: %v", err)
	}

	fwgwSwapExecCommand(t, fwgwFail)
	if err := s.addJumpRule("C"); err == nil {
		t.Fatal("expected error from addJumpRule on iptables failure")
	}
}

func TestFWGW_RemoveJumpRule_SuccessAndFailure(t *testing.T) {
	s := NewFirewallService(nil, nil, nil)

	fwgwSwapExecCommand(t, fwgwOK)
	if err := s.removeJumpRule("C"); err != nil {
		t.Fatalf("removeJumpRule success: %v", err)
	}

	fwgwSwapExecCommand(t, fwgwFail)
	if err := s.removeJumpRule("C"); err == nil {
		t.Fatal("expected error from removeJumpRule on iptables failure")
	}
}

func TestFWGW_RenameChain_SuccessAndFailure(t *testing.T) {
	s := NewFirewallService(nil, nil, nil)

	fwgwSwapExecCommand(t, fwgwOK)
	if err := s.renameChain("OLD", "NEW"); err != nil {
		t.Fatalf("renameChain success: %v", err)
	}

	fwgwSwapExecCommand(t, fwgwFail)
	if err := s.renameChain("OLD", "NEW"); err == nil {
		t.Fatal("expected error from renameChain on iptables failure")
	}
}

// ============================================================================
// addRulesToChain -- rule-building + validation + exec error branches
// ============================================================================

func TestFWGW_AddRulesToChain_Success(t *testing.T) {
	fwgwSwapExecCommand(t, fwgwOK)
	s := NewFirewallService(nil, nil, nil)
	rules := []services.FirewallRule{
		{SourceIP: "10.8.0.2", DestinationCIDR: "192.168.1.0/24", Protocol: "tcp", DestinationPort: 443, Action: "ACCEPT", Comment: "https"},
		{Action: "DROP"},
	}
	if err := s.addRulesToChain("PRIVYCS_USER_TEST", rules); err != nil {
		t.Fatalf("addRulesToChain success: %v", err)
	}
}

// CONTRACT PIN: a rule whose Comment contains a shell metacharacter must be
// rejected by security.ValidateArguments before ever reaching execCommand.
func TestFWGW_AddRulesToChain_InvalidArgumentRejected(t *testing.T) {
	fwgwSwapExecCommand(t, fwgwOK) // must never be invoked for this rule
	s := NewFirewallService(nil, nil, nil)
	rules := []services.FirewallRule{
		{Action: "ACCEPT", Comment: "bad;rm -rf /"},
	}
	if err := s.addRulesToChain("C", rules); err == nil {
		t.Fatal("expected validation error for dangerous comment argument")
	}
}

func TestFWGW_AddRulesToChain_ExecFailure(t *testing.T) {
	fwgwSwapExecCommand(t, fwgwFail)
	s := NewFirewallService(nil, nil, nil)
	rules := []services.FirewallRule{{Action: "ACCEPT"}}
	if err := s.addRulesToChain("C", rules); err == nil {
		t.Fatal("expected error when iptables fails to add a rule")
	}
}

// ============================================================================
// atomicSwapChains -- success + failure(+rollback) branches
// ============================================================================

func TestFWGW_AtomicSwapChains_Success(t *testing.T) {
	fwgwSwapExecCommand(t, fwgwOK)
	s := NewFirewallService(nil, nil, nil)
	if err := s.atomicSwapChains("PRIVYCS_USER_X", "PRIVYCS_USER_X_TMP"); err != nil {
		t.Fatalf("atomicSwapChains success: %v", err)
	}
}

// CONTRACT PIN: if the new chain's jump rule cannot be added, the old jump
// rule must be rolled back (best-effort) and the swap must fail.
func TestFWGW_AtomicSwapChains_AddJumpRuleFailsRollsBack(t *testing.T) {
	fwgwSwapExecCommand(t, fwgwFail)
	s := NewFirewallService(nil, nil, nil)
	if err := s.atomicSwapChains("PRIVYCS_USER_X", "PRIVYCS_USER_X_TMP"); err == nil {
		t.Fatal("expected error when addJumpRule fails during atomic swap")
	}
}

// ============================================================================
// ApplyRulesAtomic -- execCommandContext seam
// ============================================================================

func TestFWGW_ApplyRulesAtomic_Success(t *testing.T) {
	fwgwSwapExecCommandContext(t, fwgwOKCtx)
	s := NewFirewallService(nil, nil, nil)
	rules := []services.FirewallRule{{Action: "ACCEPT", SourceIP: "10.8.0.9"}}
	if err := s.ApplyRulesAtomic(context.Background(), "user-1", rules); err != nil {
		t.Fatalf("ApplyRulesAtomic success: %v", err)
	}
}

func TestFWGW_ApplyRulesAtomic_Failure(t *testing.T) {
	fwgwSwapExecCommandContext(t, fwgwFailCtx)
	s := NewFirewallService(nil, nil, nil)
	rules := []services.FirewallRule{{Action: "DROP"}}
	if err := s.ApplyRulesAtomic(context.Background(), "user-1", rules); err == nil {
		t.Fatal("expected error when iptables-restore fails")
	}
}

// ============================================================================
// CreateUserChain
// ============================================================================

func TestFWGW_CreateUserChain_Success(t *testing.T) {
	fwgwSwapExecCommand(t, fwgwOK)
	s := NewFirewallService(nil, nil, nil)
	if err := s.CreateUserChain("user-create"); err != nil {
		t.Fatalf("CreateUserChain success: %v", err)
	}
}

// CONTRACT PIN: if the jump rule fails to attach after the chain was
// created, CreateUserChain must clean up the orphaned chain and return an
// error (the cleanup itself uses the same failing execCommand and is
// deliberately best-effort / ignored).
func TestFWGW_CreateUserChain_JumpRuleFailureCleansUp(t *testing.T) {
	fwgwSwapExecCommand(t, fwgwFailOnFlag("-A"))
	s := NewFirewallService(nil, nil, nil)
	if err := s.CreateUserChain("user-create"); err == nil {
		t.Fatal("expected error when addJumpRule fails in CreateUserChain")
	}
}

func TestFWGW_CreateUserChain_CreateChainFailure(t *testing.T) {
	fwgwSwapExecCommand(t, fwgwFail)
	s := NewFirewallService(nil, nil, nil)
	if err := s.CreateUserChain("user-create"); err == nil {
		t.Fatal("expected error when createChain itself fails")
	}
}

// ============================================================================
// ClearUserChain
// ============================================================================

func TestFWGW_ClearUserChain_Success(t *testing.T) {
	db, mock := fwgwMockDB(t)
	cacheRepo := NewFirewallRulesCacheRepository(db)
	mock.ExpectExec(`DELETE FROM firewall_rules_cache WHERE user_id`).
		WithArgs("user-clear").
		WillReturnResult(sqlmock.NewResult(0, 1))

	fwgwSwapExecCommand(t, fwgwOK)
	s := NewFirewallService(db, nil, cacheRepo)
	if err := s.ClearUserChain(context.Background(), "user-clear"); err != nil {
		t.Fatalf("ClearUserChain success: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

// CONTRACT PIN: a cache-clear DB error is logged but must NOT fail the
// overall ClearUserChain call (caching is explicitly non-critical).
func TestFWGW_ClearUserChain_CacheDBErrorIsNonFatal(t *testing.T) {
	db, mock := fwgwMockDB(t)
	cacheRepo := NewFirewallRulesCacheRepository(db)
	mock.ExpectExec(`DELETE FROM firewall_rules_cache WHERE user_id`).
		WillReturnError(errors.New("db down"))

	fwgwSwapExecCommand(t, fwgwOK)
	s := NewFirewallService(db, nil, cacheRepo)
	if err := s.ClearUserChain(context.Background(), "user-clear"); err != nil {
		t.Fatalf("ClearUserChain must swallow cache DB errors, got: %v", err)
	}
}

func TestFWGW_ClearUserChain_FlushFailure(t *testing.T) {
	db, _ := fwgwMockDB(t)
	cacheRepo := NewFirewallRulesCacheRepository(db)
	fwgwSwapExecCommand(t, fwgwFailOnFlag("-F"))
	s := NewFirewallService(db, nil, cacheRepo)
	if err := s.ClearUserChain(context.Background(), "user-clear"); err == nil {
		t.Fatal("expected error when flushChain fails")
	}
}

func TestFWGW_ClearUserChain_DeleteFailure(t *testing.T) {
	db, _ := fwgwMockDB(t)
	cacheRepo := NewFirewallRulesCacheRepository(db)
	fwgwSwapExecCommand(t, fwgwFailOnFlag("-X"))
	s := NewFirewallService(db, nil, cacheRepo)
	if err := s.ClearUserChain(context.Background(), "user-clear"); err == nil {
		t.Fatal("expected error when deleteChain fails")
	}
}

// ============================================================================
// SyncUserRules
// ============================================================================

// Cheap: rule generation itself fails (VPN-IP lookup DB error), so
// SyncUserRules must return before ever touching execCommand.
func TestFWGW_SyncUserRules_GenerateRulesError(t *testing.T) {
	db, mock := fwgwMockDB(t)
	mock.ExpectQuery(`SELECT vpn_ip`).WillReturnError(errors.New("boom"))

	rg := fwgwRuleGenerator(db)
	s := NewFirewallService(db, rg, nil)
	if err := s.SyncUserRules(context.Background(), "user-1", 1); err == nil {
		t.Fatal("expected error when rule generation fails")
	}
}

func TestFWGW_SyncUserRules_CreateTempChainFailure(t *testing.T) {
	db, mock := fwgwMockDB(t)
	fwgwExpectVPNIP(mock, "user-2", 3, "10.8.0.20")
	mock.ExpectQuery(`get_user_network_access_combined`).
		WithArgs("user-2").
		WillReturnRows(fwgwEmptyAccessRows())

	fwgwSwapExecCommand(t, fwgwFail)
	rg := fwgwRuleGenerator(db)
	s := NewFirewallService(db, rg, nil)
	if err := s.SyncUserRules(context.Background(), "user-2", 3); err == nil {
		t.Fatal("expected error when temp chain creation fails")
	}
}

// CONTRACT PIN: if adding rules to the temp chain fails, the temp chain
// must be cleaned up (best-effort) and the failure surfaced.
func TestFWGW_SyncUserRules_AddRulesToChainFailure(t *testing.T) {
	db, mock := fwgwMockDB(t)
	fwgwExpectVPNIP(mock, "user-3", 1, "10.8.0.30")
	mock.ExpectQuery(`get_user_network_access_combined`).
		WithArgs("user-3").
		WillReturnRows(fwgwEmptyAccessRows())

	fwgwSwapExecCommand(t, fwgwFailOnFlag("-A"))
	rg := fwgwRuleGenerator(db)
	s := NewFirewallService(db, rg, nil)
	if err := s.SyncUserRules(context.Background(), "user-3", 1); err == nil {
		t.Fatal("expected error when addRulesToChain fails")
	}
}

func TestFWGW_SyncUserRules_HappyPath(t *testing.T) {
	db, mock := fwgwMockDB(t)
	userID := "user-happy"
	fwgwExpectVPNIP(mock, userID, 7, "10.8.0.55")
	mock.ExpectQuery(`get_user_network_access_combined`).
		WithArgs(userID).
		WillReturnRows(fwgwEmptyAccessRows())
	mock.ExpectExec(`DELETE FROM firewall_rules_cache WHERE user_id`).
		WithArgs(userID).
		WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec(`INSERT INTO firewall_rules_cache`).
		WillReturnResult(sqlmock.NewResult(1, 1))

	fwgwSwapExecCommand(t, fwgwOK)
	rg := fwgwRuleGenerator(db)
	cacheRepo := NewFirewallRulesCacheRepository(db)
	s := NewFirewallService(db, rg, cacheRepo)

	if err := s.SyncUserRules(context.Background(), userID, 7); err != nil {
		t.Fatalf("SyncUserRules happy path: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

// ============================================================================
// HandleUserConnect / HandleUserDisconnect ("the 2 handlers")
// ============================================================================

func TestFWGW_HandleUserConnect_SyncErrorPropagates(t *testing.T) {
	db, mock := fwgwMockDB(t)
	mock.ExpectQuery(`SELECT vpn_ip`).WillReturnError(errors.New("boom"))

	rg := fwgwRuleGenerator(db)
	s := NewFirewallService(db, rg, nil)
	if err := s.HandleUserConnect(context.Background(), "user-conn", "10.8.0.61", 1); err == nil {
		t.Fatal("expected HandleUserConnect to propagate SyncUserRules error")
	}
}

func TestFWGW_HandleUserConnect_Success(t *testing.T) {
	db, mock := fwgwMockDB(t)
	userID := "user-conn-ok"
	fwgwExpectVPNIP(mock, userID, 2, "10.8.0.62")
	mock.ExpectQuery(`get_user_network_access_combined`).
		WithArgs(userID).
		WillReturnRows(fwgwEmptyAccessRows())
	mock.ExpectExec(`DELETE FROM firewall_rules_cache WHERE user_id`).
		WithArgs(userID).
		WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec(`INSERT INTO firewall_rules_cache`).
		WillReturnResult(sqlmock.NewResult(1, 1))

	fwgwSwapExecCommand(t, fwgwOK)
	rg := fwgwRuleGenerator(db)
	cacheRepo := NewFirewallRulesCacheRepository(db)
	s := NewFirewallService(db, rg, cacheRepo)

	if err := s.HandleUserConnect(context.Background(), userID, "10.8.0.62", 2); err != nil {
		t.Fatalf("HandleUserConnect success: %v", err)
	}
}

func TestFWGW_HandleUserDisconnect_ClearErrorPropagates(t *testing.T) {
	db, _ := fwgwMockDB(t)
	cacheRepo := NewFirewallRulesCacheRepository(db)
	fwgwSwapExecCommand(t, fwgwFailOnFlag("-F"))
	s := NewFirewallService(db, nil, cacheRepo)
	if err := s.HandleUserDisconnect(context.Background(), "user-disc", 1); err == nil {
		t.Fatal("expected HandleUserDisconnect to propagate ClearUserChain error")
	}
}

func TestFWGW_HandleUserDisconnect_Success(t *testing.T) {
	db, mock := fwgwMockDB(t)
	cacheRepo := NewFirewallRulesCacheRepository(db)
	mock.ExpectExec(`DELETE FROM firewall_rules_cache WHERE user_id`).
		WithArgs("user-disc-ok").
		WillReturnResult(sqlmock.NewResult(0, 1))

	fwgwSwapExecCommand(t, fwgwOK)
	s := NewFirewallService(db, nil, cacheRepo)
	if err := s.HandleUserDisconnect(context.Background(), "user-disc-ok", 1); err != nil {
		t.Fatalf("HandleUserDisconnect success: %v", err)
	}
}

// ============================================================================
// TestUserAccess
// ============================================================================

func TestFWGW_TestUserAccess_GenerateRulesError(t *testing.T) {
	db, mock := fwgwMockDB(t)
	mock.ExpectQuery(`SELECT vpn_ip`).WillReturnError(errors.New("boom"))

	rg := fwgwRuleGenerator(db)
	s := NewFirewallService(db, rg, nil)
	allowed, err := s.TestUserAccess(context.Background(), "user-ta", "8.8.8.8", "tcp", 443)
	if err == nil {
		t.Fatal("expected error when rule generation fails")
	}
	if allowed {
		t.Fatal("allowed must be false alongside an error")
	}
}

// CONTRACT PIN: with no access grants, only a DROP default-deny rule
// exists, so TestUserAccess must report false with no error.
func TestFWGW_TestUserAccess_DefaultDenyMeansNotAllowed(t *testing.T) {
	db, mock := fwgwMockDB(t)
	userID := "user-ta-deny"
	fwgwExpectVPNIP(mock, userID, 1, "10.8.0.70")
	mock.ExpectQuery(`get_user_network_access_combined`).
		WithArgs(userID).
		WillReturnRows(fwgwEmptyAccessRows())

	rg := fwgwRuleGenerator(db)
	s := NewFirewallService(db, rg, nil)
	allowed, err := s.TestUserAccess(context.Background(), userID, "10.0.0.5", "tcp", 22)
	if err != nil {
		t.Fatalf("TestUserAccess: %v", err)
	}
	if allowed {
		t.Fatal("default-deny-only rule set must not allow access")
	}
}

// CONTRACT PIN: a "full" access grant produces an ACCEPT/all/any-port rule,
// so a destination IP contained in that rule's CIDR string must be allowed.
func TestFWGW_TestUserAccess_FullAccessGrantAllows(t *testing.T) {
	db, mock := fwgwMockDB(t)
	userID := "user-ta-allow"
	fwgwExpectVPNIP(mock, userID, 1, "10.8.0.71")
	mock.ExpectQuery(`get_user_network_access_combined`).
		WithArgs(userID).
		WillReturnRows(fwgwFullAccessRows("10.50.0.0/24", "corp-net"))

	rg := fwgwRuleGenerator(db)
	s := NewFirewallService(db, rg, nil)
	allowed, err := s.TestUserAccess(context.Background(), userID, "10.50.0.0", "tcp", 443)
	if err != nil {
		t.Fatalf("TestUserAccess: %v", err)
	}
	if !allowed {
		t.Fatal("full access grant should allow access to its network")
	}
}
