package mysql

import (
	"context"
	"log/slog"

	"github.com/mizmorr/task_system/internal/app/config"
)

type Database struct {
	conn *connector
}

func NewDatabase(ctx context.Context, cfg *config.DbConfig, log *slog.Logger) (*Database, error) {
	c, err := newConnector(ctx, log, cfg)
	if err != nil {
		return nil, err
	}
	return &Database{conn: c}, nil
}

func (d *Database) Close() {
	if err := d.conn.pool.Close(); err != nil {
		d.conn.log.Error("failed to close database connection", "error", err)
	}
}
