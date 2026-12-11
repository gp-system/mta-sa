package mtanet

// Config holds native transport settings. ABI and tracing fields are supplied
// by the application after resolving its protocol and diagnostic settings.
type Config struct {
	WrapperPath      string
	NetModulePath    string
	ServerIDPath     string
	BindIP           string
	Port             uint16
	MaxPlayers       uint32
	ServerName       string
	ExpectedVersion  uint32
	VersionType      uint32
	PacketTrace      bool
	PacketTraceBytes int
}
