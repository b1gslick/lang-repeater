package dbrepo

import (
	ravendb "github.com/ravendb/ravendb-go-client"
)

type RavenDBRepo struct {
	DB *ravendb.DocumentStore
}

func (m *RavenDBRepo) Connection() *ravendb.DocumentStore {
	return m.DB
}
