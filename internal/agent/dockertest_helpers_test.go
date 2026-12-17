package agent

import (
	"encoding/binary"
	"io"
	"maps"
	"slices"

	"github.com/moby/moby/api/pkg/stdcopy"
	"github.com/moby/moby/client"
)

// stdWriter frames writes the way the Docker daemon multiplexes a container's
// stdout and stderr onto one stream: an 8-byte header (stream type, three zero
// bytes, big-endian payload length) before each payload. Tests use it to build
// the input stdcopy.StdCopy demultiplexes; the SDK only ships the reading half.
type stdWriter struct {
	w      io.Writer
	stream stdcopy.StdType
}

func newStdWriter(w io.Writer, stream stdcopy.StdType) io.Writer {
	return &stdWriter{w: w, stream: stream}
}

func (s *stdWriter) Write(p []byte) (int, error) {
	header := [8]byte{byte(s.stream)}
	binary.BigEndian.PutUint32(header[4:], uint32(len(p)))
	if _, err := s.w.Write(append(header[:], p...)); err != nil {
		return 0, err
	}
	return len(p), nil
}

// filterValues returns the values a filter set holds for term, sorted.
func filterValues(f client.Filters, term string) []string {
	return slices.Sorted(maps.Keys(f[term]))
}
