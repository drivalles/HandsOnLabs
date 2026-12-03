package ldspec

// TLSCerts are the files of the TLS certificates of the server.
type TLSCerts struct {
	// CertFile is the certificate of the server.
	CertFile string
	// KeyFile is the private key of the certificate.
	KeyFile string
	// CAFile is the certificate authority the SIP peers are verified with;
	// empty uses the certificates of the system.
	CAFile string
	// FullChainFile is the certificate with its chain, served by the HTTPS
	// server.
	FullChainFile string
}

// PortRange is a range of ports, both ends included.
type PortRange struct {
	// MinPort is the first port of the range.
	MinPort uint16
	// MaxPort is the last port of the range.
	MaxPort uint16
}

// TestNetwork is the network the test servers and simulators are reached on;
// it selects their addresses.
type TestNetwork string

const (
	// TestNetworkInternal is the loopback addresses (127.90.x.x) of the
	// servers running on the same machine as the tests.
	TestNetworkInternal TestNetwork = "internal"
	// TestNetworkVlan is the addresses of the servers on the virtual network
	// of the containers.
	TestNetworkVlan TestNetwork = "vlan"
	// TestNetworkLan is the address of the machine on the local network,
	// where all the servers run.
	TestNetworkLan TestNetwork = "lan"
)

type RecordingsConfig struct {
	RecordingsDir string
	// RecordingsUrl is the base url the recordings are served from, as
	// https://host/recordings; the url of a recording is the base url and
	// its file name.
	RecordingsUrl string
}
