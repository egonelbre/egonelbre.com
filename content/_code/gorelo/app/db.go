package app

type dbOptions struct {
    dsn     string
    maxIdle int
}

type DB struct {
    opts dbOptions
}

func newDB(opts dbOptions) *DB {
    return &DB{opts: opts}
}

func (d *DB) queryRow() error {
    return nil
}

func (d *DB) runMigrations() error {
    return nil
}
