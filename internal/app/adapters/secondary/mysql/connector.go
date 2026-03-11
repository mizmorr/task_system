package mysql

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/go-sql-driver/mysql"
	_ "github.com/go-sql-driver/mysql" // регистрация MySQL-драйвера в database/sql

	"github.com/mizmorr/task_system/internal/app/adapters/secondary/mysql/gen"
	"github.com/mizmorr/task_system/internal/app/config"
)

type connector struct {
	con  *sql.Conn
	pool *sql.DB
	tx   *sql.Tx
	log  *slog.Logger
}

func newConnector(ctx context.Context, log *slog.Logger, cfg *config.DbConfig) (*connector, error) {
	mysqlCfg := mysql.Config{
		User:                 cfg.User,
		Passwd:               cfg.Password,
		Net:                  "tcp",
		Addr:                 fmt.Sprintf("%s:%d", cfg.Host, cfg.Port),
		DBName:               cfg.DBName,
		AllowNativePasswords: true,
		ParseTime:            true, // time.Time support
		Loc:                  time.UTC,
	}
	db, err := sql.Open("mysql", mysqlCfg.FormatDSN())
	if err != nil {
		return nil, err
	}
	db.SetConnMaxIdleTime(cfg.ConnMaxIdleTime)
	db.SetMaxOpenConns(cfg.MaxOpenConns)

	cctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if err := db.PingContext(cctx); err != nil {
		return nil, err
	}
	//nolint:exhaustruct
	return &connector{pool: db, log: log}, nil
}

func (c *connector) getConnection(ctx context.Context) (*connector, error) {
	conn, err := c.pool.Conn(ctx)
	if err != nil {
		return nil, err
	}

	//nolint:exhaustruct
	return &connector{log: c.log, pool: c.pool, con: conn}, nil
}

func (c *connector) startTransaction(ctx context.Context) (*connector, *transactionFinalizer, error) {
	if c.tx != nil {
		return nil, nil, errors.New("transaction has already started")
	}
	tx, err := c.pool.BeginTx(ctx, nil)
	if err != nil {
		return nil, nil, err
	}
	return &connector{log: c.log, pool: c.pool, con: c.con, tx: tx}, newFinalizer(tx), nil
}

func (c *connector) queries() *gen.Queries {
	if c.tx != nil {
		return gen.New(c.tx)
	}
	if c.con != nil {
		return gen.New(c.con)
	}
	panic("connection is not established")
}

func (c *connector) Close() {
	if c.con != nil {
		if err := c.con.Close(); err != nil {
			c.log.Error("got error while closing connection", "error", err)
		}
		c.con = nil
	}
}
