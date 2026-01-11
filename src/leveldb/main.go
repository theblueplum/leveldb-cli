package main

import (
	"fmt"
	"os"

	"github.com/syndtr/goleveldb/leveldb"
	"github.com/syndtr/goleveldb/leveldb/opt"
	"github.com/syndtr/goleveldb/leveldb/storage"
)

func main() {
	stderr := os.Stderr

	args := os.Args[1:]
	if len(args) < 4 {
		fmt.Fprintf(stderr, "USAGE: %s PATH ORIGIN KEY VALUE\n", os.Args[0])
		os.Exit(1)
		return
	}

	path, origin, key, value := args[0], args[1], args[2], args[3]

	dir, err := storage.OpenFile(path, false)
	if err != nil {
		fmt.Fprintln(stderr, "error:", err)
		os.Exit(1)
		return
	}

	db, err := leveldb.Open(dir, &opt.Options{ErrorIfMissing: false})
	if err != nil {
		fmt.Fprintln(stderr, "error:", err)
		os.Exit(1)
		return
	}

	defer db.Close()

	dbKey := append([]byte{0x5F}, []byte(origin)...)
	dbKey = append(dbKey, byte(0x00), byte(0x01))
	dbKey = append(dbKey, []byte(key)...)

	dbValue := append([]byte{0x01}, []byte(value)...)

	err = db.Put(dbKey, dbValue, &opt.WriteOptions{Sync: true})
	if err != nil {
		fmt.Fprintln(stderr, "error:", err)
		os.Exit(1)
		return
	}

	os.Exit(0)
}
