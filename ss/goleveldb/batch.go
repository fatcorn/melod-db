package goleveldb

import (
	"encoding/binary"
	"github.com/syndtr/goleveldb/leveldb"
)

type Batch struct {
	storage *leveldb.DB
	batch   *leveldb.Batch
	version int64
}

func NewBatch(storage *leveldb.DB, version int64) (*Batch, error) {
	var versionBz [VersionSize]byte
	binary.LittleEndian.PutUint64(versionBz[:], uint64(version))

	batch := new(leveldb.Batch)
	batch.Put([]byte(latestVersionKey), versionBz[:])
	return &Batch{
		storage: storage,
		batch:   batch,
		version: version,
	}, nil
}

func (b *Batch) Size() int {
	return b.batch.Len()
}

func (b *Batch) Reset() {
	b.batch.Reset()
}

func (b *Batch) set(storeKey string, tombstone int64, key, value []byte) error {
	prefixedKey := MVCCEncode(prependStoreKey(storeKey, key), b.version)
	prefixedVal := MVCCEncode(value, tombstone)

	b.batch.Put(prefixedKey, prefixedVal)
	return nil
}

func (b *Batch) Set(storeKey string, key, value []byte) error {
	return b.set(storeKey, 0, key, value)
}

func (b *Batch) Delete(storeKey string, key []byte) error {
	return b.set(storeKey, b.version, key, []byte(tombstoneVal))
}

func (b *Batch) Write() (err error) {

	err = b.storage.Write(b.batch, defaultWriteOpts)

	return err
}
