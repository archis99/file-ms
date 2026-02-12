package model

import "time"

type File struct {
    ID         string    `db:"id" json:"id"`
    Filename   string    `db:"filename" json:"filename"`
    Size       int64     `db:"size" json:"size"`
    StorageKey string    `db:"storage_key" json:"storage_key"`
    CreatedAt  time.Time `db:"created_at" json:"created_at"`
}
