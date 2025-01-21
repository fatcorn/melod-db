package goleveldb

import (
	"bytes"
	"encoding/binary"
	"fmt"

	"github.com/sei-protocol/sei-db/common/utils"
)

type mvccKeyFormatter struct {
	key []byte
}

func (f mvccKeyFormatter) Format(s fmt.State, verb rune) {
	k, vBz, ok := SplitMVCCKey(f.key)
	if ok {
		v, _ := decodeUint64Ascending(vBz)
		fmt.Fprintf(s, "%s/%d", k, v)
	} else {
		fmt.Fprintf(s, "%s", f.key)
	}
}

// SplitMVCCKey accepts an MVCC key and returns the "user" key, the MVCC version,
// and a boolean indicating if the provided key is an MVCC key.
//
// Note, internally, we must make a copy of the provided mvccKey argument, which
// typically comes from the Key() method as it's not safe.
func SplitMVCCKey(mvccKey []byte) (key, version []byte, ok bool) {
	if len(mvccKey) == 0 {
		return nil, nil, false
	}

	mvccKeyCopy := utils.Clone(mvccKey)

	n := len(mvccKeyCopy) - 1
	tsLen := int(mvccKeyCopy[n])
	if n < tsLen {
		return nil, nil, false
	}

	key = mvccKeyCopy[:n-tsLen]
	if tsLen > 0 {
		version = mvccKeyCopy[n-tsLen+1 : len(mvccKeyCopy)-1]
	}

	return key, version, true
}

// MVCCKeyCompare compares two MVCC keys.
func MVCCKeyCompare(a, b []byte) int {
	aEnd := len(a) - 1
	bEnd := len(b) - 1
	if aEnd < 0 || bEnd < 0 {
		// This should never happen unless there is some sort of corruption of
		// the keys. This is a little bizarre, but the behavior exactly matches
		// engine/db.cc:DBComparator.
		return bytes.Compare(a, b)
	}

	// Compute the index of the separator between the key and the timestamp.
	aSep := aEnd - int(a[aEnd])
	bSep := bEnd - int(b[bEnd])
	if aSep < 0 || bSep < 0 {
		// This should never happen unless there is some sort of corruption of
		// the keys. This is a little bizarre, but the behavior exactly matches
		// engine/db.cc:DBComparator.
		return bytes.Compare(a, b)
	}

	// compare the "user key" part of the key
	if c := bytes.Compare(a[:aSep], b[:bSep]); c != 0 {
		return c
	}

	// compare the timestamp part of the key
	aTS := a[aSep:aEnd]
	bTS := b[bSep:bEnd]
	if len(aTS) == 0 {
		if len(bTS) == 0 {
			return 0
		}
		return -1
	} else if len(bTS) == 0 {
		return 1
	}

	return bytes.Compare(aTS, bTS)
}

// <key>\x00[<version>]<#version-bytes>
func MVCCEncode(key []byte, version int64) (dst []byte) {
	dst = append(dst, key...)
	dst = append(dst, 0)

	if version != 0 {
		extra := byte(1 + 8)
		dst = encodeUint64Ascending(dst, uint64(version))
		dst = append(dst, extra)
	}

	return dst
}

// encodeUint64Ascending encodes the uint64 value using a big-endian 8 byte
// representation. The bytes are appended to the supplied buffer and
// the final buffer is returned.
func encodeUint64Ascending(dst []byte, v uint64) []byte {
	return append(
		dst,
		byte(v>>56), byte(v>>48), byte(v>>40), byte(v>>32),
		byte(v>>24), byte(v>>16), byte(v>>8), byte(v),
	)
}

// decodeUint64Ascending decodes a int64 from the input buffer, treating
// the input as a big-endian 8 byte uint64 representation. The decoded int64 is
// returned.
func decodeUint64Ascending(b []byte) (int64, error) {
	if len(b) < 8 {
		return 0, fmt.Errorf("insufficient bytes to decode uint64 int value; expected 8; got %d", len(b))
	}

	v := int64(binary.BigEndian.Uint64(b))
	return v, nil
}
