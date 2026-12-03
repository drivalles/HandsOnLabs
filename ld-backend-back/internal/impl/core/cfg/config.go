package ldcfg

import (
	"fmt"
	ldutils "ld-backend/internal/impl/core/utils"
	"ld-backend/internal/spec"
	"time"
)

var postgresIps = map[ldspec.TestNetwork]string{}
var cockroachIps = map[ldspec.TestNetwork]string{}
var ghlServerIps = map[ldspec.TestNetwork]string{}
var ldServerIps = map[ldspec.TestNetwork]string{}
var sipServerIps = map[ldspec.TestNetwork]string{}
var trunkServerIps = map[ldspec.TestNetwork]string{}
var telnyxServerIps = map[ldspec.TestNetwork]string{}
var stripeServerIps = map[ldspec.TestNetwork]string{}
var kafkaServerIps = map[ldspec.TestNetwork]string{}

var lanIp = "192.168.0.103"

func init() {
	postgresIps[ldspec.TestNetworkInternal] = "127.90.8.1"
	postgresIps[ldspec.TestNetworkVlan] = "10.5.0.5"

	// the nodes of the cluster, the driver connects to the first one up
	cockroachIps[ldspec.TestNetworkInternal] = "127.90.9.1,127.90.9.2,127.90.9.3"
	cockroachIps[ldspec.TestNetworkVlan] = "10.5.1.5,10.5.1.6,10.5.1.7"

	ghlServerIps[ldspec.TestNetworkInternal] = "127.90.22.1"
	ghlServerIps[ldspec.TestNetworkVlan] = "10.200.77.20"

	ldServerIps[ldspec.TestNetworkInternal] = "127.90.55.1"
	ldServerIps[ldspec.TestNetworkVlan] = "10.200.77.30"

	sipServerIps[ldspec.TestNetworkInternal] = "127.90.55.1"
	sipServerIps[ldspec.TestNetworkVlan] = "10.200.77.30"

	trunkServerIps[ldspec.TestNetworkInternal] = "127.90.10.1"
	trunkServerIps[ldspec.TestNetworkVlan] = "10.200.77.40"

	telnyxServerIps[ldspec.TestNetworkInternal] = "127.90.71.1"
	telnyxServerIps[ldspec.TestNetworkVlan] = "10.200.71.40"

	stripeServerIps[ldspec.TestNetworkInternal] = "127.90.61.1"
	stripeServerIps[ldspec.TestNetworkVlan] = "10.200.61.40"

	kafkaServerIps[ldspec.TestNetworkInternal] = "127.90.47.1"
	kafkaServerIps[ldspec.TestNetworkVlan] = "10.5.2.1"

}

func getIp(net ldspec.TestNetwork, ips map[ldspec.TestNetwork]string) string {
	if net == ldspec.TestNetworkLan {
		return lanIp
	}
	return ips[net]
}

type configService struct {
}

func (c configService) EventsTestConfig(net ldspec.TestNetwork) ldspec.EventsTestConfig {
	return ldspec.EventsTestConfig{
		KafkaIpAddr: kafkaServerIps[net],
	}
}

func NewConfigService() ldspec.TestConfigService {
	return &configService{}
}

func (c configService) InMemoryDBConfig() ldspec.DBTestConfig {
	return ldspec.DBTestConfig{
		Driver:             ldspec.SqliteDriver,
		InMemorySQLite:     true,
		SQLiteDir:          "",
		CoreDbName:         "ldcore",
		TestTenantName:     "testtenant",
		TestServerIp:       "",
		TestServerPort:     0,
		TestServerUser:     "",
		TestServerPassword: "",
	}
}

func (c configService) TestdataDBFolderConfig() ldspec.DBTestConfig {
	return ldspec.DBTestConfig{
		Driver:             ldspec.SqliteDriver,
		InMemorySQLite:     false,
		SQLiteDir:          "testdata/dbs",
		CoreDbName:         "ldcore",
		TestTenantName:     "testtenant",
		TestServerIp:       "",
		TestServerPort:     0,
		TestServerUser:     "",
		TestServerPassword: "",
	}
}

func (c configService) PostgresDBConfig(net ldspec.TestNetwork) ldspec.DBTestConfig {
	return ldspec.DBTestConfig{
		Driver:             ldspec.PostgresDriver,
		InMemorySQLite:     false,
		SQLiteDir:          "",
		CoreDbName:         "ldcore",
		TestTenantName:     "testtenant",
		TestServerIp:       getIp(net, postgresIps),
		TestServerPort:     5432,
		TestServerUser:     "postgres",
		TestServerPassword: "0n89ynyYNny0dfy0n8989uy",
	}
}

func (c configService) CockroachDBConfig(net ldspec.TestNetwork) ldspec.DBTestConfig {
	return ldspec.DBTestConfig{
		Driver:             ldspec.CockroachDBDriver,
		InMemorySQLite:     false,
		SQLiteDir:          "",
		CoreDbName:         "ldcore",
		TestTenantName:     "testtenant",
		TestServerIp:       getIp(net, cockroachIps),
		TestServerPort:     26257,
		TestServerUser:     "leaddial",
		TestServerPassword: "90y78dfgsy34587ny9um8h980",
	}
}

func (c configService) GHLTestConfig(net ldspec.TestNetwork) ldspec.GHLTestConfig {
	return ldspec.GHLTestConfig{
		SimulatorIPAddr:        getIp(net, ghlServerIps),
		SimulatorPort:          8686,
		SimulatorSharedKey:     "6b578567856785678n",
		SimulatorJWTKey:        ldutils.GenerateRandomString(32),
		SimulatorAppId:         "app1",
		SimulatorDelay:         50 * time.Millisecond,
		ClientCredentials:      ldspec.GHLClientCredentials{},
		ClientTimeout:          2 * time.Second,
		ConversationProviderId: ldutils.GenerateRandomString(12),
	}
}

func (c configService) InfoTestConfig(net ldspec.TestNetwork) ldspec.InfoTestConfig {
	dbConfig := c.PostgresDBConfig(net)
	if net == ldspec.TestNetworkInternal {
		dbConfig = c.TestdataDBFolderConfig()
	}
	return ldspec.InfoTestConfig{
		GHLDataSize: ldspec.GHLDataSmall,
		DB:          dbConfig,
		GHL:         c.GHLTestConfig(net),
		NodeId:      "test-node",
		JWTSecret:   ldutils.GenerateRandomString(32),
		Events:      c.EventsTestConfig(net),
		Stripe:      c.StripeTestConfig(net),
		Telnyx:      c.TelnyxTestConfig(net),
		Recordings: ldspec.RecordingsConfig{
			RecordingsDir: "testdata/recordings",
			RecordingsUrl: fmt.Sprintf("https://%s:8443/recordings", getIp(net, ldServerIps)),
		},
	}
}

func (c configService) SipConfig(net ldspec.TestNetwork) ldspec.SIPTestConfig {
	return ldspec.SIPTestConfig{
		TrunkName: "trunk-nosec",
		SIPAddr: ldspec.SIPServerAddr{
			Host: getIp(net, sipServerIps),
			Port: 5060,
		},
		Protocol: ldspec.UDP,
		MediaPorts: ldspec.PortRange{
			MinPort: 10000,
			MaxPort: 20000,
		},
		TLSCerts: c.TLSCertsTest(),
		TrunkAddr: ldspec.SIPServerAddr{
			Host: getIp(net, trunkServerIps),
			Port: 5060,
		},
		DigestAuth: ldspec.SIPAuth{},
		UAName:     "leaddial-test",
		Codecs:     ldspec.CODECS,
	}
}

func (c configService) SipSecureConfig(net ldspec.TestNetwork) ldspec.SIPTestConfig {
	return ldspec.SIPTestConfig{
		TrunkName: "trunk-sec",
		SIPAddr: ldspec.SIPServerAddr{
			Host: getIp(net, sipServerIps),
			Port: 5060,
		},
		Protocol: ldspec.TLS,
		MediaPorts: ldspec.PortRange{
			MinPort: 10000,
			MaxPort: 20000,
		},
		TLSCerts: c.TLSCertsTest(),
		TrunkAddr: ldspec.SIPServerAddr{
			Host: getIp(net, trunkServerIps),
			Port: 5060,
		},
		DigestAuth: ldspec.SIPAuth{},
		UAName:     "leaddial-test",
		Codecs:     ldspec.CODECS,
	}
}

func (c configService) SipFsConfig() ldspec.SIPTestConfig {
	net := ldspec.TestNetworkInternal
	return ldspec.SIPTestConfig{
		TrunkName: "trunk-fs",
		SIPAddr: ldspec.SIPServerAddr{
			Host: getIp(net, sipServerIps),
			Port: 5060,
		},
		Protocol: ldspec.UDP,
		MediaPorts: ldspec.PortRange{
			MinPort: 10000,
			MaxPort: 20000,
		},
		TLSCerts: c.TLSCertsTest(),
		TrunkAddr: ldspec.SIPServerAddr{
			Host: "127.10.6.1",
			Port: 5060,
		},
		DigestAuth: ldspec.SIPAuth{
			Username: "1004",
			Password: "1234",
		},
		UAName: "leaddial-test",
		Codecs: ldspec.CODECS,
	}
}

func (c configService) CallsConfig(net ldspec.TestNetwork) ldspec.CallsTestConfig {
	sipCfg := c.SipConfig(net)
	return ldspec.CallsTestConfig{
		WebRTC: ldspec.WebRTCConfig{
			WebRTCPorts: ldspec.PortRange{
				MinPort: 10000,
				MaxPort: 20000,
			},
			IPAddr: getIp(net, ldServerIps),
			Codec:  ldspec.OPUS,
		},
		SIP: sipCfg,
		AudioDirs: ldspec.AudioDirsConfig{
			IvrDir: "testdata/ivr",
			Recordings: ldspec.RecordingsConfig{
				RecordingsDir: "testdata/recordings",
				RecordingsUrl: fmt.Sprintf("https://%s:8443/recordings", getIp(net, ldServerIps)),
			},
		},
	}
}

func (c configService) CallsSecureConfig(net ldspec.TestNetwork) ldspec.CallsTestConfig {
	sipCfg := c.SipSecureConfig(net)
	return ldspec.CallsTestConfig{
		WebRTC: ldspec.WebRTCConfig{
			WebRTCPorts: ldspec.PortRange{
				MinPort: 10000,
				MaxPort: 20000,
			},
			IPAddr: getIp(net, ldServerIps),
			Codec:  ldspec.OPUS,
		},
		SIP: sipCfg,
		AudioDirs: ldspec.AudioDirsConfig{
			IvrDir: "testdata/ivr",
			Recordings: ldspec.RecordingsConfig{
				RecordingsDir: "testdata/recordings",
				RecordingsUrl: fmt.Sprintf("https://%s:8443/recordings", getIp(net, ldServerIps)),
			},
		},
	}
}

func (c configService) CallsFsConfig() ldspec.CallsTestConfig {
	net := ldspec.TestNetworkInternal
	sipCfg := c.SipFsConfig()
	return ldspec.CallsTestConfig{
		WebRTC: ldspec.WebRTCConfig{
			WebRTCPorts: ldspec.PortRange{
				MinPort: 10000,
				MaxPort: 20000,
			},
			IPAddr: getIp(net, ldServerIps),
			Codec:  ldspec.OPUS,
		},
		SIP: sipCfg,
		AudioDirs: ldspec.AudioDirsConfig{
			IvrDir: "testdata/ivr",
			Recordings: ldspec.RecordingsConfig{
				RecordingsDir: "testdata/recordings",
				RecordingsUrl: fmt.Sprintf("https://%s:8443/recordings", getIp(net, ldServerIps)),
			},
		},
	}
}

func (c configService) LDAppTestConfig(net ldspec.TestNetwork) ldspec.LDAppTestConfig {
	certs := c.TLSCertsTest()
	return ldspec.LDAppTestConfig{
		EnvName: "local",
		Web: ldspec.WebConfig{
			IPAddr:           getIp(net, ldServerIps),
			Hostname:         getIp(net, ldServerIps),
			BaseURL:          "https://" + getIp(net, ldServerIps) + ":8443",
			HTTPPort:         8443,
			JWTSecret:        ldutils.GenerateRandomString(32),
			RecordingsDir:    "testdata/recordings",
			WebDialerDir:     "testdata/web/ld-dialer",
			WebTemplateDir:   "testdata/web/template",
			WebSupervisorDir: "testdata/web/ld-supervisor",
			WebSysAdminDir:   "testdata/web/ld-sysadm",
			Certs:            certs,
		},
		Info:  c.InfoTestConfig(net),
		Calls: c.CallsConfig(net),
	}
}

func (c configService) TelnyxTestConfig(net ldspec.TestNetwork) ldspec.TelnyxTestConfig {
	return ldspec.TelnyxTestConfig{
		IPAddr: getIp(net, telnyxServerIps),
		Port:   7766,
		ApiKey: "u890fg0y89ny708ndfy87dfgy87n0",
	}
}

func (c configService) StripeTestConfig(net ldspec.TestNetwork) ldspec.StripeTestConfig {
	return ldspec.StripeTestConfig{
		IPAddr: getIp(net, telnyxServerIps),
		Port:   9988,
		ApiKey: "98ut45n8y0t6723456ee6w4546x3wwes",
	}
}

func (c configService) TLSCertsTest() ldspec.TLSCerts {
	return ldspec.TLSCerts{
		CAFile:        "testdata/certs/ca.crt",
		CertFile:      "testdata/certs/certificate.crt",
		KeyFile:       "testdata/certs/certificate.key",
		FullChainFile: "testdata/certs/fullchain.crt",
	}
}
