package protocol

import "errors"

type BulletSync struct {
	Weapon     byte
	Start, End Vector3
	Damage     float32
	Zone       byte
	HitElement ElementID
}

var errCombat = errors.New("invalid combat sync")

func (b BulletSync) valid() bool {
	x, y, z := b.End.X-b.Start.X, b.End.Y-b.Start.Y, b.End.Z-b.Start.Z
	for _, v := range []Vector3{b.Start, b.End} {
		if v.X < -8192 || v.X > 8192 || v.Y < -8192 || v.Y > 8192 {
			return false
		}
	}
	return b.Weapon >= 22 && b.Weapon <= 34 && validMotion(b.Start, b.End) && x*x+y*y+z*z >= 0.0001 && x*x+y*y+z*z <= 160000 && b.Damage >= 0 && b.Damage <= 200 && b.Zone <= 9 && (b.Damage == 0 || b.HitElement > 0 && b.HitElement <= MaxElementID)
}
func DecodeBulletSync(p Profile, data []byte) (b BulletSync, err error) {
	r := NewReader(data)
	b.HitElement = InvalidElementID
	if b.Weapon, err = r.Byte(); err != nil {
		return
	}
	if b.Start, err = readPosition(r, positionBits(p)); err != nil {
		return
	}
	if b.End, err = readPosition(r, positionBits(p)); err != nil {
		return
	}
	hit, err := r.Bit()
	if err != nil {
		return
	}
	if hit {
		if b.Damage, err = readFloatAsBits(r, 16, 0, 200); err != nil {
			return
		}
		if b.Zone, err = r.Byte(); err != nil {
			return
		}
		if b.HitElement, err = r.ElementID(); err != nil {
			return
		}
		if b.HitElement == InvalidElementID {
			b.Damage = 0
		} else if b.HitElement == 0 || b.HitElement > MaxElementID {
			return b, errCombat
		}
	}
	if !b.valid() {
		return b, errCombat
	}
	return b, paddingOnly(r)
}
func EncodeBulletSync(p Profile, id ElementID, b BulletSync) (OutboundPacket, error) {
	w := &Writer{}
	if id == 0 || id > MaxElementID || !b.valid() {
		return OutboundPacket{}, errCombat
	}
	w.ElementID(id)
	w.Byte(b.Weapon)
	writePosition(w, b.Start, positionBits(p))
	writePosition(w, b.End, positionBits(p))
	w.Bit(b.Damage > 0)
	if b.Damage > 0 {
		writeFloatAsBits(w, b.Damage, 16, 0, 200)
		w.Byte(b.Zone)
		w.ElementID(b.HitElement)
	}
	return OutboundPacket{ID: PacketPlayerBulletSync, Payload: w.Bytes(), Priority: PriorityMedium, Reliability: Reliable}, nil
}

// The client emits TASK_SIMPLE_BE_HIT with a 57-bit body.
const TaskSimpleBeHit = 1008

type PedTask struct {
	Attacker           ElementID
	Part, Side, Weapon byte
}

func (t PedTask) valid() bool {
	return t.Attacker > 0 && t.Attacker <= MaxElementID && t.Part <= 9 && t.Side <= 3 && t.Weapon <= 59
}
func DecodePedTask(data []byte) (t PedTask, err error) {
	r := NewReader(data)
	kind, err := r.Uint16()
	if err != nil || kind != TaskSimpleBeHit {
		return t, errCombat
	}
	if t.Attacker, err = r.ElementID(); err != nil {
		return
	}
	if t.Part, err = r.Byte(); err != nil {
		return
	}
	if t.Side, err = r.Byte(); err != nil {
		return
	}
	if t.Weapon, err = r.Byte(); err != nil {
		return
	}
	if !t.valid() {
		return t, errCombat
	}
	return t, paddingOnly(r)
}
func EncodePedTask(id ElementID, t PedTask) (OutboundPacket, error) {
	if id == 0 || id > MaxElementID || !t.valid() {
		return OutboundPacket{}, errCombat
	}
	w := &Writer{}
	w.ElementID(id)
	w.Uint16(TaskSimpleBeHit)
	w.ElementID(t.Attacker)
	w.Byte(t.Part)
	w.Byte(t.Side)
	w.Byte(t.Weapon)
	return OutboundPacket{ID: PacketPedTask, Payload: w.Bytes(), Priority: PriorityHigh, Reliability: Reliable}, nil
}
