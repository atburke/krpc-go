package krpcgo

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/encoding/protowire"
)

func FuzzReadMessageLength(f *testing.F) {
	tests := []uint64{0, 1, 564, 9999999999999999934}
	for _, tc := range tests {
		f.Add(tc)
	}
	f.Fuzz(func(t *testing.T, i uint64) {
		data := protowire.AppendVarint(nil, i)
		l, err := readMessageLength(bytes.NewReader(data))
		require.NoError(t, err)
		require.Equal(t, i, l)
	})
}
