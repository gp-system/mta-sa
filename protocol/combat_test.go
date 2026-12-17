package protocol

import "testing"

func TestCombatSync(t *testing.T) {
	w := &Writer{}
	w.Uint16(TaskSimpleBeHit)
	w.ElementID(7)
	w.Byte(3)
	w.Byte(1)
	w.Byte(22)
	task, err := DecodePedTask(w.Bytes())
	if err != nil || w.LenBits() != 57 || task.Attacker != 7 {
		t.Fatal(task, err)
	}
	packet, err := EncodePedTask(4, task)
	if err != nil || len(packet.Payload) != 10 {
		t.Fatal(packet, err)
	}
	if _, err := DecodePedTask(w.Bytes()[:7]); err == nil {
		t.Fatal("truncated task")
	}
	w = &Writer{}
	w.Byte(22)
	writePosition(w, Vector3{}, 24)
	writePosition(w, Vector3{X: 10}, 24)
	w.Bit(true)
	w.Uint16(32768)
	w.Byte(5)
	w.ElementID(7)
	b, err := DecodeBulletSync(MTA16, w.Bytes())
	if err != nil || b.HitElement != 7 || b.Zone != 5 || b.End.X != 10 {
		t.Fatal(b, err)
	}
	if _, err := EncodeBulletSync(MTA16, 3, b); err != nil {
		t.Fatal(err)
	}
	b.End.X = 401
	if _, err := EncodeBulletSync(MTA16, 3, b); err == nil {
		t.Fatal("out of range")
	}
}
