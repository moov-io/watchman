package coder

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/vmihailenco/msgpack/v5"
)

func TestSaveDecoder_NotSharedWithMsgpackPool(t *testing.T) {
	dec := GetDecoder()
	SaveDecoder(dec)

	// A decoder saved here belongs to this pool only. If it also went back to
	// msgpack's own pool, two callers could be handed the same decoder.
	ours := GetDecoder()
	theirs := msgpack.GetDecoder()
	t.Cleanup(func() { msgpack.PutDecoder(theirs) })

	require.NotSame(t, ours, theirs)
}
