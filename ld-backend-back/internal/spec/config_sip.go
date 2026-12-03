package ldspec

type SIPTestConfig struct {
	TrunkName string
	// SIPAddr is the address and port the SIP server listens on.
	SIPAddr SIPServerAddr
	// Protocol is the SIP transport, as TLS.
	Protocol SIPProtocol
	// MediaPorts are the UDP ports of the RTP media of the calls.
	MediaPorts PortRange
	// TLSCerts are the TLS certificates of the SIP server.
	TLSCerts TLSCerts
	// TrunkAddr is the SIP trunk the calls are sent to.
	TrunkAddr  SIPServerAddr
	DigestAuth SIPAuth
	// UAName is the default name of the SIP user agent.
	UAName string
	// Codecs are the codecs offered to the trunk, by preference.
	Codecs []RTCCodec
}

func (cfg SIPTestConfig) ToSIPConfig() SIPConfig {
	return SIPConfig{
		SIPAddr:      cfg.SIPAddr,
		Protocol:     cfg.Protocol,
		MediaPorts:   cfg.MediaPorts,
		TLSCerts:     cfg.TLSCerts,
		TrunkAddr:    cfg.TrunkAddr,
		TelnyxApiKey: "",
		DigestAuth:   cfg.DigestAuth,
		UAName:       cfg.UAName,
		Codecs:       cfg.Codecs,
	}
}

// SIPConfig is the configuration of the SIP calls to the contacts.
type SIPConfig struct {
	// SIPAddr is the address and port the SIP server listens on.
	SIPAddr SIPServerAddr
	// Protocol is the SIP transport, as TLS.
	Protocol SIPProtocol
	// MediaPorts are the UDP ports of the RTP media of the calls.
	MediaPorts PortRange
	// TLSCerts are the TLS certificates of the SIP server.
	TLSCerts TLSCerts
	// TrunkAddr is the SIP trunk the calls are sent to.
	TrunkAddr SIPServerAddr
	// TelnyxApiKey is the key of the Telnyx API, when the trunk is Telnyx.
	TelnyxApiKey string
	// DigestAuth are the credentials of the trunk; empty when the trunk does
	// not ask for them.
	DigestAuth SIPAuth
	// UAName is the default name of the SIP user agent.
	UAName string
	// Codecs are the codecs offered to the trunk, by preference.
	Codecs []RTCCodec
}

// SIPServerAddr is the address of a SIP server.
type SIPServerAddr struct {
	// Host is the address of the SIP server.
	Host string
	// Port is the port of the SIP server.
	Port int
}

// SIPProtocol is the transport of the SIP messages.
type SIPProtocol string

const (
	// UDP sends the SIP messages over UDP.
	UDP SIPProtocol = "UDP"
	// TCP sends the SIP messages over TCP.
	TCP SIPProtocol = "TCP"
	// TLS sends the SIP messages over TLS, with the TLSCerts of the server.
	TLS SIPProtocol = "TLS"
)

// SIPAuth are the credentials of the SIP digest authentication.
type SIPAuth struct {
	// Username is the username of the SIP digest authentication.
	Username string
	// Password is the password of the SIP digest authentication.
	Password string
}
