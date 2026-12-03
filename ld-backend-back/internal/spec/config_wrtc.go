package ldspec

// WebRTCConfig is the configuration of the WebRTC audio of the users.
type WebRTCConfig struct {
	// WebRTCPorts are the UDP ports of the WebRTC media; the minimum must be
	// at least 1000.
	WebRTCPorts PortRange
	// IPAddr is the address of the WebRTC media.
	IPAddr string
	// Codec is the audio codec of the WebRTC calls.
	Codec RTCCodec
}
