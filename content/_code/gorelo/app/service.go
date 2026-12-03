package app

type serviceOptions struct {
    workers int
    retries int
}

type Service struct {
    opts   serviceOptions
    server *Server
}

func newService(opts serviceOptions, server *Server) *Service {
    return &Service{opts: opts, server: server}
}

func (s *Service) processJob() error {
    return s.server.handleRequest()
}
