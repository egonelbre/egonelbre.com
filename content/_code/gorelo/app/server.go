package app

type serverOptions struct {
    addr    string
    maxConn int
}

type Server struct {
    opts serverOptions
    db   *DB
}

func newServer(opts serverOptions, db *DB) *Server {
    return &Server{opts: opts, db: db}
}

func (s *Server) handleRequest() error {
    return s.db.queryRow()
}
