package srv

import (
	"fmt"
	"net/http"

	"github.com/Dimss/spiffe-iam-broker/pkg/provider"

	"go.uber.org/zap"
)

type Server struct {
	addr     string
	provider provider.Provider
	log      *zap.Logger
}

func NewServer(addr string, p provider.Provider, log *zap.Logger) *Server {
	return &Server{
		addr:     addr,
		provider: p,
		log:      log,
	}
}

func (s *Server) router() *http.ServeMux {
	mux := http.NewServeMux()
	for pattern, handler := range s.getHandlers() {
		s.log.Info("registering handler", zap.String("uri", pattern))
		mux.HandleFunc(pattern, handler)
	}
	return mux
}

func (s *Server) getHandlers() map[string]func(http.ResponseWriter, *http.Request) {
	return map[string]func(http.ResponseWriter, *http.Request){
		"/v1/creds": s.creds,
	}
}

func (s *Server) creds(w http.ResponseWriter, r *http.Request) {
	// get credentials
	creds, err := s.provider.GetCredentials()
	if err != nil {
		if _, err := fmt.Fprintf(w, "failed to get credentials, err: %v", err); err != nil {
			s.log.Error("failed to write response", zap.Error(err))
		}
		return
	}
	// parse credentials
	credsStr, err := creds.ToJSON()
	if err != nil {
		if _, err := fmt.Fprintf(w, "failed to marshal credentials, err: %v", err); err != nil {
			s.log.Error("failed to write response", zap.Error(err))
		}
		return
	}
	// send credentials
	_, err = fmt.Fprint(w, string(credsStr))
	if err != nil {
		s.log.Error("failed to write response", zap.Error(err))
	}

}

// Run starts the HTTP server
func (s *Server) Run() {
	go func() {
		s.log.Info("listening", zap.String("address", s.addr))
		srv := &http.Server{
			Addr:    s.addr,
			Handler: s.router(),
		}
		err := srv.ListenAndServe()
		if err != nil {
			s.log.Fatal("failed to start server", zap.Error(err))
		}
	}()
}
