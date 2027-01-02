package server

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"testing"
)

func frameForTest(length int, body []byte) io.Reader {
	header := make([]byte, 4)
	binary.BigEndian.PutUint32(header, uint32(length))
	return bytes.NewReader(append(header, body...))
}

func TestReadFrame(t *testing.T) {
	for _, size := range []int{0, 10, framePreallocLimit, framePreallocLimit + 1, 200_000} {
		body := bytes.Repeat([]byte{7}, size)
		got, err := readFrame(frameForTest(size, body), 200_000)
		if err != nil || !bytes.Equal(got, body) {
			t.Fatalf("size %d: got %d bytes, err %v", size, len(got), err)
		}
	}
	if _, err := readFrame(frameForTest(11, make([]byte, 11)), 10); !errors.Is(err, errMessageTooLarge) {
		t.Fatalf("oversized frame: %v", err)
	}
	if _, err := readFrame(frameForTest(defaultMaxMessageSize+1, nil), 0); !errors.Is(err, errMessageTooLarge) {
		t.Fatalf("default limit not applied: %v", err)
	}
	for _, size := range []int{10, 100_000} {
		if _, err := readFrame(frameForTest(size, []byte("abc")), 0); !errors.Is(err, io.EOF) && !errors.Is(err, io.ErrUnexpectedEOF) {
			t.Fatalf("truncated frame of %d: %v", size, err)
		}
	}
}
