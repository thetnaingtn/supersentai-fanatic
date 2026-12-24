package db

import (
	"github.com/thetnaingtn/sentai-fanatic/internal/config"
	"github.com/thetnaingtn/sentai-fanatic/store"
	"github.com/thetnaingtn/sentai-fanatic/store/db/sqlite"
)

func NewDBDriver(config *config.Config) (store.Driver, error) {
	db, err := sqlite.NewDB(config)
	if err != nil {
		return nil, err
	}

	return db, nil
}
