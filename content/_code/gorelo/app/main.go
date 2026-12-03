package app

func Run() error {
    db := newDB(dbOptions{
        dsn:     "postgres://localhost/app",
        maxIdle: 4,
    })
    if err := db.runMigrations(); err != nil {
        return err
    }

    server := newServer(serverOptions{
        addr:    ":8080",
        maxConn: 100,
    }, db)

    service := newService(serviceOptions{
        workers: 4,
        retries: 3,
    }, server)

    return service.processJob()
}
