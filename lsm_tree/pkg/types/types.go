package types

type Key = string
type Value = []byte
type Content struct {
	Data Value
	Tombstone bool
}
