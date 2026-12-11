package protocol

import "fmt"

const MixedMTA16Neon = "mta-1.6+mtasa-neon-2026.08"

type CodecFamily uint8

const (
	CodecMTA16 CodecFamily = iota
	CodecNeon202608
)

type Profile struct {
	Name                string
	Codec               CodecFamily
	MinBitStreamVersion uint16
	MaxBitStreamVersion uint16
	NetCodeVersion      uint16
	ServerNetVersion    uint32
	VersionType         uint32
	ServerVersion       string
}

// MTA16 is deliberately capped one bitstream revision below the April 2026
// resource-generation addition. The current release/1.6.0 branch contains an
// asymmetric transition: its server writes the generation, while its client
// resource reader still uses the older layout. Capping at 0x8f produces the
// mutually understood 1.6 wire layout used by existing alternative servers.
var MTA16 = Profile{
	Name:                "mta-1.6",
	Codec:               CodecMTA16,
	MinBitStreamVersion: 0x62,
	MaxBitStreamVersion: 0x8f,
	NetCodeVersion:      0x1da,
	ServerNetVersion:    0x0ab,
	VersionType:         0x09,
	ServerVersion:       "1.6.0-9.23312.0",
}

// MTANeon202608 is pinned to the public neon-2026.08.30.185 release. Neon
// resets the 1.7 bitstream epoch to 0x30 and uses branch ID 4 for non-public
// MTA connections, producing DM netcode 0x41e6. Do not silently update these
// values when Neon publishes a new protocol epoch.
var MTANeon202608 = Profile{
	Name:                "mtasa-neon-2026.08",
	Codec:               CodecNeon202608,
	MinBitStreamVersion: 0x3d,
	MaxBitStreamVersion: 0x3d,
	NetCodeVersion:      0x41e6,
	ServerNetVersion:    0x0ad,
	VersionType:         0x05,
	ServerVersion:       "1.7.0-5.00185.0",
}

// MTAMaster17 documents an older development snapshot. Its resource packet
// layout is intentionally not exposed as a runnable profile.
var MTAMaster17 = Profile{
	Name:                "mta-1.7-dev",
	Codec:               CodecNeon202608,
	MinBitStreamVersion: 0x30,
	MaxBitStreamVersion: 0x30,
	NetCodeVersion:      0x1df,
	ServerNetVersion:    0x0ad,
	VersionType:         0x07,
	ServerVersion:       "1.7.0-7.00000.0",
}

func ProfileByName(name string) (Profile, error) {
	switch name {
	case "", MTA16.Name:
		return MTA16, nil
	case MTANeon202608.Name, "mtasa-neon", "neon":
		return MTANeon202608, nil
	case MTAMaster17.Name:
		return Profile{}, fmt.Errorf("profile %q is documented but not enabled: generic MTA 1.7 requires a separately pinned codec", name)
	default:
		return Profile{}, fmt.Errorf("unknown MTA protocol profile %q", name)
	}
}

func ProfilesByName(name string) ([]Profile, error) {
	if name == MixedMTA16Neon || name == "multi" || name == "mta+neon" {
		return []Profile{MTA16, MTANeon202608}, nil
	}
	profile, err := ProfileByName(name)
	if err != nil {
		return nil, err
	}
	return []Profile{profile}, nil
}

func MatchProfile(profiles []Profile, netCodeVersion uint16) (Profile, bool) {
	for _, profile := range profiles {
		if profile.NetCodeVersion == netCodeVersion {
			return profile, true
		}
	}
	return Profile{}, false
}

// HandshakeBitStreamVersion returns the newest bitstream every configured
// client can accept before its protocol family is known.
func HandshakeBitStreamVersion(profiles []Profile) (uint16, error) {
	if len(profiles) == 0 {
		return 0, fmt.Errorf("at least one protocol profile is required")
	}
	version := profiles[0].MaxBitStreamVersion
	for _, profile := range profiles[1:] {
		if profile.MaxBitStreamVersion < version {
			version = profile.MaxBitStreamVersion
		}
	}
	return version, nil
}

// NativeTransportProfile selects the newest server net-module ABI required by
// a profile set. Newer net modules retain the connection transport needed by
// the older MTA client; application packet compatibility remains in Go.
func NativeTransportProfile(profiles []Profile) (Profile, error) {
	if len(profiles) == 0 {
		return Profile{}, fmt.Errorf("at least one protocol profile is required")
	}
	selected := profiles[0]
	for _, profile := range profiles[1:] {
		if profile.ServerNetVersion > selected.ServerNetVersion {
			selected = profile
		}
	}
	return selected, nil
}

func (p Profile) Negotiate(client, advertised uint16) uint16 {
	version := p.MaxBitStreamVersion
	if advertised < version {
		version = advertised
	}
	if client < version {
		version = client
	}
	return version
}
