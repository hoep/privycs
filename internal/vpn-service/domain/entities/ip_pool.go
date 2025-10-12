package entities

import (
	"fmt"
	"math"
	"math/big"
	"net"
	"sync"
	"time"
)

// IPAllocation represents an allocated IP address
type IPAllocation struct {
	IP          net.IP     `json:"ip"`
	PeerID      string     `json:"peer_id"`
	InterfaceID string     `json:"interface_id"`
	AllocatedAt time.Time  `json:"allocated_at"`
	ExpiresAt   *time.Time `json:"expires_at,omitempty"`
	Static      bool       `json:"static"`
}

// IPPool represents a pool of IP addresses for allocation
type IPPool struct {
	ID           string                   `json:"id"`
	Name         string                   `json:"name"`
	Description  string                   `json:"description,omitempty"`
	InterfaceID  string                   `json:"interface_id,omitempty"`
	Network      *net.IPNet               `json:"network"`
	Gateway      net.IP                   `json:"gateway,omitempty"`
	DNSServers   []net.IP                 `json:"dns_servers,omitempty"`
	DHCPStart    net.IP                   `json:"dhcp_start,omitempty"`
	DHCPEnd      net.IP                   `json:"dhcp_end,omitempty"`
	ReservedIPs  []net.IP                 `json:"reserved_ips,omitempty"`
	Allocations  map[string]*IPAllocation `json:"allocations"`
	TotalIPs     uint32                   `json:"total_ips"`
	UsedIPs      uint32                   `json:"used_ips"`
	AvailableIPs uint32                   `json:"available_ips"`
	CreatedAt    time.Time                `json:"created_at"`
	UpdatedAt    time.Time                `json:"updated_at"`
	mutex        sync.RWMutex             `json:"-"`
}

// NewIPPool creates a new IP address pool
func NewIPPool(name string, network *net.IPNet) (*IPPool, error) {
	if name == "" {
		return nil, fmt.Errorf("pool name cannot be empty")
	}

	if network == nil {
		return nil, fmt.Errorf("network cannot be nil")
	}

	// Calculate total IPs in the network
	ones, bits := network.Mask.Size()
	totalIPs := uint32(1 << (bits - ones))

	// Reserve network and broadcast addresses
	if totalIPs > 2 {
		totalIPs -= 2
	}

	now := time.Now().UTC()
	pool := &IPPool{
		ID:           generatePoolID(name, network),
		Name:         name,
		Network:      network,
		Allocations:  make(map[string]*IPAllocation),
		TotalIPs:     totalIPs,
		UsedIPs:      0,
		AvailableIPs: totalIPs,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	// Set default gateway (first usable IP)
	pool.Gateway = pool.getFirstUsableIP()

	// Reserve gateway IP
	pool.ReservedIPs = []net.IP{pool.Gateway}
	pool.AvailableIPs--

	return pool, nil
}

// AllocateIP allocates an IP address from the pool
func (p *IPPool) AllocateIP(peerID, interfaceID string, requestedIP net.IP) (*IPAllocation, error) {
	p.mutex.Lock()
	defer p.mutex.Unlock()

	if err := p.validateAllocationInput(peerID, interfaceID); err != nil {
		return nil, err
	}

	if existing := p.findExistingAllocation(peerID, interfaceID); existing != nil {
		return existing, nil
	}

	ipToAllocate, err := p.selectIPForAllocation(requestedIP)
	if err != nil {
		return nil, err
	}

	return p.createAndStoreAllocation(ipToAllocate, peerID, interfaceID, requestedIP)
}

// validateAllocationInput validates the input parameters for IP allocation
func (p *IPPool) validateAllocationInput(peerID, interfaceID string) error {
	if peerID == "" || interfaceID == "" {
		return fmt.Errorf("peer ID and interface ID are required")
	}
	return nil
}

// findExistingAllocation checks if peer already has an allocation
func (p *IPPool) findExistingAllocation(peerID, interfaceID string) *IPAllocation {
	for _, alloc := range p.Allocations {
		if alloc.PeerID == peerID && alloc.InterfaceID == interfaceID {
			return alloc
		}
	}
	return nil
}

// selectIPForAllocation selects an IP for allocation (requested or next available)
func (p *IPPool) selectIPForAllocation(requestedIP net.IP) (net.IP, error) {
	if requestedIP != nil && !requestedIP.IsUnspecified() {
		if err := p.validateRequestedIP(requestedIP); err != nil {
			return nil, err
		}
		return requestedIP, nil
	}
	return p.findNextAvailableIP()
}

// validateRequestedIP validates that the requested IP is available
func (p *IPPool) validateRequestedIP(requestedIP net.IP) error {
	if !p.Network.Contains(requestedIP) {
		return fmt.Errorf("requested IP %s is not in pool network %s", requestedIP, p.Network)
	}
	if p.isIPAllocated(requestedIP) {
		return fmt.Errorf("requested IP %s is already allocated", requestedIP)
	}
	if p.isIPReserved(requestedIP) {
		return fmt.Errorf("requested IP %s is reserved", requestedIP)
	}
	return nil
}

// createAndStoreAllocation creates the allocation object and stores it
func (p *IPPool) createAndStoreAllocation(ipToAllocate net.IP, peerID, interfaceID string, requestedIP net.IP) (*IPAllocation, error) {
	allocation := &IPAllocation{
		IP:          ipToAllocate,
		PeerID:      peerID,
		InterfaceID: interfaceID,
		AllocatedAt: time.Now().UTC(),
		Static:      requestedIP != nil && !requestedIP.IsUnspecified(),
	}

	key := ipToAllocate.String()
	p.Allocations[key] = allocation
	p.UsedIPs++
	p.AvailableIPs--
	p.UpdatedAt = time.Now().UTC()

	return allocation, nil
}

// ReleaseIP releases an allocated IP address
func (p *IPPool) ReleaseIP(ip net.IP) error {
	p.mutex.Lock()
	defer p.mutex.Unlock()

	key := ip.String()
	allocation, exists := p.Allocations[key]
	if !exists {
		return fmt.Errorf("IP %s is not allocated", ip)
	}

	if allocation.Static {
		return fmt.Errorf("cannot release static IP %s", ip)
	}

	delete(p.Allocations, key)
	p.UsedIPs--
	p.AvailableIPs++
	p.UpdatedAt = time.Now().UTC()

	return nil
}

// ReleasePeerIPs releases all IPs allocated to a peer
func (p *IPPool) ReleasePeerIPs(peerID string) error {
	p.mutex.Lock()
	defer p.mutex.Unlock()

	var released int
	for key, allocation := range p.Allocations {
		if allocation.PeerID == peerID && !allocation.Static {
			delete(p.Allocations, key)
			released++
		}
	}

	if released == 0 {
		return fmt.Errorf("no IPs found for peer %s", peerID)
	}

	// Safe conversion with validation (IP count should never exceed uint32 range)
	if released < 0 || released > math.MaxUint32 {
		return fmt.Errorf("invalid released IP count: %d", released)
	}
	releasedUint32 := uint32(released)

	p.UsedIPs -= releasedUint32
	p.AvailableIPs += releasedUint32
	p.UpdatedAt = time.Now().UTC()

	return nil
}

// GetAllocation returns the allocation for a specific IP
func (p *IPPool) GetAllocation(ip net.IP) (*IPAllocation, bool) {
	p.mutex.RLock()
	defer p.mutex.RUnlock()

	allocation, exists := p.Allocations[ip.String()]
	return allocation, exists
}

// GetPeerAllocation returns the allocation for a specific peer
func (p *IPPool) GetPeerAllocation(peerID string) (*IPAllocation, bool) {
	p.mutex.RLock()
	defer p.mutex.RUnlock()

	for _, allocation := range p.Allocations {
		if allocation.PeerID == peerID {
			return allocation, true
		}
	}

	return nil, false
}

// ReserveIP reserves an IP address
func (p *IPPool) ReserveIP(ip net.IP) error {
	p.mutex.Lock()
	defer p.mutex.Unlock()

	if !p.Network.Contains(ip) {
		return fmt.Errorf("IP %s is not in pool network", ip)
	}

	if p.isIPAllocated(ip) {
		return fmt.Errorf("IP %s is already allocated", ip)
	}

	if p.isIPReserved(ip) {
		return fmt.Errorf("IP %s is already reserved", ip)
	}

	p.ReservedIPs = append(p.ReservedIPs, ip)
	p.AvailableIPs--
	p.UpdatedAt = time.Now().UTC()

	return nil
}

// UnreserveIP removes an IP from the reserved list
func (p *IPPool) UnreserveIP(ip net.IP) error {
	p.mutex.Lock()
	defer p.mutex.Unlock()

	for i, reserved := range p.ReservedIPs {
		if reserved.Equal(ip) {
			p.ReservedIPs = append(p.ReservedIPs[:i], p.ReservedIPs[i+1:]...)
			p.AvailableIPs++
			p.UpdatedAt = time.Now().UTC()
			return nil
		}
	}

	return fmt.Errorf("IP %s is not reserved", ip)
}

// GetUsageStats returns usage statistics for the pool
func (p *IPPool) GetUsageStats() (used, available, total uint32) {
	p.mutex.RLock()
	defer p.mutex.RUnlock()

	return p.UsedIPs, p.AvailableIPs, p.TotalIPs
}

// isIPAllocated checks if an IP is already allocated
func (p *IPPool) isIPAllocated(ip net.IP) bool {
	_, exists := p.Allocations[ip.String()]
	return exists
}

// isIPReserved checks if an IP is reserved
func (p *IPPool) isIPReserved(ip net.IP) bool {
	for _, reserved := range p.ReservedIPs {
		if reserved.Equal(ip) {
			return true
		}
	}
	return false
}

// findNextAvailableIP finds the next available IP in the pool
func (p *IPPool) findNextAvailableIP() (net.IP, error) {
	ip := p.getFirstUsableIP()
	lastIP := p.getLastUsableIP()

	// Check all IPs from first to last (inclusive)
	for {
		if !p.isIPAllocated(ip) && !p.isIPReserved(ip) {
			return ip, nil
		}

		// If we've checked the last IP, we're done
		if ip.Equal(lastIP) {
			break
		}

		// Move to next IP if there are more to check
		ip = incrementIP(ip)

		// Safety check: don't go beyond last IP
		if isIPGreater(ip, lastIP) {
			break
		}
	}

	return nil, fmt.Errorf("no available IPs in pool")
}

// getFirstUsableIP returns the first usable IP in the network
func (p *IPPool) getFirstUsableIP() net.IP {
	ip := p.Network.IP.Mask(p.Network.Mask)
	return incrementIP(ip) // Skip network address
}

// getLastUsableIP returns the last usable IP in the network
func (p *IPPool) getLastUsableIP() net.IP {
	// Get the network IP as bytes
	networkIP := p.Network.IP.To4()
	if networkIP == nil {
		networkIP = p.Network.IP.To16()
	}

	// Convert to big.Int
	networkInt := new(big.Int).SetBytes(networkIP)

	// Calculate the size of the host portion
	ones, bits := p.Network.Mask.Size()
	hostBits := bits - ones

	// Calculate the number of addresses (2^hostBits)
	numAddresses := new(big.Int).Exp(big.NewInt(2), big.NewInt(int64(hostBits)), nil)

	// Calculate broadcast address (network + 2^hostBits - 1)
	broadcast := new(big.Int).Add(networkInt, numAddresses)
	broadcast.Sub(broadcast, big.NewInt(1))

	// Convert back to net.IP
	broadcastBytes := broadcast.Bytes()
	var broadcastIP net.IP
	if len(networkIP) == 4 {
		// IPv4
		broadcastIP = make(net.IP, 4)
		if len(broadcastBytes) <= 4 {
			copy(broadcastIP[4-len(broadcastBytes):], broadcastBytes)
		}
	} else {
		// IPv6
		broadcastIP = make(net.IP, 16)
		if len(broadcastBytes) <= 16 {
			copy(broadcastIP[16-len(broadcastBytes):], broadcastBytes)
		}
	}

	// Return address before broadcast (last usable)
	return decrementIP(broadcastIP)
}

// incrementIP increments an IP address by 1
func incrementIP(ip net.IP) net.IP {
	result := make(net.IP, len(ip))
	copy(result, ip)

	for i := len(result) - 1; i >= 0; i-- {
		result[i]++
		if result[i] != 0 {
			break
		}
	}

	return result
}

// decrementIP decrements an IP address by 1
func decrementIP(ip net.IP) net.IP {
	result := make(net.IP, len(ip))
	copy(result, ip)

	for i := len(result) - 1; i >= 0; i-- {
		if result[i] != 0 {
			result[i]--
			break
		}
		result[i] = 0xff
	}

	return result
}

// isIPGreater checks if ip1 > ip2
func isIPGreater(ip1, ip2 net.IP) bool {
	// Convert to big.Int for comparison
	val1 := new(big.Int).SetBytes(ip1.To16())
	val2 := new(big.Int).SetBytes(ip2.To16())
	return val1.Cmp(val2) > 0
}

// generatePoolID generates a unique ID for the IP pool
func generatePoolID(name string, network *net.IPNet) string {
	timestamp := time.Now().UnixNano()
	return fmt.Sprintf("pool-%s-%s-%d", name, network.IP.String(), timestamp)
}
