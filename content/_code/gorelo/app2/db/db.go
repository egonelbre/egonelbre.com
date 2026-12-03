package db

type Options struct {
    DSN     string
    MaxIdle int
}

type DB struct {
    Opts Options
}

func New(opts Options) *DB {
    return &DB{Opts: opts}
}

func (d *DB) QueryRow() error {
    return nil
}

func (d *DB) RunMigrations() error {
    return nil
}
