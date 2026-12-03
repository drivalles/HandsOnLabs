package ldnet_test

import (
	ldnet "ld-backend/internal/impl/core/net"
	"ld-backend/internal/spec"
	"sync"
	"testing"
)

func TestPortsSelector(t *testing.T) {
	pRange := ldspec.PortRange{MinPort: 10000, MaxPort: 10009}
	selector := ldnet.NewPortsSelector(pRange)
	ports := make(map[uint16]bool)
	for i := 0; i < 10; i++ {
		port, err := selector.GetPort()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if ports[port] {
			t.Fatalf("port %d was already used", port)
		}
		ports[port] = true
	}
	_, err := selector.GetPort()
	if err == nil {
		t.Fatal("expected error")
	}

	usedPorts := selector.GetUsedPorts()
	if len(usedPorts) != 10 {
		t.Fatalf("expected 10 used ports, got %d", len(usedPorts))
	}

	for _, port := range usedPorts {
		selector.ReleasePort(port)
	}

	usedPorts = selector.GetUsedPorts()
	if len(usedPorts) != 0 {
		t.Fatalf("expected 0 used ports, got %d", len(usedPorts))
	}
}

func TestPortsSelectorConcurrent(t *testing.T) {
	pRange := ldspec.PortRange{MinPort: 10000, MaxPort: 10009}
	selector := ldnet.NewPortsSelector(pRange)
	ports := sync.Map{}
	wg := sync.WaitGroup{}
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go testPortsGetPort(selector, t, &ports, &wg)
	}
	wg.Wait()
	_, err := selector.GetPort()
	if err == nil {
		t.Fatal("expected error")
	}

	usedPorts := selector.GetUsedPorts()
	if len(usedPorts) != 10 {
		t.Fatalf("expected 10 used ports, got %d", len(usedPorts))
	}

	for _, port := range usedPorts {
		selector.ReleasePort(port)
	}

	usedPorts = selector.GetUsedPorts()
	if len(usedPorts) != 0 {
		t.Fatalf("expected 0 used ports, got %d", len(usedPorts))
	}
}

func testPortsGetPort(selector *ldnet.PortsSelector, t *testing.T, ports *sync.Map, wg *sync.WaitGroup) {
	port, err := selector.GetPort()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	_, ok := ports.Load(port)
	if ok {
		t.Fatalf("port %d was already used", port)
	}
	ports.Store(port, true)
	wg.Done()
}

func TestPortsSelectorIncludesBothEnds(t *testing.T) {
	selector := ldnet.NewPortsSelector(ldspec.PortRange{MinPort: 10000, MaxPort: 10001})
	got := map[uint16]bool{}
	for i := 0; i < 2; i++ {
		port, err := selector.GetPort()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		got[port] = true
	}
	if !got[10000] || !got[10001] {
		t.Fatalf("expected ports 10000 and 10001, got %v", got)
	}
	if _, err := selector.GetPort(); err == nil {
		t.Fatal("expected error")
	}
}

func TestPortsSelectorRangeEnd(t *testing.T) {
	selector := ldnet.NewPortsSelector(ldspec.PortRange{MinPort: 65530, MaxPort: 65535})
	for i := 0; i < 6; i++ {
		if _, err := selector.GetPort(); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	}
	if _, err := selector.GetPort(); err == nil {
		t.Fatal("expected error")
	}
	selector.ReleasePort(65535)
	port, err := selector.GetPort()
	if err != nil || port != 65535 {
		t.Fatalf("expected port 65535, got %d, %v", port, err)
	}
}

func TestPortsSelectorEmptyRange(t *testing.T) {
	for _, pRange := range []ldspec.PortRange{{}, {MinPort: 10010, MaxPort: 10000}} {
		selector := ldnet.NewPortsSelector(pRange)
		if _, err := selector.GetPort(); err == nil {
			t.Fatalf("expected error for %v", pRange)
		}
		if _, _, err := selector.GetRTPPorts(); err == nil {
			t.Fatalf("expected error for %v", pRange)
		}
	}
}

func TestPortsSelectorRTPPorts(t *testing.T) {
	// an odd start leaves 10001 out of the pairs: 10002/3, 10004/5, 10006/7
	selector := ldnet.NewPortsSelector(ldspec.PortRange{MinPort: 10001, MaxPort: 10007})
	for i := 0; i < 3; i++ {
		rtp, rtcp, err := selector.GetRTPPorts()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if rtp%2 != 0 || rtcp != rtp+1 || rtp < 10002 || rtcp > 10007 {
			t.Fatalf("bad pair %d/%d", rtp, rtcp)
		}
	}
	if _, _, err := selector.GetRTPPorts(); err == nil {
		t.Fatal("expected error")
	}
}

func TestPortsSelectorRTPPortsNoFreePair(t *testing.T) {
	// the even ports are taken, so no pair is free though half the range is
	selector := ldnet.NewPortsSelector(ldspec.PortRange{MinPort: 10000, MaxPort: 10099})
	for i := 0; i < 100; i++ {
		if _, err := selector.GetPort(); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	}
	for port := uint16(10001); port < 10100; port += 2 {
		selector.ReleasePort(port)
	}
	if _, _, err := selector.GetRTPPorts(); err == nil {
		t.Fatal("expected error")
	}
}
