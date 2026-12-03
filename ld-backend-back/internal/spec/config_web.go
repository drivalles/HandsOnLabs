package ldspec

// WebConfig is the configuration of the HTTPS server of the app pages, the
// API and the dialer signals.
type WebConfig struct {
	// IPAddr is the address the server listens on.
	IPAddr string
	// Hostname is the public name of the server, also used as the hostname
	// of the SIP user agent.
	Hostname string
	// Certs are the TLS certificates of the server.
	Certs TLSCerts
	// BaseURL is the public url of the server, as https://host:port; the
	// recordings are served under it.
	BaseURL string
	// HTTPPort is the port of the HTTPS server.
	HTTPPort int
	// JWTSecret signs the tokens of the dialer sessions of the users.
	JWTSecret string
	// WebSupervisorDir is the folder of the manager web app.
	WebSupervisorDir string
	// WebSysAdminDir is the folder of the system admin web app.
	WebSysAdminDir string
	// WebDialerDir is the folder of the dialer web app, served under
	// /ld-dialer; it holds the ld-dialer-{version}.js builds.
	WebDialerDir string
	// RecordingsDir is the folder of the recordings of the calls.
	RecordingsDir string
	// WebTemplateDir is the folder of the page templates, the *.tpl files.
	WebTemplateDir string
	// MetricsPassword is the password to access the metrics.
	MetricsPassword string
	// MetricsIPAddr is the address the metrics server listens on.
	MetricsIPAddr string
	// MetricsPort is the port of the HTTPS metrics server; 0 disables it.
	MetricsPort int
}
