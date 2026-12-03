package ldghl

import (
	"encoding/json"
	"fmt"
	lddata "ld-backend/internal/impl/core/data"
	"ld-backend/internal/spec"
	"net"
	"time"
)

// StartGHLTestServer runs a simulator with generated data of the size on the
// configuration, and returns when it accepts connections; it fails when the
// server does not start, as when another server has the port.
func StartGHLTestServer(cfg ldspec.GHLTestConfig, size ldspec.GHLDataSize) (ldspec.GHLServerSimulator, error) {
	server := NewGHLTestServerWithData(cfg, size)
	started := make(chan error, 1)
	go func() { started <- server.StartRunning() }()
	err := waitForServer(cfg.SimulatorAddr(), 5*time.Second, started)
	if err != nil {
		return server, err
	}
	return server, nil
}

// waitForServer waits until the address accepts connections; it fails when
// the server ends before, or after the timeout.
func waitForServer(address string, timeout time.Duration, started <-chan error) error {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		select {
		case err := <-started:
			return fmt.Errorf("GHL test server on %s ended: %v", address, err)
		default:
		}
		conn, err := net.DialTimeout("tcp", address, 50*time.Millisecond)
		if err == nil {
			_ = conn.Close()
			// a server that cannot listen ends right away, while another one
			// has the port
			select {
			case err := <-started:
				return fmt.Errorf("GHL test server on %s ended: %v", address, err)
			case <-time.After(20 * time.Millisecond):
				return nil
			}
		}
		time.Sleep(20 * time.Millisecond)
	}
	return fmt.Errorf("GHL test server is not listening on %s", address)
}

func NewGHLTestServerWithData(cfg ldspec.GHLTestConfig, size ldspec.GHLDataSize) ldspec.GHLServerSimulator {
	server := NewGHLServerSimulator(cfg)
	server.GenerateData(size)
	return server
}

func NewGHLTestService(cfg ldspec.GHLTestConfig, provider ldspec.GHLAuthProvider) (ldspec.GHLService, error) {
	service, err := NewGHLServiceImpl(cfg.ToGHLConfig(), provider)
	if err != nil {
		return nil, err
	}
	return service, nil
}

func EncryptGHLUserDataWithKey(sharedKey string, data *ldspec.GHLUserData) (string, error) {
	ghlCrypt := lddata.NewAesCrypt(sharedKey)
	dataStr, err := json.Marshal(data)
	if err != nil {
		return "", err
	}
	return ghlCrypt.Encrypt(string(dataStr))
}
