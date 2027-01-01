package app

import dbm "github.com/cosmos/cosmos-db"

// goLevelDBPresenceCompat repairs empty-value semantics required by IAVL.
//
// IAVL stores an empty tree root as a present key with a zero-length value.
// cosmos-db v1.1.3's GoLevelDB.Has implements presence as Get(key) != nil,
// which incorrectly treats that valid empty value as a missing key. The
// underlying LevelDB Has operation checks key presence independently of value
// length, so use it for GoLevelDB-backed stores. Get must also preserve the
// distinction between a missing key and a present empty value.
type goLevelDBPresenceCompat struct {
	dbm.DB
	nativeHas func([]byte) (bool, error)
}

func (db goLevelDBPresenceCompat) Has(key []byte) (bool, error) {
	if len(key) == 0 {
		return db.DB.Has(key)
	}
	return db.nativeHas(key)
}

func (db goLevelDBPresenceCompat) Get(key []byte) ([]byte, error) {
	value, err := db.DB.Get(key)
	if err != nil || value != nil {
		return value, err
	}

	present, err := db.nativeHas(key)
	if err != nil || !present {
		return nil, err
	}
	return []byte{}, nil
}

func withIAVLCompatibleDB(db dbm.DB) dbm.DB {
	levelDB, ok := db.(*dbm.GoLevelDB)
	if !ok {
		return db
	}

	return goLevelDBPresenceCompat{
		DB: db,
		nativeHas: func(key []byte) (bool, error) {
			return levelDB.DB().Has(key, nil)
		},
	}
}
