package apiserver

import (
	"net"

	http2 "github.com/dgrr/http2"
	"github.com/valyala/fasthttp"
)

func serveHTTP2(s *fasthttp.Server, ln net.Listener) error {
	if s.TLSConfig == nil {
		http2.ConfigureServer(s, http2.ServerConfig{})
		return s.Serve(ln)
	}
	cfg := s.TLSConfig.Clone()
	http2.ConfigureServerAndConfig(s, cfg)
	return s.ServeTLS(ln, "", "")
}
