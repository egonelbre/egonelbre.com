func (s *Server) handle(r *Request) string {
	return s.routes[r.Path]
}
