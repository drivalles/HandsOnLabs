// Package ldnet holds the network helpers of the server, as the selection of
// the local ports of the media of the calls.
package ldnet

import (
	"fmt"
	"ld-backend/internal/spec"
	"math/rand/v2"
	"sync"
)

// randomTries is how many random ports are tried before scanning the range
// for a free one, so a crowded range never makes the selection spin.
const randomTries = 32

// fullUsage is the share of the range in use from which the ports are taken
// in order instead of at random.
const fullUsage = 0.8

// PortsSelector hands out the free ports of a range, both ends included. It
// is safe for concurrent use.
//
// The ports are picked at random while the range is mostly free, and in
// order from the start of the range once more than 80% of it is in use. A
// range with MaxPort below MinPort, or the zero PortRange, has no ports.
type PortsSelector struct {
	usedPorts map[uint16]bool
	portRange ldspec.PortRange
	mu        sync.Mutex
}

// NewPortsSelector is a selector of the ports of portRange, all of them free.
func NewPortsSelector(portRange ldspec.PortRange) *PortsSelector {
	return &PortsSelector{
		usedPorts: make(map[uint16]bool),
		portRange: portRange,
		mu:        sync.Mutex{},
	}
}

// GetPort takes a free port of the range, or fails when all of them are in
// use. The port is in use until it is given back with ReleasePort.
func (s *PortsSelector) GetPort() (uint16, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	totalPorts := s.totalPorts()
	if len(s.usedPorts) >= totalPorts {
		return 0, fmt.Errorf("no ports available")
	}

	if float64(len(s.usedPorts))/float64(totalPorts) > fullUsage {
		return s.peekFirst()
	}
	return s.peekRandom()
}

// GetRTPPorts takes a free pair of ports for a RTP stream: an even port for
// the RTP and the next odd one for the RTCP. It fails when no such pair is
// free, even if some single ports are. Both ports are in use until each is
// given back with ReleasePort.
func (s *PortsSelector) GetRTPPorts() (uint16, uint16, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	totalPairs := s.totalPairs()
	if totalPairs == 0 || len(s.usedPorts)+2 > s.totalPorts() {
		return 0, 0, fmt.Errorf("no ports available")
	}

	if float64(len(s.usedPorts))/float64(s.totalPorts()) > fullUsage {
		return s.peekFirstPair()
	}
	return s.peekRandomPair()
}

// ReleasePort gives back a port taken with GetPort or GetRTPPorts, so it can
// be taken again; a pair of GetRTPPorts is given back one port at a time.
func (s *PortsSelector) ReleasePort(port uint16) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.usedPorts, port)
}

// GetUsedPorts are the ports in use, in no order.
func (s *PortsSelector) GetUsedPorts() []uint16 {
	s.mu.Lock()
	defer s.mu.Unlock()

	ports := make([]uint16, 0, len(s.usedPorts))
	for port := range s.usedPorts {
		ports = append(ports, port)
	}
	return ports
}

// totalPorts is the number of ports of the range, both ends included; the
// math is done on ints so a range ending at 65535 does not overflow.
func (s *PortsSelector) totalPorts() int {
	minPort, maxPort := int(s.portRange.MinPort), int(s.portRange.MaxPort)
	if maxPort == 0 || maxPort < minPort {
		return 0
	}
	return maxPort - minPort + 1
}

// firstPairPort is the first even port of the range, where the first RTP
// pair starts.
func (s *PortsSelector) firstPairPort() int {
	first := int(s.portRange.MinPort)
	if first%2 != 0 {
		first++
	}
	return first
}

// totalPairs is the number of even/odd pairs of ports inside the range.
func (s *PortsSelector) totalPairs() int {
	if s.totalPorts() == 0 {
		return 0
	}
	// the last pair must start at most one port before the end of the range
	lastStart := int(s.portRange.MaxPort) - 1
	first := s.firstPairPort()
	if lastStart < first {
		return 0
	}
	return (lastStart-first)/2 + 1
}

// peekFirst takes the first free port of the range.
func (s *PortsSelector) peekFirst() (uint16, error) {
	for i := int(s.portRange.MinPort); i <= int(s.portRange.MaxPort); i++ {
		port := uint16(i)
		if !s.usedPorts[port] {
			s.usedPorts[port] = true
			return port, nil
		}
	}
	return 0, fmt.Errorf("no ports available")
}

// peekFirstPair takes the first free RTP pair of the range.
func (s *PortsSelector) peekFirstPair() (uint16, uint16, error) {
	first := s.firstPairPort()
	for i := 0; i < s.totalPairs(); i++ {
		port := uint16(first + 2*i)
		if !s.usedPorts[port] && !s.usedPorts[port+1] {
			s.usedPorts[port] = true
			s.usedPorts[port+1] = true
			return port, port + 1, nil
		}
	}
	return 0, 0, fmt.Errorf("no ports available")
}

// peekRandom takes a random free port, falling back to the first free one
// after randomTries ports in use.
func (s *PortsSelector) peekRandom() (uint16, error) {
	totalPorts := s.totalPorts()
	for range randomTries {
		port := uint16(int(s.portRange.MinPort) + rand.IntN(totalPorts))
		if !s.usedPorts[port] {
			s.usedPorts[port] = true
			return port, nil
		}
	}
	return s.peekFirst()
}

// peekRandomPair takes a random free RTP pair, falling back to the first free
// one after randomTries pairs in use, so it fails instead of spinning when
// no pair is free.
func (s *PortsSelector) peekRandomPair() (uint16, uint16, error) {
	first, totalPairs := s.firstPairPort(), s.totalPairs()
	for range randomTries {
		port := uint16(first + 2*rand.IntN(totalPairs))
		if !s.usedPorts[port] && !s.usedPorts[port+1] {
			s.usedPorts[port] = true
			s.usedPorts[port+1] = true
			return port, port + 1, nil
		}
	}
	return s.peekFirstPair()
}
