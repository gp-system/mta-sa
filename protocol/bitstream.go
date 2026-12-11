// Package protocol implements the public MTA application protocol.
//
// Bytes are little-endian, while individual bits are written most-significant
// bit first. This is the layout used by MTA's NetBitStream/RakNet layer.
package protocol

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math"
)

var ErrShortBitStream = errors.New("mta protocol: short bitstream")

type Writer struct {
	data []byte
	bits int
}

func (w *Writer) LenBits() int { return w.bits }

func (w *Writer) Bytes() []byte {
	out := make([]byte, len(w.data))
	copy(out, w.data)
	return out
}

func (w *Writer) Bit(value bool) {
	byteIndex := w.bits / 8
	bitIndex := uint(7 - w.bits%8)
	if byteIndex == len(w.data) {
		w.data = append(w.data, 0)
	}
	if value {
		w.data[byteIndex] |= 1 << bitIndex
	}
	w.bits++
}

func (w *Writer) Byte(value byte) {
	if w.bits%8 == 0 {
		w.data = append(w.data, value)
		w.bits += 8
		return
	}
	for bit := 7; bit >= 0; bit-- {
		w.Bit(value&(1<<uint(bit)) != 0)
	}
}

func (w *Writer) Raw(data []byte) {
	for _, value := range data {
		w.Byte(value)
	}
}

// CappedLE writes the least-significant bitCount bits of little-endian data.
// Complete bytes retain their wire byte order; a partial final byte is written
// from its highest selected bit down to its lowest selected bit.
func (w *Writer) CappedLE(data []byte, bitCount int) {
	if bitCount < 0 || bitCount > len(data)*8 {
		panic("protocol.Writer.CappedLE: invalid bit count")
	}
	remaining := bitCount
	for _, value := range data {
		if remaining <= 0 {
			return
		}
		if remaining >= 8 {
			w.Byte(value)
			remaining -= 8
			continue
		}
		for bit := remaining - 1; bit >= 0; bit-- {
			w.Bit(value&(1<<uint(bit)) != 0)
		}
		return
	}
}

func (w *Writer) Uint16(value uint16) {
	var data [2]byte
	binary.LittleEndian.PutUint16(data[:], value)
	w.Raw(data[:])
}

func (w *Writer) Uint32(value uint32) {
	var data [4]byte
	binary.LittleEndian.PutUint32(data[:], value)
	w.Raw(data[:])
}

func (w *Writer) Int32(value int32) { w.Uint32(uint32(value)) }

func (w *Writer) Float32(value float32) {
	var data [4]byte
	binary.LittleEndian.PutUint32(data[:], math.Float32bits(value))
	w.Raw(data[:])
}

func (w *Writer) Float64(value float64) {
	var data [8]byte
	binary.LittleEndian.PutUint64(data[:], math.Float64bits(value))
	w.Raw(data[:])
}

func (w *Writer) String(value string) error {
	if len(value) > math.MaxUint16 {
		return fmt.Errorf("mta protocol: string is %d bytes, maximum is %d", len(value), math.MaxUint16)
	}
	w.Uint16(uint16(len(value)))
	w.Raw([]byte(value))
	return nil
}

func (w *Writer) ByteString(value string) error {
	if len(value) > math.MaxUint8 {
		return fmt.Errorf("mta protocol: string is %d bytes, maximum is %d", len(value), math.MaxUint8)
	}
	w.Byte(byte(len(value)))
	w.Raw([]byte(value))
	return nil
}

func (w *Writer) ElementID(value ElementID) error {
	if value > MaxElementID && value != InvalidElementID {
		return fmt.Errorf("mta protocol: invalid element id %d", value)
	}
	w.Uint32Capped(uint32(value), 17)
	return nil
}

func (w *Writer) Uint32Capped(value uint32, bits int) {
	var data [4]byte
	binary.LittleEndian.PutUint32(data[:], value)
	w.CappedLE(data[:], bits)
}

func (w *Writer) Uint16Capped(value uint16, bits int) {
	var data [2]byte
	binary.LittleEndian.PutUint16(data[:], value)
	w.CappedLE(data[:], bits)
}

func (w *Writer) CompressedUint16(value uint16) {
	var data [2]byte
	binary.LittleEndian.PutUint16(data[:], value)
	w.compressedUnsigned(data[:])
}

func (w *Writer) CompressedByte(value byte) {
	w.compressedUnsigned([]byte{value})
}

func (w *Writer) CompressedUint32(value uint32) {
	var data [4]byte
	binary.LittleEndian.PutUint32(data[:], value)
	w.compressedUnsigned(data[:])
}

func (w *Writer) compressedUnsigned(data []byte) {
	current := len(data) - 1
	for current > 0 {
		if data[current] == 0 {
			w.Bit(true)
			current--
			continue
		}
		w.Bit(false)
		w.CappedLE(data[:current+1], (current+1)*8)
		return
	}
	if data[0]&0xf0 == 0 {
		w.Bit(true)
		w.CappedLE(data[:1], 4)
		return
	}
	w.Bit(false)
	w.Byte(data[0])
}

type Reader struct {
	data []byte
	bit  int
}

func NewReader(data []byte) *Reader { return &Reader{data: data} }

func (r *Reader) RemainingBits() int { return len(r.data)*8 - r.bit }

func (r *Reader) Bit() (bool, error) {
	if r.RemainingBits() < 1 {
		return false, ErrShortBitStream
	}
	value := r.data[r.bit/8]&(1<<uint(7-r.bit%8)) != 0
	r.bit++
	return value, nil
}

func (r *Reader) Byte() (byte, error) {
	if r.RemainingBits() < 8 {
		return 0, ErrShortBitStream
	}
	if r.bit%8 == 0 {
		value := r.data[r.bit/8]
		r.bit += 8
		return value, nil
	}
	var value byte
	for bit := 7; bit >= 0; bit-- {
		set, err := r.Bit()
		if err != nil {
			return 0, err
		}
		if set {
			value |= 1 << uint(bit)
		}
	}
	return value, nil
}

func (r *Reader) Raw(count int) ([]byte, error) {
	if count < 0 || r.RemainingBits() < count*8 {
		return nil, ErrShortBitStream
	}
	data := make([]byte, count)
	for index := range data {
		value, err := r.Byte()
		if err != nil {
			return nil, err
		}
		data[index] = value
	}
	return data, nil
}

func (r *Reader) CappedLE(bitCount int) ([]byte, error) {
	if bitCount < 0 || r.RemainingBits() < bitCount {
		return nil, ErrShortBitStream
	}
	data := make([]byte, (bitCount+7)/8)
	remaining := bitCount
	for index := range data {
		if remaining >= 8 {
			value, err := r.Byte()
			if err != nil {
				return nil, err
			}
			data[index] = value
			remaining -= 8
			continue
		}
		for bit := remaining - 1; bit >= 0; bit-- {
			set, err := r.Bit()
			if err != nil {
				return nil, err
			}
			if set {
				data[index] |= 1 << uint(bit)
			}
		}
		remaining = 0
	}
	return data, nil
}

func (r *Reader) Uint16() (uint16, error) {
	data, err := r.Raw(2)
	if err != nil {
		return 0, err
	}
	return binary.LittleEndian.Uint16(data), nil
}

func (r *Reader) Uint32() (uint32, error) {
	data, err := r.Raw(4)
	if err != nil {
		return 0, err
	}
	return binary.LittleEndian.Uint32(data), nil
}

func (r *Reader) Float32() (float32, error) {
	value, err := r.Uint32()
	if err != nil {
		return 0, err
	}
	return math.Float32frombits(value), nil
}

func (r *Reader) Int32() (int32, error) {
	value, err := r.Uint32()
	return int32(value), err
}

func (r *Reader) Float64() (float64, error) {
	data, err := r.Raw(8)
	if err != nil {
		return 0, err
	}
	return math.Float64frombits(binary.LittleEndian.Uint64(data)), nil
}

func (r *Reader) String(max int) (string, error) {
	length, err := r.Uint16()
	if err != nil {
		return "", err
	}
	if int(length) > max {
		return "", fmt.Errorf("mta protocol: string length %d exceeds %d", length, max)
	}
	data, err := r.Raw(int(length))
	return string(data), err
}

func (r *Reader) ElementID() (ElementID, error) {
	data, err := r.CappedLE(17)
	if err != nil {
		return 0, err
	}
	data = append(data, 0)
	value := binary.LittleEndian.Uint32(data)
	if value == uint32(InvalidElementID) {
		return InvalidElementID, nil
	}
	return ElementID(value), nil
}

func (r *Reader) CompressedUint16() (uint16, error) {
	data, err := r.compressedUnsigned(2)
	if err != nil {
		return 0, err
	}
	return binary.LittleEndian.Uint16(data), nil
}

func (r *Reader) CompressedUint32() (uint32, error) {
	data, err := r.compressedUnsigned(4)
	if err != nil {
		return 0, err
	}
	return binary.LittleEndian.Uint32(data), nil
}

func (r *Reader) compressedUnsigned(byteCount int) ([]byte, error) {
	data := make([]byte, byteCount)
	current := byteCount - 1
	for current > 0 {
		matched, err := r.Bit()
		if err != nil {
			return nil, err
		}
		if matched {
			data[current] = 0
			current--
			continue
		}
		rest, err := r.CappedLE((current + 1) * 8)
		if err != nil {
			return nil, err
		}
		copy(data[:current+1], rest)
		return data, nil
	}
	half, err := r.Bit()
	if err != nil {
		return nil, err
	}
	if half {
		nibble, err := r.CappedLE(4)
		if err != nil {
			return nil, err
		}
		data[0] = nibble[0]
		return data, nil
	}
	value, err := r.Byte()
	if err != nil {
		return nil, err
	}
	data[0] = value
	return data, nil
}
