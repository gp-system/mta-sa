package protocol

import "fmt"

const (
	ResourceFileMap byte = iota
	ResourceFileScript
	ResourceFileClientScript
	ResourceFileConfig
	ResourceFileClientConfig
	ResourceFileHTML
	ResourceFileClientFile
)

type DummyElement struct {
	ID       ElementID
	ParentID ElementID
	Name     string
	TypeName string
}

func EncodeDummyEntities(elements []DummyElement) (OutboundPacket, error) {
	return encodeDummyEntities(CodecMTA16, MTA16.MaxBitStreamVersion, elements)
}

func EncodeDummyEntitiesForProfile(profile Profile, wireVersion uint16, elements []DummyElement) (OutboundPacket, error) {
	return encodeDummyEntities(profile.Codec, wireVersion, elements)
}

func encodeDummyEntities(codec CodecFamily, wireVersion uint16, elements []DummyElement) (OutboundPacket, error) {
	w := &Writer{}
	w.CompressedUint32(uint32(len(elements)))
	for _, element := range elements {
		if err := w.ElementID(element.ID); err != nil {
			return OutboundPacket{}, err
		}
		w.Byte(0) // CElement::DUMMY
		if err := w.ElementID(element.ParentID); err != nil {
			return OutboundPacket{}, err
		}
		w.Byte(0)             // interior
		w.CompressedUint16(0) // dimension
		w.Bit(false)          // not attached
		w.Bit(true)           // collisions enabled
		if codec == CodecNeon202608 || wireVersion >= 0x56 {
			w.Bit(true) // call propagation enabled
		}
		w.CompressedUint16(0) // synchronized custom data count
		if len(element.Name) > 0xffff {
			return OutboundPacket{}, fmt.Errorf("element name too long")
		}
		w.CompressedUint16(uint16(len(element.Name)))
		w.Raw([]byte(element.Name))
		w.Byte(1) // CElement's initial sync time context
		if len(element.TypeName) > 0xffff {
			return OutboundPacket{}, fmt.Errorf("element type name too long")
		}
		w.CompressedUint16(uint16(len(element.TypeName)))
		w.Raw([]byte(element.TypeName))
		w.Bit(false) // zero position is omitted
	}
	return HighPriorityPacket(PacketEntityAdd, w.Bytes()), nil
}

type ResourceFile struct {
	Name         string
	Type         byte
	CRC32        uint32
	MD5          [16]byte
	Size         uint64
	AutoDownload bool
}

type ResourceStart struct {
	Name                  string
	NetID                 uint16
	RootElementID         ElementID
	DynamicRootElementID  ElementID
	NoCacheScriptCount    uint16
	MinServerVersion      string
	MinClientVersion      string
	OOP                   bool
	DownloadPriorityGroup int32
	Files                 []ResourceFile
	ClientExports         []string
}

// EncodeResourceStart16 writes the mutually supported MTA 1.6 layout up to
// bitstream revision 0x8f. The 1.7 layout is different and must not use this
// function.
func EncodeResourceStart16(resource ResourceStart) (OutboundPacket, error) {
	return encodeResourceStart(CodecMTA16, MTA16.MaxBitStreamVersion, resource, nil)
}

func EncodeResourceStartForProfile(profile Profile, wireVersion uint16, resource ResourceStart, startCounter uint32) (OutboundPacket, error) {
	if profile.Codec == CodecNeon202608 {
		return encodeResourceStart(profile.Codec, wireVersion, resource, &startCounter)
	}
	return encodeResourceStart(profile.Codec, wireVersion, resource, nil)
}

func encodeResourceStart(codec CodecFamily, wireVersion uint16, resource ResourceStart, startCounter *uint32) (OutboundPacket, error) {
	w := &Writer{}
	if err := w.ByteString(resource.Name); err != nil {
		return OutboundPacket{}, err
	}
	if startCounter != nil {
		if *startCounter == 0 {
			return OutboundPacket{}, fmt.Errorf("Neon resource start counter must be non-zero")
		}
		w.Uint32(*startCounter)
	}
	w.Uint16(resource.NetID)
	if err := w.ElementID(resource.RootElementID); err != nil {
		return OutboundPacket{}, err
	}
	if err := w.ElementID(resource.DynamicRootElementID); err != nil {
		return OutboundPacket{}, err
	}
	if codec == CodecNeon202608 || wireVersion >= 0x26 {
		w.Uint16(resource.NoCacheScriptCount)
	}
	if codec == CodecNeon202608 || wireVersion >= 0x32 {
		if err := w.String(resource.MinServerVersion); err != nil {
			return OutboundPacket{}, err
		}
		if err := w.String(resource.MinClientVersion); err != nil {
			return OutboundPacket{}, err
		}
	}
	if codec == CodecNeon202608 || wireVersion >= 0x45 {
		w.Bit(resource.OOP)
	}
	if codec == CodecNeon202608 || wireVersion >= 0x62 {
		w.Int32(resource.DownloadPriorityGroup)
	}
	for _, file := range resource.Files {
		w.Byte('F')
		if err := w.ByteString(file.Name); err != nil {
			return OutboundPacket{}, err
		}
		w.Byte(file.Type)
		w.Uint32(file.CRC32)
		w.Raw(file.MD5[:])
		w.Float64(float64(file.Size))
		if file.Type == ResourceFileClientFile {
			w.Bit(file.AutoDownload)
		}
	}
	for _, export := range resource.ClientExports {
		w.Byte('E')
		if err := w.ByteString(export); err != nil {
			return OutboundPacket{}, err
		}
	}
	return HighPriorityPacket(PacketResourceStart, w.Bytes()), nil
}

// EncodeResourceStop follows CResourceStopPacket in stock MTA 1.6 commit
// c4207a71dec07cd18a24d7cd3f09b3c42b50dfc9a and MTANeon commit
// d47a9696d7f10a8e78fcf1f04d268cc21853f7de. Both clients read exactly one
// little-endian 16-bit resource network ID.
func EncodeResourceStop(resourceID uint16) OutboundPacket {
	w := &Writer{}
	w.Uint16(resourceID)
	return HighPriorityPacket(PacketResourceStop, w.Bytes())
}

// EncodeEntityRemove removes the resource roots after RESOURCE_STOP. The
// entity packet is a sequence of 17-bit element IDs, with no count prefix.
// Audited against CEntityRemovePacket::Write / Packet_EntityRemove on both pins.
func EncodeEntityRemove(elements []ElementID) (OutboundPacket, error) {
	w := &Writer{}
	if len(elements) == 0 {
		return OutboundPacket{}, fmt.Errorf("entity remove: empty list")
	}
	for _, element := range elements {
		if err := w.ElementID(element); err != nil {
			return OutboundPacket{}, err
		}
	}
	return HighPriorityPacket(PacketEntityRemove, w.Bytes()), nil
}
