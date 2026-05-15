package server

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"dns-control/internal/dns"
)

type Server struct {
	service dns.Service
	logger  *slog.Logger
	handler http.Handler
}

func New(service dns.Service, logger *slog.Logger) *Server {
	server := &Server{
		service: service,
		logger:  logger,
	}
	server.handler = server.loggingMiddleware(server.routes())

	return server
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.handler.ServeHTTP(w, r)
}

func (s *Server) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/dns", s.handleDNS)
	mux.HandleFunc("/", s.notFound)

	return mux
}

func (s *Server) notFound(w http.ResponseWriter, r *http.Request) {
	s.writeError(w, http.StatusNotFound, "endpoint not found")
}

func (s *Server) handleDNS(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		s.list(w, r)
	case http.MethodPost:
		s.add(w, r)
	case http.MethodDelete:
		s.remove(w, r)
	default:
		s.writeError(w, http.StatusBadRequest, "unsupported HTTP method")
	}
}

func (s *Server) list(w http.ResponseWriter, r *http.Request) {
	servers, err := s.service.List(r.Context())
	if err != nil {
		s.logger.Error("failed to list DNS servers", "error", err)
		s.writeError(w, http.StatusInternalServerError, "failed to list DNS servers")
		return
	}

	s.logger.Info("DNS servers listed", "count", len(servers))
	s.writeJSON(w, http.StatusOK, dnsListResponse{Servers: servers})
}

func (s *Server) add(w http.ResponseWriter, r *http.Request) {
	request, ok := s.decodeDNSRequest(w, r)
	if !ok {
		return
	}

	if err := s.service.Add(r.Context(), request.Server); err != nil {
		s.handleServiceError(w, err, "failed to add DNS server")
		return
	}

	s.logger.Info("DNS server added", "server", request.Server)
	s.writeJSON(w, http.StatusCreated, dnsServerResponse{Server: request.Server})
}

func (s *Server) remove(w http.ResponseWriter, r *http.Request) {
	request, ok := s.decodeDNSRequest(w, r)
	if !ok {
		return
	}

	if err := s.service.Remove(r.Context(), request.Server); err != nil {
		s.handleServiceError(w, err, "failed to remove DNS server")
		return
	}

	s.logger.Info("DNS server removed", "server", request.Server)
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) decodeDNSRequest(w http.ResponseWriter, r *http.Request) (dnsServerRequest, bool) {
	defer r.Body.Close()

	var request dnsServerRequest
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&request); err != nil {
		s.logger.Error("failed to decode request body", "error", err)
		s.writeError(w, http.StatusBadRequest, "invalid request body")
		return dnsServerRequest{}, false
	}

	if request.Server == "" {
		s.writeError(w, http.StatusBadRequest, "server is required")
		return dnsServerRequest{}, false
	}

	return request, true
}

func (s *Server) handleServiceError(w http.ResponseWriter, err error, internalMessage string) {
	switch {
	case errors.Is(err, dns.ErrInvalidIP):
		s.writeError(w, http.StatusBadRequest, "invalid DNS server IP address")
	case errors.Is(err, dns.ErrAlreadyExists):
		s.writeError(w, http.StatusConflict, "DNS server already exists")
	case errors.Is(err, dns.ErrNotFound):
		s.writeError(w, http.StatusNotFound, "DNS server not found")
	default:
		s.logger.Error(internalMessage, "error", err)
		s.writeError(w, http.StatusInternalServerError, internalMessage)
	}
}

func (s *Server) writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(value); err != nil {
		s.logger.Error("failed to write response", "error", err)
	}
}

func (s *Server) writeError(w http.ResponseWriter, status int, message string) {
	s.logger.Error("request failed", "status", status, "error", message)
	s.writeJSON(w, status, errorResponse{Error: message})
}

func (s *Server) loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		recorder := &statusRecorder{
			ResponseWriter: w,
			status:         http.StatusOK,
		}

		next.ServeHTTP(recorder, r)

		s.logger.Info(
			"incoming request",
			"method", r.Method,
			"path", r.URL.Path,
			"status", recorder.status,
			"duration", time.Since(start).String(),
			"remote_addr", r.RemoteAddr,
		)
	})
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

type dnsServerRequest struct {
	Server string `json:"server"`
}

type dnsServerResponse struct {
	Server string `json:"server"`
}

type dnsListResponse struct {
	Servers []string `json:"servers"`
}

type errorResponse struct {
	Error string `json:"error"`
}
