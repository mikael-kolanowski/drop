package service

import (
	"io"
	"net"
	"net/http"
	"uuid"
)

type OfferKind int
const(
	OfferKindText = iota
	OfferKindFile
)
type Offer struct {
	UUID uuid.UUID
	Kind OfferKind
	Content string
	Filename string
	Size uint
}

func handleManifest(offer Offer) func(w http.ResponseWriter, _ *http.Request) {
	return func(w http.ResponseWriter, _ *http.Request) {
		io.WriteString(w, offer.UUID.String())
	}
}

func handleAcceptOffer(offer Offer) func(w http.ResponseWriter, req *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		idString := r.PathValue("id")
		if uuid.MustParse(idString) != offer.UUID {
			http.NotFound(w, r)
			return
		}
		io.WriteString(w, offer.Content)
	}
}

type Server struct {
	Port int
	server *http.Server

	listener net.Listener
}

func (s *Server) Serve() {
	s.server.Serve(s.listener)
}

func NewServer(offer Offer) (*Server, error) {
	mux := http.NewServeMux()
	mux.HandleFunc("/offer", handleManifest(offer))
	mux.HandleFunc("/offer/{id}", handleAcceptOffer(offer))

	// Get an OS-assigned port
	listener, err := net.Listen("tcp", ":0")
	if err != nil {
		return nil, err
	}
	port := listener.Addr().(*net.TCPAddr).Port

	server := &http.Server{Handler: mux}

	return &Server{Port: port, server: server, listener: listener,}, nil
}
