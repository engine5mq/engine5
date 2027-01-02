package server

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
)

const (
	defaultMaxMessageSize = 16 << 20
	// Bundan büyük mesajlarda yer, bildirilen uzunluğa göre değil veri geldikçe ayrılır.
	framePreallocLimit = 64 << 10
)

var errMessageTooLarge = errors.New("message too large")

// readFrame, 4 byte uzunluk + içerik biçimindeki bir mesajı okur.
func readFrame(reader io.Reader, maxSize int) ([]byte, error) {
	if maxSize <= 0 {
		maxSize = defaultMaxMessageSize
	}
	var header [4]byte
	if _, err := io.ReadFull(reader, header[:]); err != nil {
		return nil, err
	}
	length := int64(binary.BigEndian.Uint32(header[:]))
	if length > int64(maxSize) {
		return nil, fmt.Errorf("%w: %d bytes, limit %d", errMessageTooLarge, length, maxSize)
	}
	if length <= framePreallocLimit {
		data := make([]byte, length)
		_, err := io.ReadFull(reader, data)
		return data, err
	}
	var buffer bytes.Buffer
	_, err := io.CopyN(&buffer, reader, length)
	return buffer.Bytes(), err
}
