package server

import (
	"example.com/app/db"
)

type Options struct {
    Addr    string
    MaxConn int
}

type Server struct {
    Opts Options
    db   *db.DB
}

func New(opts Options, db *db.DB) *Server {
    return &Server{Opts: opts, db: db}
}

func (s *Server) HandleRequest() error {
    return s.db.QueryRow()
}
