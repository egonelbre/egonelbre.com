package app

import (
	"example.com/app/db"
	"example.com/app/server"
	"example.com/app/service"
)

func Run() error {
    db := db.New(db.Options{
        DSN:     "postgres://localhost/app",
        MaxIdle: 4,
    })
    if err := db.RunMigrations(); err != nil {
        return err
    }

    server := server.New(server.Options{
        Addr:    ":8080",
        MaxConn: 100,
    }, db)

    service := service.New(service.Options{
        Workers: 4,
        Retries: 3,
    }, server)

    return service.ProcessJob()
}
