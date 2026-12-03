package ldspec

// RTCCodec is an audio codec of the WebRTC and SIP calls.
type RTCCodec string

const (
	// NONE is no codec selected.
	NONE RTCCodec = ""
	// PCMU is G.711 µ-law, 8 kHz.
	PCMU RTCCodec = "pcmu"
	// PCMA is G.711 A-law, 8 kHz.
	PCMA RTCCodec = "pcma"
	// G722 is G.722 wideband, 16 kHz.
	G722 RTCCodec = "g722"
	// OPUS is Opus, the codec of the WebRTC calls.
	OPUS RTCCodec = "opus"
)

// CODECS are all the supported codecs, by preference.
var CODECS = []RTCCodec{OPUS, G722, PCMU, PCMA}

type AudioDirsConfig struct {
	Recordings RecordingsConfig
	// IvrDir is the folder of the audio files played in the calls, as the
	// voicemail drop.
	IvrDir string
}
