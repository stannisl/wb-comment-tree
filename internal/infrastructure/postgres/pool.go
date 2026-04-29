package postgres

import (
	"context"
	"fmt"

	"github.com/wb-go/wbf/dbpg"
)

func Open(ctx context.Context, dsn string) (*dbpg.DB, error) {
	if dsn == "" {
		return nil, fmt.Errorf("database dsn is empty")
	}

	db, err := dbpg.New(dsn, nil, nil)
	if err != nil {
		return nil, err
	}

	return db, nil
}

func Close(ctx context.Context, db *dbpg.DB) error {
	return db.Master.Close()
}
