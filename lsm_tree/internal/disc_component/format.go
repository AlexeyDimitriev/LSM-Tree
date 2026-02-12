package disccomponent

import (
	"io"
	"encoding/binary"

	"BIS/lsm_tree/internal/types"
)

// format of disc component
// DATA
// DATA
// DATA
// IndexBlock
// BloomData
// MetaData (IndexBlockOffset, BloomDataOffset, Count)

// format of DATA
// key_length (uint32)
// key ([]byte)
// value_length (uint32)
// value ([]byte)
// tombstone (byte)

const (
	Bloom_k = 8
	Bloom_m = 256
	Bloom_data_size = (Bloom_m + 7) / 8
	TombstoneFlag uint8 = 1 << 0
	MetaDataSize = 20
)

func Encode(w io.Writer, key types.Key, content types.Content) (int64, error) {
	key_bytes := []byte(key)
	value_bytes := []byte(content.Data)

	total_bytes := int64(0)

	err := binary.Write(w, binary.LittleEndian, uint32(len(key_bytes)))
	if err != nil {
		return total_bytes, err
	}
	total_bytes += 4

	written, err := w.Write(key_bytes)
	if err != nil {
		return total_bytes, err
	}
	total_bytes += int64(written)

	err = binary.Write(w, binary.LittleEndian, uint32(len(value_bytes)))
	if err != nil {
		return total_bytes, err
	}
	total_bytes += 4

	written, err = w.Write(value_bytes)
	if err != nil {
		return total_bytes, err
	}
	total_bytes += int64(written)

	flags := uint8(0)
	if content.Tombstone {
		flags |= TombstoneFlag
	}

	err = binary.Write(w, binary.LittleEndian, flags)
	if err != nil {
		return total_bytes, err
	}
	total_bytes += int64(1)

	return total_bytes, nil
}

func Decode(r io.Reader) (types.Key, types.Content, int64, error) {
	total_bytes := int64(0)

	var key_length uint32
	err := binary.Read(r, binary.LittleEndian, &key_length)
	if err != nil {
		return "", types.Content{}, 0, err
	}
	total_bytes += 4

	key_bytes := make([]byte, key_length)
	_, err = io.ReadFull(r, key_bytes)
	if err != nil {
		return "", types.Content{}, 0, err
	}
	total_bytes += int64(key_length)

	var value_length uint32
	err = binary.Read(r, binary.LittleEndian, &value_length)
	if err != nil {
		return "", types.Content{}, 0, err
	}
	total_bytes += 4

	value_bytes := make([]byte, value_length)
	_, err = io.ReadFull(r, value_bytes)
	if err != nil {
		return "", types.Content{}, 0, err
	}
	total_bytes += int64(value_length)

	flags := uint8(0)
	err = binary.Read(r, binary.LittleEndian, &flags)
	if err != nil {
		return "", types.Content{}, 0, err
	}
	total_bytes += 1

	key := types.Key(key_bytes)
	content := types.Content{
		Data: types.Value(value_bytes),
		Tombstone: (flags & TombstoneFlag) != 0,
	}

	return key, content, total_bytes, nil
}
