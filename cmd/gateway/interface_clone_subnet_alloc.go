package main

import (
	"context"
	"database/sql"
	"fmt"
	"math/big"
	"net"
	"strings"

	"github.com/hoep/privycs/internal/gateway/services"
)

// Subnet allocation for the interface CLONE (twin) path.
//
// The clone INSERT in migrateOpenVPN copies server_network and
// server_network_ipv6 verbatim from the source row, so without an allocator the
// twin ships with the SOURCE's IPv4 pool and IPv6 prefix -- a duplicate that
// breaks overlay routing and the table-100 VPN-DNS route set, because both
// assume a VPN subnet identifies exactly one interface. The create path never
// had that hole: it auto-derives an IPv6 pool and runs validateSubnetAvailable
// plus validateSubnetNotLocalForAgent before insert.
//
// The functions here give the clone path the same allocator + validators, and
// deliberately go one step further: the used-set is GLOBAL (all agents, all
// three interface tables), because a cross-agent duplicate is exactly the
// collision the per-agent validateSubnetAvailable cannot see.
//
// Everything below works on IP ARITHMETIC, never on the textual form of an
// address. Two shapes of the same prefix are stored in this system --
// server_network_ipv6 is `text` and keeps whatever the producer wrote (the
// create path's GenerateIPv6PoolFromIPv4 emits the uncompressed
// "fd0a:6479:0000::/112"), while openvpn_clients.assigned_ip_ipv6 is `inet` and
// Postgres hands it back canonicalised ("fd0a:6479::5"). A prefix-substring
// re-home matches the first and misses the second, which would leave the
// clone's clients addressed out of the SOURCE's pool.

// cloneAllocBlockBitsV4 / V6 size the search space: the candidate networks are
// the siblings of the source inside its parent block, so one octet (IPv4) or
// one hextet (IPv6) of room.
const (
	cloneAllocBlockBitsV4 = 8
	cloneAllocBlockBitsV6 = 16
)

// cloneNetworkAllocLockID is the pg_advisory_lock key that serialises
// "pick a free subnet" against "write it to the clone row". The two are
// separated by the interface INSERT, the client copy, the key re-encryption
// and the PKI clone, so without the lock two twins started seconds apart both
// see the same free network and both take it -- the ovnShield2/ovnShield3
// duplicate-prefix incident, reproduced through the new code path.
const cloneNetworkAllocLockID int64 = 8154231001

// isULA reports whether ip is a unique-local IPv6 address (fc00::/7).
func isULA(ip net.IP) bool {
	if ip == nil || ip.To4() != nil {
		return false
	}
	v6 := ip.To16()
	if v6 == nil {
		return false
	}
	return v6[0]&0xfe == 0xfc
}

// isRFC1918 reports whether ip is inside 10/8, 172.16/12 or 192.168/16.
func isRFC1918(ip net.IP) bool {
	v4 := ip.To4()
	if v4 == nil {
		return false
	}
	switch {
	case v4[0] == 10:
		return true
	case v4[0] == 172 && v4[1]&0xf0 == 16:
		return true
	case v4[0] == 192 && v4[1] == 168:
		return true
	}
	return false
}

// isRoutableIPv6Pool rejects the IPv6 scopes that can never carry a VPN pool.
// It deliberately does NOT require a ULA: the OpenVPN create path accepts any
// IPv6 network the operator types, and ovnShieldUS is live on fe47:42:42::/64.
// Refusing a non-ULA source here would make an existing interface un-twinnable.
func isRoutableIPv6Pool(ip net.IP) bool {
	if ip == nil || ip.To4() != nil {
		return false
	}
	return !ip.IsLoopback() && !ip.IsLinkLocalUnicast() &&
		!ip.IsMulticast() && !ip.IsUnspecified()
}

// usedCIDRQueries lists every interface table that carries a VPN subnet.
// No agent filter: the clone allocator needs a global used-set (see file
// header). $1 is the openvpn_interfaces row to exclude (the clone itself,
// which still carries the source's verbatim copy while the re-home runs);
// 0 excludes nothing. Constant SQL, no interpolated identifiers.
var usedCIDRQueries = []struct {
	query    string
	cols     int
	exclUsed bool
}{
	{`SELECT COALESCE(address, '') FROM wireguard_interfaces WHERE address IS NOT NULL AND address <> ''`, 1, false},
	{`SELECT COALESCE(server_network, ''), COALESCE(server_network_ipv6, '') FROM openvpn_interfaces WHERE id <> $1`, 2, true},
	{`SELECT COALESCE(virtual_ip_pool::text, ''), COALESCE(virtual_ip_pool_ipv6::text, '') FROM ipsec_interfaces`, 2, false},
}

// collectUsedInterfaceCIDRs returns every CIDR of the requested family that is
// already claimed by an interface, across all agents and all three protocol
// tables. excludeOpenVPNID drops one openvpn_interfaces row from the set (pass
// 0 for none). Runs once per resolve, never inside a candidate loop.
//
// A DB error is RETURNED, never swallowed: an allocator that cannot see the
// used set would hand out a duplicate subnet, which is the very bug this
// guards against.
func collectUsedInterfaceCIDRs(ctx context.Context, db *sql.DB, wantIPv6 bool, excludeOpenVPNID int) ([]string, error) {
	var used []string
	for _, q := range usedCIDRQueries {
		var args []interface{}
		if q.exclUsed {
			args = append(args, excludeOpenVPNID)
		}
		if err := appendCIDRRows(ctx, db, q.query, q.cols, wantIPv6, &used, args...); err != nil {
			return nil, err
		}
	}
	return used, nil
}

// appendCIDRRows runs one of the usedCIDRQueries and appends every entry of the
// wanted family to out. Columns may hold a comma-separated list (WireGuard
// dual-stack address). Unparseable entries are skipped -- they cannot overlap
// anything.
func appendCIDRRows(ctx context.Context, db *sql.DB, query string, cols int, wantIPv6 bool, out *[]string, args ...interface{}) error {
	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("read used interface subnets: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		vals := make([]string, cols)
		ptrs := make([]interface{}, cols)
		for i := range vals {
			ptrs[i] = &vals[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			return fmt.Errorf("scan used interface subnets: %w", err)
		}
		for _, v := range vals {
			for _, c := range services.SplitAndTrim(v) {
				ip, _, perr := net.ParseCIDR(c)
				if perr != nil {
					continue
				}
				if (ip.To4() == nil) != wantIPv6 {
					continue
				}
				*out = append(*out, c)
			}
		}
	}
	return rows.Err()
}

// firstOverlap returns the used entry that overlaps candidate, or "".
func firstOverlap(candidate string, used []string) string {
	for _, u := range used {
		if services.SubnetsOverlap(candidate, u) {
			return u
		}
	}
	return ""
}

// validateCloneIPv6Prefix accepts an operator-supplied or allocated IPv6
// prefix for a clone: parseable, IPv6, a usable pool scope, and free.
func validateCloneIPv6Prefix(candidate string, used []string) error {
	candidate = strings.TrimSpace(candidate)
	ip, ipNet, err := net.ParseCIDR(candidate)
	if err != nil {
		return fmt.Errorf("IPv6 prefix %s is not a valid CIDR", candidate)
	}
	if ip.To4() != nil {
		return fmt.Errorf("IPv6 prefix %s is not an IPv6 address", candidate)
	}
	if !isRoutableIPv6Pool(ipNet.IP) {
		return fmt.Errorf("IPv6 prefix %s is not a usable VPN pool (loopback/link-local/multicast)", candidate)
	}
	if hit := firstOverlap(candidate, used); hit != "" {
		return fmt.Errorf("IPv6 prefix %s already used by another interface (%s)", candidate, hit)
	}
	return nil
}

// validateCloneIPv4Network accepts an operator-supplied or allocated IPv4
// network for a clone: parseable, IPv4, RFC1918, and free.
func validateCloneIPv4Network(candidate string, used []string) error {
	candidate = strings.TrimSpace(candidate)
	ip, ipNet, err := net.ParseCIDR(candidate)
	if err != nil {
		return fmt.Errorf("IPv4 network %s is not a valid CIDR", candidate)
	}
	if ip.To4() == nil {
		return fmt.Errorf("IPv4 network %s is not an IPv4 address", candidate)
	}
	if !isRFC1918(ipNet.IP) {
		return fmt.Errorf("IPv4 network %s is not a private (RFC1918) range", candidate)
	}
	if hit := firstOverlap(candidate, used); hit != "" {
		return fmt.Errorf("IPv4 network %s already used by another interface (%s)", candidate, hit)
	}
	return nil
}

// ipToInt / intToIP convert between an address and its numeric value. The
// whole allocator/re-home works on these, so the textual form of a prefix
// (compressed vs uncompressed, "0000" vs "") is irrelevant.
func ipToInt(ip net.IP) *big.Int {
	if v4 := ip.To4(); v4 != nil {
		return new(big.Int).SetBytes(v4)
	}
	return new(big.Int).SetBytes(ip.To16())
}

func intToIP(n *big.Int, v6 bool) net.IP {
	size := 4
	if v6 {
		size = 16
	}
	b := n.Bytes()
	if len(b) > size {
		return nil
	}
	out := make(net.IP, size)
	copy(out[size-len(b):], b)
	return out
}

// cloneNetPlan is the arithmetic decomposition of a source network: the
// candidates are the sibling networks of the same size inside the parent block.
type cloneNetPlan struct {
	parentBase *big.Int // numeric address of the parent block
	hostBits   *big.Int // source address minus its own network address
	blockSize  *big.Int // 2^(bits-ones) -- the numeric step between siblings
	blocks     int64    // number of sibling networks inside the parent
	srcIdx     int64    // index of the source network inside the parent
	ones       int
	v6         bool
}

// newCloneNetPlan decomposes sourceCIDR. The parent block is the source network
// widened by one octet (IPv4) / one hextet (IPv6), which keeps every candidate
// numerically adjacent to the source -- a ULA source stays ULA, a 10/8 source
// stays in 10/8 -- while working for ANY mask. The previous textual variant
// only ever rewrote the third octet / one hextet of the source string, so a
// source with a mask of /16 or shorter produced 255 candidates that all masked
// back to the source network itself and the allocator reported exhaustion for
// an interface that has a whole /8 of room.
func newCloneNetPlan(sourceCIDR string) (*cloneNetPlan, error) {
	sourceCIDR = strings.TrimSpace(sourceCIDR)
	ip, ipNet, err := net.ParseCIDR(sourceCIDR)
	if err != nil {
		return nil, fmt.Errorf("source interface network %s is not a valid CIDR", sourceCIDR)
	}
	v6 := ipNet.IP.To4() == nil
	if v6 && !isRoutableIPv6Pool(ipNet.IP) {
		return nil, fmt.Errorf("source interface network %s is not a usable IPv6 VPN pool", sourceCIDR)
	}
	if !v6 && !isRFC1918(ipNet.IP) {
		return nil, fmt.Errorf("source interface network %s is not a private (RFC1918) range; fix the source before twinning", sourceCIDR)
	}

	ones, bits := ipNet.Mask.Size()
	blockBits := cloneAllocBlockBitsV4
	if v6 {
		blockBits = cloneAllocBlockBitsV6
	}
	parentOnes := ones - blockBits
	if parentOnes < 1 {
		parentOnes = 1
	}
	if parentOnes >= ones {
		return nil, fmt.Errorf("source interface network %s has no room for a sibling network", sourceCIDR)
	}

	netAddr := ipToInt(ipNet.IP)
	parentNet := &net.IPNet{IP: ipNet.IP.Mask(net.CIDRMask(parentOnes, bits)), Mask: net.CIDRMask(parentOnes, bits)}
	parentBase := ipToInt(parentNet.IP)

	blockSize := new(big.Int).Lsh(big.NewInt(1), uint(bits-ones))
	blocks := new(big.Int).Lsh(big.NewInt(1), uint(ones-parentOnes))
	if !blocks.IsInt64() {
		return nil, fmt.Errorf("source interface network %s spans an unusable candidate range", sourceCIDR)
	}
	srcIdx := new(big.Int).Div(new(big.Int).Sub(netAddr, parentBase), blockSize)

	return &cloneNetPlan{
		parentBase: parentBase,
		hostBits:   new(big.Int).Sub(ipToInt(ip), netAddr),
		blockSize:  blockSize,
		blocks:     blocks.Int64(),
		srcIdx:     srcIdx.Int64(),
		ones:       ones,
		v6:         v6,
	}, nil
}

// candidate renders the idx'th sibling network, carrying the source's host bits
// and mask over unchanged. Privycs stores server_network as the server's own
// address inside the pool ("10.100.121.254/24", "fd47:42:42::ffff:ffff:ffff:ffff/64"),
// and the agent's config generator depends on that shape.
func (p *cloneNetPlan) candidate(idx int64) string {
	base := new(big.Int).Add(p.parentBase, new(big.Int).Mul(big.NewInt(idx), p.blockSize))
	ip := intToIP(new(big.Int).Add(base, p.hostBits), p.v6)
	if ip == nil {
		return ""
	}
	return fmt.Sprintf("%s/%d", ip.String(), p.ones)
}

// allocateCloneNetwork picks the first free sibling network of sourceCIDR.
// extra is an optional additional gate applied to a candidate that already
// passed the used-set check (the target agent's local-subnet check); nil skips
// it. No fallback: on exhaustion it errors, because a silent fallback is what
// produced the duplicate-prefix incident in the first place.
func allocateCloneNetwork(sourceCIDR string, used []string, extra func(string) error) (string, error) {
	plan, err := newCloneNetPlan(sourceCIDR)
	if err != nil {
		return "", err
	}
	validate := validateCloneIPv4Network
	if plan.v6 {
		validate = validateCloneIPv6Prefix
	}
	// Scan upwards from the source's own slot and wrap, so the first clone of
	// 10.8.0.0/24 lands on the neighbouring 10.8.1.0/24 instead of jumping to
	// an unrelated low subnet. Offset 0 is the source itself.
	for offset := int64(1); offset < plan.blocks; offset++ {
		cand := plan.candidate((plan.srcIdx + offset) % plan.blocks)
		if cand == "" || validate(cand, used) != nil {
			continue
		}
		if extra != nil && extra(cand) != nil {
			continue
		}
		return cand, nil
	}
	return "", fmt.Errorf("no free sibling network left for source %s (%d candidates exhausted)",
		sourceCIDR, plan.blocks-1)
}

// allocateCloneIPv4Network / allocateCloneIPv6Prefix are the family-named entry
// points; both are the same arithmetic.
func allocateCloneIPv4Network(sourceCIDR string, used []string) (string, error) {
	return allocateCloneNetwork(sourceCIDR, used, nil)
}

func allocateCloneIPv6Prefix(sourceCIDR string, used []string) (string, error) {
	return allocateCloneNetwork(sourceCIDR, used, nil)
}

// rebaseAddr maps addr -- a host address inside srcCIDR -- onto dstCIDR,
// preserving its host bits (10.8.0.7 in 10.8.0.0/24 -> 10.9.0.7 in 10.9.0.0/24;
// fd0a:6479::5 in fd0a:6479:0000::/112 -> fd0a:6479::1:5 in fd0a:6479::1:0/112).
//
// Returns "" when the re-home is not defined: unparseable input, mixed families,
// differing mask lengths, or an address that does not live in srcCIDR at all.
// The caller must treat "" as "leave the address alone", never as "clear it".
func rebaseAddr(addr, srcCIDR, dstCIDR string) string {
	addr = strings.TrimSpace(addr)
	ip := net.ParseIP(strings.Split(addr, "/")[0])
	if ip == nil {
		return ""
	}
	_, srcNet, err := net.ParseCIDR(strings.TrimSpace(srcCIDR))
	if err != nil {
		return ""
	}
	_, dstNet, err := net.ParseCIDR(strings.TrimSpace(dstCIDR))
	if err != nil {
		return ""
	}
	srcOnes, srcBits := srcNet.Mask.Size()
	dstOnes, dstBits := dstNet.Mask.Size()
	if srcBits != dstBits || srcOnes != dstOnes {
		return ""
	}
	v6 := srcNet.IP.To4() == nil
	if (ip.To4() == nil) != v6 || (dstNet.IP.To4() == nil) != v6 {
		return ""
	}
	if !srcNet.Contains(ip) {
		return ""
	}
	host := new(big.Int).Sub(ipToInt(ip), ipToInt(srcNet.IP))
	out := intToIP(new(big.Int).Add(ipToInt(dstNet.IP), host), v6)
	if out == nil {
		return ""
	}
	return out.String()
}

// sameMaskLen reports whether two CIDRs carry the same prefix length. The
// re-home preserves host bits, which is only defined between equally-sized
// networks.
func sameMaskLen(a, b string) bool {
	_, aNet, aerr := net.ParseCIDR(strings.TrimSpace(a))
	_, bNet, berr := net.ParseCIDR(strings.TrimSpace(b))
	if aerr != nil || berr != nil {
		return false
	}
	aOnes, aBits := aNet.Mask.Size()
	bOnes, bBits := bNet.Mask.Size()
	return aBits == bBits && aOnes == bOnes
}

// notLocalForTargetAgent gates a candidate against the TARGET agent's own
// physical networks (agent_configurations.local_subnets) and the gateway's.
// The OpenVPN create path runs this next to validateSubnetAvailable; without it
// a clone can be allocated the target host's own LAN, which the used-set cannot
// see (an agent's eth0 is in no *_interfaces table) and which only fails later
// at openvpn bring-up. Returns nil when there is no gateway to ask.
func (ms *MigrationService) notLocalForTargetAgent(ctx context.Context, targetAgentID string) func(string) error {
	if ms.gateway == nil || targetAgentID == "" {
		return nil
	}
	return func(candidate string) error {
		return ms.gateway.validateSubnetNotLocalForAgent(ctx, targetAgentID, candidate)
	}
}

// planOpenVPNCloneNetworks decides the clone's own IPv4 network and IPv6 prefix
// WITHOUT mutating anything. Preview and Execute both call it, so the twin
// dialog cannot show a clean preview for a request that Execute then rejects.
//
// An operator-supplied override is validated (RFC1918 / usable v6 scope /
// globally free / not the target agent's own LAN / same mask as the source)
// instead of being passed through unchecked. A source with no network of a
// family stays without one: no allocation, no error.
func (ms *MigrationService) planOpenVPNCloneNetworks(ctx context.Context, db *sql.DB, req MigrationRequest) (string, string, error) {
	var srcV4, srcV6 string
	if err := db.QueryRowContext(ctx,
		`SELECT COALESCE(server_network, ''), COALESCE(server_network_ipv6, '') FROM openvpn_interfaces WHERE id = $1`,
		req.InterfaceID).Scan(&srcV4, &srcV6); err != nil {
		return "", "", fmt.Errorf("read source OpenVPN networks for interface %d: %w", req.InterfaceID, err)
	}
	srcV4 = strings.TrimSpace(srcV4)
	srcV6 = strings.TrimSpace(srcV6)

	used4, err := collectUsedInterfaceCIDRs(ctx, db, false, 0)
	if err != nil {
		return "", "", err
	}
	used6, err := collectUsedInterfaceCIDRs(ctx, db, true, 0)
	if err != nil {
		return "", "", err
	}
	notLocal := ms.notLocalForTargetAgent(ctx, req.TargetAgentID)

	v4, err := resolveCloneFamily("IPv4 network", srcV4, req.AddressOverride, used4, validateCloneIPv4Network, notLocal)
	if err != nil {
		return "", "", err
	}
	v6, err := resolveCloneFamily("IPv6 prefix", srcV6, req.IPv6AddressOverride, used6, validateCloneIPv6Prefix, notLocal)
	if err != nil {
		return "", "", err
	}
	return v4, v6, nil
}

// resolveCloneFamily runs one family: validate the operator's override, or
// allocate off the source. Returns "" when the source has no network of this
// family and the operator supplied no override.
func resolveCloneFamily(label, src, override string, used []string,
	validate func(string, []string) error, notLocal func(string) error) (string, error) {
	override = strings.TrimSpace(override)
	if override == "" {
		if src == "" {
			return "", nil
		}
		return allocateCloneNetwork(src, used, notLocal)
	}

	// An override can only be applied by re-homing the source's clients onto
	// it, which needs a source network to re-home FROM and an equally-sized
	// target to preserve host bits. Rejecting is the honest answer: the
	// previous code accepted the override, logged it as the job's audit trail,
	// and then silently dropped it.
	if src == "" {
		return "", fmt.Errorf("%s override %s cannot be applied: the source interface has no %s to re-home from",
			label, override, label)
	}
	if !sameMaskLen(src, override) {
		return "", fmt.Errorf("%s override %s must carry the same prefix length as the source %s; the clone re-home preserves host bits and cannot resize a pool",
			label, override, src)
	}
	if err := validate(override, used); err != nil {
		return "", err
	}
	if notLocal != nil {
		if err := notLocal(override); err != nil {
			return "", err
		}
	}
	return override, nil
}

// resolveOpenVPNCloneNetworks is the Execute() pre-flight: it writes the plan
// into req so the existing re-home machinery (rehomeOpenVPNClone) lands the
// clone off the source's subnets, and so the resolved values reach the job's
// options JSON for audit.
func (ms *MigrationService) resolveOpenVPNCloneNetworks(ctx context.Context, db *sql.DB, req *MigrationRequest) error {
	v4, v6, err := ms.planOpenVPNCloneNetworks(ctx, db, *req)
	if err != nil {
		return err
	}
	req.AddressOverride = v4
	req.IPv6AddressOverride = v6
	return nil
}

// lockCloneNetworkAllocation takes the cross-process advisory lock that spans
// "re-check the planned network" -> "write it to the clone row". The lock lives
// on a single pinned connection; the returned release closes both.
func lockCloneNetworkAllocation(ctx context.Context, db *sql.DB) (func(), error) {
	conn, err := db.Conn(ctx)
	if err != nil {
		return nil, fmt.Errorf("clone-network allocation lock: %w", err)
	}
	if _, err := conn.ExecContext(ctx, `SELECT pg_advisory_lock($1)`, cloneNetworkAllocLockID); err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("acquire clone-network allocation lock: %w", err)
	}
	return func() {
		// Background context: the release must run even when the caller's ctx
		// is already cancelled, or the lock leaks for the life of the pooled
		// connection.
		_, _ = conn.ExecContext(context.Background(), `SELECT pg_advisory_unlock($1)`, cloneNetworkAllocLockID)
		_ = conn.Close()
	}, nil
}
