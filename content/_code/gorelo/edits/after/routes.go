func lookupRoute(s *Server, r *HTTPRequest) string {
	return s.routes[r.Path]
}
