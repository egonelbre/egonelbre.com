package service

import (
	"example.com/app/server"
)

type Options struct {
    Workers int
    Retries int
}

type Service struct {
    Opts   Options
    Server *server.Server
}

func New(opts Options, server *server.Server) *Service {
    return &Service{Opts: opts, Server: server}
}

func (s *Service) ProcessJob() error {
    return s.Server.HandleRequest()
}
