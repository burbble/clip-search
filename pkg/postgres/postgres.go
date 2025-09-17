
package postgres

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	_defaultMinPoolSize  = 1
	_defaultMaxPoolSize  = 10
	_defaultConnAttempts = 10
	_defaultConnTimeout  = time.Second
	_idleTimeoutMinutes  = time.Minute * 1
)


type Postgres struct {
	Builder            squirrel.StatementBuilderType
	Pool               *pgxpool.Pool
	connTimeout        time.Duration
	idleTimeoutMinutes time.Duration
	maxPoolSize        int
	minPoolSize        int
	connAttempts       int
}


func New(url string, opts ...Option) (*Postgres, error) {
	pg := &Postgres{
		minPoolSize:        _defaultMinPoolSize,
		maxPoolSize:        _defaultMaxPoolSize,
		connAttempts:       _defaultConnAttempts,
		connTimeout:        _defaultConnTimeout,
		idleTimeoutMinutes: _idleTimeoutMinutes,
	}

	
	for _, opt := range opts {
		opt(pg)
	}

	pg.Builder = squirrel.StatementBuilder.PlaceholderFormat(squirrel.Dollar)

	poolConfig, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, fmt.Errorf("postgres - NewPostgres - pgxpool.ParseConfig: %w", err)
	}

	poolConfig.MinConns = int32(pg.minPoolSize)
	poolConfig.MaxConns = int32(pg.maxPoolSize)
	poolConfig.MaxConnIdleTime = pg.idleTimeoutMinutes

	for pg.connAttempts > 0 {
		pg.Pool, err = pgxpool.NewWithConfig(context.Background(), poolConfig)
		if err == nil {
			break
		}

		log.Printf("Postgres is trying to connect, attempts left: %d", pg.connAttempts)

		time.Sleep(pg.connTimeout)

		pg.connAttempts--
	}

	if err != nil {
		return nil, fmt.Errorf("postgres - NewPostgres - connAttempts == 0: %w", err)
	}

	return pg, nil
}


func (p *Postgres) Close() error {
	if p.Pool != nil {
		p.Pool.Close()
	}
	return nil
}

func (p *Postgres) Ping(ctx context.Context) error {
	err := p.Pool.Ping(ctx)
	if err != nil {
		return err
	}

	return nil
}
