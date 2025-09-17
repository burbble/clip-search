package postgres

import "time"


type Option func(*Postgres)


func MaxPoolSize(size int) Option {
	return func(c *Postgres) {
		c.maxPoolSize = size
	}
}


func MinPoolSize(size int) Option {
	return func(c *Postgres) {
		c.minPoolSize = size
	}
}


func IdleTimeoutMinutes(timeout time.Duration) Option {
	return func(c *Postgres) {
		c.idleTimeoutMinutes = timeout * time.Minute
	}
}
