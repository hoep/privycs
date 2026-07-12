package main

// Tests for interface_clone_subnet_alloc.go -- the allocator/validator the
// OpenVPN clone path never had.
//
// REGRESSION GUARDS pinned here:
//
//   - With NO override the clone AUTO-ALLOCATES instead of silently reusing
//     the source's networks.
//   - An override that duplicates an existing prefix is REJECTED, and the
//     used-set spans all three interface tables across ALL agents (the
//     fd57-on-agent-A vs fd57-on-agent-B collision the per-agent
//     validateSubnetAvailable cannot see).
//   - On exhaustion the allocators ERROR. They never fall back to a guessed
//     prefix -- a silent fallback is what produced the duplicate incident.
//   - A DB error while reading the used-set propagates: an allocator that
//     cannot see the used set must fail, not guess.
//   - The allocator works on IP ARITHMETIC, so it handles BOTH textual shapes
//     of an IPv6 pool that exist in this system: the hand-made
//     "fd47:42:42::ffff:ffff:ffff:ffff/64" and the create path's uncompressed
//     "fd0a:6479:0000::/112" (GenerateIPv6PoolFromIPv4), whose canonical
//     client form is "fd0a:6479::5". A prefix-substring re-home silently
//     missed the latter and left the clone's clients on the SOURCE's pool.
//   - Any mask works. A /16 source is still cloneable (the textual variant
//     only ever varied the third octet, so every candidate masked back to the
//     source and the allocator falsely reported exhaustion).
//   - A non-ULA source (live: ovnShieldUS on fe47:42:42::/64) is still
//     cloneable. The create path never required a ULA, so the clone path must
//     not either -- refusing it made an existing interface un-twinnable.
//   - An override is only accepted when it can actually be APPLIED: same mask
//     as the source (host bits are preserved, pools cannot be resized) and a
//     source network to re-home from. Before, a validated override was
//     silently dropped by the re-home.

import (
	"context"
	"database/sql"
	"net"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

func parseIPForTest(t *testing.T, s string) net.IP {
	t.Helper()
	ip := net.ParseIP(s)
	if ip == nil {
		t.Fatalf("bad test IP %q", s)
	}
	return ip
}

// cloneAllocMockDB returns a sqlmock-backed DB with no expectations set by the
// caller yet.
func cloneAllocMockDB(t *testing.T) (*sql.DB, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db, mock
}

// expectUsedSet registers the three global used-set SELECTs with the supplied
// rows. Order matches usedCIDRQueries; the openvpn query carries the
// "exclude this interface" arg.
func expectUsedSet(mock sqlmock.Sqlmock, wgAddrs []string, ovpn [][2]string, ipsec [][2]string) {
	wgRows := sqlmock.NewRows([]string{"address"})
	for _, a := range wgAddrs {
		wgRows.AddRow(a)
	}
	mock.ExpectQuery("FROM wireguard_interfaces").WillReturnRows(wgRows)

	ovpnRows := sqlmock.NewRows([]string{"server_network", "server_network_ipv6"})
	for _, r := range ovpn {
		ovpnRows.AddRow(r[0], r[1])
	}
	mock.ExpectQuery("FROM openvpn_interfaces").WithArgs(0).WillReturnRows(ovpnRows)

	ipsecRows := sqlmock.NewRows([]string{"virtual_ip_pool", "virtual_ip_pool_ipv6"})
	for _, r := range ipsec {
		ipsecRows.AddRow(r[0], r[1])
	}
	mock.ExpectQuery("FROM ipsec_interfaces").WillReturnRows(ipsecRows)
}

// =========================================================================
// isULA / isRFC1918 / isRoutableIPv6Pool
// =========================================================================

func TestCloneAlloc_IsULA(t *testing.T) {
	t.Parallel()
	cases := map[string]bool{
		"fd47:42:42::":  true,
		"fc00::1":       true,
		"fe47:42:42::":  false,
		"2001:db8::1":   false,
		"10.8.0.1":      false,
		"::1":           false,
		"fe80::1":       false,
		"fdff:ffff::ff": true,
	}
	for in, want := range cases {
		if got := isULA(parseIPForTest(t, in)); got != want {
			t.Errorf("isULA(%s) = %v want %v", in, got, want)
		}
	}
}

func TestCloneAlloc_IsRFC1918(t *testing.T) {
	t.Parallel()
	cases := map[string]bool{
		"10.8.0.0":      true,
		"172.16.0.0":    true,
		"172.31.255.1":  true,
		"172.32.0.1":    false,
		"192.168.1.0":   true,
		"192.169.1.0":   false,
		"8.8.8.8":       false,
		"fd47:42:42::1": false,
	}
	for in, want := range cases {
		if got := isRFC1918(parseIPForTest(t, in)); got != want {
			t.Errorf("isRFC1918(%s) = %v want %v", in, got, want)
		}
	}
}

func TestCloneAlloc_IsRoutableIPv6Pool(t *testing.T) {
	t.Parallel()
	cases := map[string]bool{
		"fd47:42:42::": true,
		"fe47:42:42::": true, // live ovnShieldUS -- NOT a ULA, still usable
		"2001:db8::1":  true, // delegated GUA
		"fe80::1":      false,
		"::1":          false,
		"ff02::1":      false,
		"::":           false,
		"10.8.0.1":     false,
	}
	for in, want := range cases {
		if got := isRoutableIPv6Pool(parseIPForTest(t, in)); got != want {
			t.Errorf("isRoutableIPv6Pool(%s) = %v want %v", in, got, want)
		}
	}
}

// =========================================================================
// Operator override validation
// =========================================================================

func TestCloneAlloc_IPv6OverrideInvalidCIDRRejected(t *testing.T) {
	t.Parallel()
	if err := validateCloneIPv6Prefix("fd47:42:42::", nil); err == nil {
		t.Fatal("expected invalid-CIDR rejection for a bare address")
	}
}

func TestCloneAlloc_IPv6OverrideUnusableScopeRejected(t *testing.T) {
	t.Parallel()
	if err := validateCloneIPv6Prefix("fe80::1/64", nil); err == nil {
		t.Fatal("expected link-local rejection")
	}
}

func TestCloneAlloc_IPv6OverrideDuplicateRejectedPerTable(t *testing.T) {
	t.Parallel()
	tables := map[string][]string{
		"openvpn":   {"fd57:42:42::/64"},
		"wireguard": {"fd57:42:42::1/64"},
		"ipsec":     {"fd57:42:42::/112"},
	}
	for table, used := range tables {
		if err := validateCloneIPv6Prefix("fd57:42:42::/64", used); err == nil ||
			!strings.Contains(err.Error(), "already used") {
			t.Errorf("%s: expected duplicate rejection, got %v", table, err)
		}
	}
}

func TestCloneAlloc_IPv6OverrideFreeAccepted(t *testing.T) {
	t.Parallel()
	if err := validateCloneIPv6Prefix("fd58:42:42::/64", []string{"fd57:42:42::/64"}); err != nil {
		t.Fatalf("free prefix must be accepted, got %v", err)
	}
}

func TestCloneAlloc_IPv4OverrideNonPrivateRejected(t *testing.T) {
	t.Parallel()
	err := validateCloneIPv4Network("8.8.8.0/24", nil)
	if err == nil || !strings.Contains(err.Error(), "RFC1918") {
		t.Fatalf("expected non-private rejection, got %v", err)
	}
}

func TestCloneAlloc_IPv4OverrideDuplicateRejected(t *testing.T) {
	t.Parallel()
	err := validateCloneIPv4Network("10.8.0.254/24", []string{"10.8.0.0/24"})
	if err == nil || !strings.Contains(err.Error(), "already used") {
		t.Fatalf("expected duplicate rejection, got %v", err)
	}
}

// =========================================================================
// Allocation
// =========================================================================

func TestCloneAlloc_IPv6AllocatesFirstFreeSibling(t *testing.T) {
	t.Parallel()
	used := []string{"fd47:42:42::/64", "fd47:42:42:1::/64"}
	got, err := allocateCloneIPv6Prefix("fd47:42:42::/64", used)
	if err != nil {
		t.Fatalf("allocate: %v", err)
	}
	if got != "fd47:42:42:2::/64" {
		t.Fatalf("allocated %s want fd47:42:42:2::/64", got)
	}
}

func TestCloneAlloc_IPv6PreservesMaskAndHostBits(t *testing.T) {
	t.Parallel()
	// The Privycs high-host storage form (live ovnShield1). The candidate must
	// keep the /64 and the ::ffff:ffff:ffff:ffff host part so the agent's
	// parseIPv6Network sees the same shape.
	src := "fd47:42:42::ffff:ffff:ffff:ffff/64"
	got, err := allocateCloneIPv6Prefix(src, []string{src})
	if err != nil {
		t.Fatalf("allocate: %v", err)
	}
	if !strings.HasSuffix(got, ":ffff:ffff:ffff:ffff/64") {
		t.Fatalf("allocated %s lost the source host bits / mask", got)
	}
	if got == src {
		t.Fatal("allocator returned the source network")
	}
	// A client of the source pool re-homes INTO the allocated pool.
	moved := rebaseAddr("fd47:42:42::5", src, got)
	_, gotNet, _ := net.ParseCIDR(got)
	if moved == "" || !gotNet.Contains(net.ParseIP(moved)) {
		t.Fatalf("client fd47:42:42::5 re-homed to %q, which is outside the allocated pool %s", moved, got)
	}
}

// The create path's own IPv6 shape. GenerateIPv6PoolFromIPv4("10.100.121.254/24")
// emits the UNCOMPRESSED literal "fd0a:6479:0000::/112" into the text column,
// while openvpn_clients.assigned_ip_ipv6 is inet and comes back canonicalised as
// "fd0a:6479::5". The old prefix-substring re-home matched the interface row and
// missed every client row; the clients stayed in the SOURCE's pool.
func TestCloneAlloc_IPv6CreatePathShapeReHomesClients(t *testing.T) {
	t.Parallel()
	src := "fd0a:6479:0000::/112"
	got, err := allocateCloneIPv6Prefix(src, []string{src})
	if err != nil {
		t.Fatalf("allocate: %v", err)
	}
	_, srcNet, _ := net.ParseCIDR(src)
	_, gotNet, err := net.ParseCIDR(got)
	if err != nil {
		t.Fatalf("allocated %s is not a valid CIDR: %v", got, err)
	}
	if gotNet.Contains(srcNet.IP) {
		t.Fatalf("allocated %s still contains the source network %s", got, src)
	}
	// The canonical inet form of a client of that pool must land inside the
	// clone's pool -- this is the regression the reviewer proved.
	moved := rebaseAddr("fd0a:6479::5", src, got)
	if moved == "" {
		t.Fatal("client fd0a:6479::5 could not be re-homed at all")
	}
	if !gotNet.Contains(net.ParseIP(moved)) {
		t.Fatalf("client re-homed to %s, OUTSIDE the clone pool %s (still in the source pool)", moved, got)
	}
	if srcNet.Contains(net.ParseIP(moved)) {
		t.Fatalf("client re-homed to %s, still INSIDE the source pool %s", moved, src)
	}
}

// Live data: ovnShieldUS is on fe47:42:42:: -- not a ULA. Twinning it worked
// before the allocator existed and must keep working.
func TestCloneAlloc_IPv6NonULASourceStillCloneable(t *testing.T) {
	t.Parallel()
	src := "fe47:42:42::ffff:ffff:ffff:ffff/64"
	got, err := allocateCloneIPv6Prefix(src, []string{src})
	if err != nil {
		t.Fatalf("a non-ULA source must remain cloneable, got error: %v", err)
	}
	if !strings.HasPrefix(got, "fe47:42:42:") {
		t.Fatalf("allocated %s left the source's parent block", got)
	}
}

func TestCloneAlloc_IPv6ExhaustionErrorsNeverFallsBack(t *testing.T) {
	t.Parallel()
	// A /48-covering used entry swallows every sibling in the search space.
	used := []string{"fd47:42:42::/48"}
	got, err := allocateCloneIPv6Prefix("fd47:42:42::/64", used)
	if err == nil {
		t.Fatalf("expected exhaustion error, got prefix %s", got)
	}
	if got != "" {
		t.Fatalf("exhaustion must return no prefix, got %s", got)
	}
	if !strings.Contains(err.Error(), "exhausted") {
		t.Fatalf("expected exhaustion error, got %v", err)
	}
}

func TestCloneAlloc_IPv4AllocatesFirstFreeSibling(t *testing.T) {
	t.Parallel()
	used := []string{"10.8.0.0/24", "10.8.1.0/24"}
	got, err := allocateCloneIPv4Network("10.8.0.0/24", used)
	if err != nil {
		t.Fatalf("allocate: %v", err)
	}
	if got != "10.8.2.0/24" {
		t.Fatalf("allocated %s want 10.8.2.0/24", got)
	}
}

func TestCloneAlloc_IPv4PreservesHostOctetAndMask(t *testing.T) {
	t.Parallel()
	got, err := allocateCloneIPv4Network("10.8.0.254/24", []string{"10.8.0.0/24"})
	if err != nil {
		t.Fatalf("allocate: %v", err)
	}
	if got != "10.8.1.254/24" {
		t.Fatalf("allocated %s want 10.8.1.254/24 (host octet + mask preserved)", got)
	}
}

// A source with a mask shorter than /24 was un-cloneable: the textual allocator
// only varied the third octet, so all 255 candidates masked back to the source.
func TestCloneAlloc_IPv4ShortMaskSourceStillCloneable(t *testing.T) {
	t.Parallel()
	src := "10.101.0.0/16"
	got, err := allocateCloneIPv4Network(src, []string{src})
	if err != nil {
		t.Fatalf("a /16 source must remain cloneable, got error: %v", err)
	}
	if got != "10.102.0.0/16" {
		t.Fatalf("allocated %s want 10.102.0.0/16", got)
	}
	if !isRFC1918(net.ParseIP("10.102.0.0")) {
		t.Fatal("allocated network left RFC1918 space")
	}
}

func TestCloneAlloc_IPv4ExhaustionErrorsNeverFallsBack(t *testing.T) {
	t.Parallel()
	used := []string{"10.8.0.0/16"}
	got, err := allocateCloneIPv4Network("10.8.0.0/24", used)
	if err == nil || got != "" {
		t.Fatalf("expected exhaustion error and no network, got %q / %v", got, err)
	}
	if !strings.Contains(err.Error(), "exhausted") {
		t.Fatalf("expected exhaustion error, got %v", err)
	}
}

func TestCloneAlloc_IPv4NonPrivateSourceRefused(t *testing.T) {
	t.Parallel()
	if _, err := allocateCloneIPv4Network("8.8.8.0/24", nil); err == nil {
		t.Fatal("expected non-private source refusal")
	}
}

// =========================================================================
// rebaseAddr -- the re-home primitive
// =========================================================================

func TestCloneAlloc_RebaseAddr(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name, addr, src, dst, want string
	}{
		{"v4 host preserved", "10.8.0.7", "10.8.0.0/24", "10.9.0.0/24", "10.9.0.7"},
		{"v4 server host", "10.100.121.254", "10.100.121.254/24", "10.100.122.254/24", "10.100.122.254"},
		{"v6 canonical client into uncompressed pool", "fd0a:6479::5", "fd0a:6479:0000::/112", "fd0a:6479::1:0/112", "fd0a:6479::1:5"},
		{"v6 high-host pool", "fd47:42:42::5", "fd47:42:42::ffff:ffff:ffff:ffff/64", "fd47:42:42:1:ffff:ffff:ffff:ffff/64", "fd47:42:42:1::5"},
		{"identity when pools match", "10.8.0.7", "10.8.0.0/24", "10.8.0.0/24", "10.8.0.7"},
		{"outside source network", "192.168.5.7", "10.8.0.0/24", "10.9.0.0/24", ""},
		{"mask mismatch refused", "10.8.0.7", "10.8.0.0/24", "10.9.0.0/16", ""},
		{"family mismatch refused", "10.8.0.7", "10.8.0.0/24", "fd47::/64", ""},
		{"garbage address", "not-an-ip", "10.8.0.0/24", "10.9.0.0/24", ""},
	}
	for _, tc := range cases {
		if got := rebaseAddr(tc.addr, tc.src, tc.dst); got != tc.want {
			t.Errorf("%s: rebaseAddr(%s, %s, %s) = %q want %q", tc.name, tc.addr, tc.src, tc.dst, got, tc.want)
		}
	}
}

func TestCloneAlloc_RebaseAddrsInText(t *testing.T) {
	t.Parallel()
	ccd := "ifconfig-push 10.8.0.7 255.255.255.0\npush \"route 10.8.0.0 255.255.255.0\"\npush \"route 8.8.8.8 255.255.255.255\"\n"
	got := rebaseAddrsInText(ccd, "10.8.0.0/24", "10.9.0.0/24")
	if !strings.Contains(got, "ifconfig-push 10.9.0.7 255.255.255.0") {
		t.Errorf("client address not re-homed: %q", got)
	}
	if !strings.Contains(got, "route 10.9.0.0 255.255.255.0") {
		t.Errorf("pool route not re-homed: %q", got)
	}
	if !strings.Contains(got, "route 8.8.8.8 255.255.255.255") {
		t.Errorf("address outside the source pool must be untouched: %q", got)
	}
	if strings.Contains(got, "255.255.0.0") {
		t.Errorf("netmask was rewritten: %q", got)
	}
}

// =========================================================================
// collectUsedInterfaceCIDRs -- global, family-filtered, fails loudly
// =========================================================================

func TestCloneAlloc_CollectUsedFiltersByFamily(t *testing.T) {
	t.Parallel()
	db, mock := cloneAllocMockDB(t)
	expectUsedSet(mock,
		[]string{"10.100.1.254/24, fd10:100:1::1/64"},
		[][2]string{{"10.8.0.0/24", "fd47:42:42::/64"}},
		[][2]string{{"10.150.0.0/24", "fd99::/112"}},
	)

	used, err := collectUsedInterfaceCIDRs(context.Background(), db, true, 0)
	if err != nil {
		t.Fatalf("collect: %v", err)
	}
	for _, u := range used {
		if !strings.Contains(u, ":") {
			t.Fatalf("IPv6 used-set contains an IPv4 entry: %s", u)
		}
	}
	if len(used) != 3 {
		t.Fatalf("expected 3 IPv6 entries (one per table), got %v", used)
	}
}

func TestCloneAlloc_CollectUsedPropagatesDBError(t *testing.T) {
	t.Parallel()
	db, _ := cloneAllocMockDB(t)
	// No expectations registered -> the first SELECT fails. The allocator must
	// NOT guess with an empty used-set.
	if _, err := collectUsedInterfaceCIDRs(context.Background(), db, false, 0); err == nil {
		t.Fatal("expected the DB error to propagate, got nil")
	}
}

// =========================================================================
// planOpenVPNCloneNetworks / resolveOpenVPNCloneNetworks -- the pre-flight
// =========================================================================

func expectSourceNetworks(mock sqlmock.Sqlmock, id int, v4, v6 string) {
	mock.ExpectQuery("SELECT COALESCE\\(server_network").
		WithArgs(id).
		WillReturnRows(sqlmock.NewRows([]string{"server_network", "server_network_ipv6"}).
			AddRow(v4, v6))
}

func TestCloneAlloc_ResolveAutoAllocatesBothFamilies(t *testing.T) {
	t.Parallel()
	db, mock := cloneAllocMockDB(t)

	expectSourceNetworks(mock, 11, "10.8.0.0/24", "fd47:42:42::/64")
	// used4, then used6 -- two full passes over the three tables.
	expectUsedSet(mock, nil, [][2]string{{"10.8.0.0/24", "fd47:42:42::/64"}}, nil)
	expectUsedSet(mock, nil, [][2]string{{"10.8.0.0/24", "fd47:42:42::/64"}}, nil)

	ms := &MigrationService{}
	req := MigrationRequest{InterfaceID: 11, Protocol: "openvpn", Mode: "clone"}
	if err := ms.resolveOpenVPNCloneNetworks(context.Background(), db, &req); err != nil {
		t.Fatalf("resolve: %v", err)
	}
	if req.AddressOverride != "10.8.1.0/24" {
		t.Fatalf("IPv4 override = %q want 10.8.1.0/24", req.AddressOverride)
	}
	if req.IPv6AddressOverride != "fd47:42:42:1::/64" {
		t.Fatalf("IPv6 override = %q want fd47:42:42:1::/64", req.IPv6AddressOverride)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestCloneAlloc_ResolveRejectsCrossAgentDuplicateOverride(t *testing.T) {
	t.Parallel()
	db, mock := cloneAllocMockDB(t)

	expectSourceNetworks(mock, 11, "", "fd47:42:42::/64")
	expectUsedSet(mock, nil, nil, nil)
	// fd57 already lives on ANOTHER agent -- the per-agent create-path
	// validator would have missed this.
	expectUsedSet(mock, nil, [][2]string{{"", "fd57:42:42::/64"}}, nil)

	ms := &MigrationService{}
	req := MigrationRequest{
		InterfaceID:         11,
		Protocol:            "openvpn",
		Mode:                "clone",
		IPv6AddressOverride: "fd57:42:42::/64",
	}
	err := ms.resolveOpenVPNCloneNetworks(context.Background(), db, &req)
	if err == nil || !strings.Contains(err.Error(), "already used") {
		t.Fatalf("expected cross-agent duplicate rejection, got %v", err)
	}
}

// An override with a different mask than the source was VALIDATED as typed and
// then persisted with the SOURCE's mask -- the thing validated was not the
// thing stored. Reject it instead.
func TestCloneAlloc_ResolveRejectsOverrideWithDifferentMask(t *testing.T) {
	t.Parallel()
	db, mock := cloneAllocMockDB(t)

	expectSourceNetworks(mock, 11, "10.8.0.0/24", "")
	expectUsedSet(mock, nil, nil, nil)
	expectUsedSet(mock, nil, nil, nil)

	ms := &MigrationService{}
	req := MigrationRequest{
		InterfaceID:     11,
		Protocol:        "openvpn",
		Mode:            "clone",
		AddressOverride: "10.9.0.0/16",
	}
	err := ms.resolveOpenVPNCloneNetworks(context.Background(), db, &req)
	if err == nil || !strings.Contains(err.Error(), "same prefix length") {
		t.Fatalf("expected mask-mismatch rejection, got %v", err)
	}
}

// An override for a family the source does not have cannot be re-homed onto:
// it used to be accepted, logged as the job's audit trail, and then dropped.
func TestCloneAlloc_ResolveRejectsOverrideWithoutSourceNetwork(t *testing.T) {
	t.Parallel()
	db, mock := cloneAllocMockDB(t)

	expectSourceNetworks(mock, 11, "10.8.0.0/24", "")
	expectUsedSet(mock, nil, nil, nil)
	expectUsedSet(mock, nil, nil, nil)

	ms := &MigrationService{}
	req := MigrationRequest{
		InterfaceID:         11,
		Protocol:            "openvpn",
		Mode:                "clone",
		IPv6AddressOverride: "fd58:42:42::/64",
	}
	err := ms.resolveOpenVPNCloneNetworks(context.Background(), db, &req)
	if err == nil || !strings.Contains(err.Error(), "no IPv6 prefix to re-home from") {
		t.Fatalf("expected no-source-network rejection, got %v", err)
	}
}

func TestCloneAlloc_ResolveV4OnlySourceStaysV4Only(t *testing.T) {
	t.Parallel()
	db, mock := cloneAllocMockDB(t)

	expectSourceNetworks(mock, 11, "10.8.0.0/24", "")
	expectUsedSet(mock, nil, [][2]string{{"10.8.0.0/24", ""}}, nil)
	expectUsedSet(mock, nil, nil, nil)

	ms := &MigrationService{}
	req := MigrationRequest{InterfaceID: 11, Protocol: "openvpn", Mode: "clone"}
	if err := ms.resolveOpenVPNCloneNetworks(context.Background(), db, &req); err != nil {
		t.Fatalf("resolve: %v", err)
	}
	if req.IPv6AddressOverride != "" {
		t.Fatalf("v4-only source must not gain an IPv6 override, got %q", req.IPv6AddressOverride)
	}
	if req.AddressOverride != "10.8.1.0/24" {
		t.Fatalf("IPv4 override = %q want 10.8.1.0/24", req.AddressOverride)
	}
}

func TestCloneAlloc_ResolvePropagatesSourceReadError(t *testing.T) {
	t.Parallel()
	db, _ := cloneAllocMockDB(t)
	ms := &MigrationService{}
	req := MigrationRequest{InterfaceID: 11, Protocol: "openvpn", Mode: "clone"}
	if err := ms.resolveOpenVPNCloneNetworks(context.Background(), db, &req); err == nil {
		t.Fatal("expected the source-network read error to propagate")
	}
}
