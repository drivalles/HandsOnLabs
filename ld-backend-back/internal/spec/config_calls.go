package ldspec

type CallsTestConfig struct {
	// WebRTCConfig is the audio of the users in the browser.
	WebRTC WebRTCConfig
	// SIPConfig is the calls to the contacts through the SIP trunk.
	SIP       SIPTestConfig
	AudioDirs AudioDirsConfig
}

// CallsConfig is the configuration of the calls of the dialer.
type CallsConfig struct {
	// WebRTCConfig is the audio of the users in the browser.
	WebRTC WebRTCConfig
	// SIPConfig is the calls to the contacts through the SIP trunk.
	SIP       SIPConfig
	AudioDirs AudioDirsConfig
}

func (cfg CallsTestConfig) ToCallsConfig() CallsConfig {
	return CallsConfig{
		WebRTC:    cfg.WebRTC,
		SIP:       cfg.SIP.ToSIPConfig(),
		AudioDirs: cfg.AudioDirs,
	}
}
