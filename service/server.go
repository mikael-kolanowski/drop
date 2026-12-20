package service

import (
	"encoding/json"
	"io"
	"net"
	"net/http"
	"uuid"
)

type OfferKind int

const (
	OfferKindText = iota
	OfferKindFile
)

type Offer struct {
	UUID     uuid.UUID `json:"uuid"`
	Kind     OfferKind `json:"kind"`
	Filename string    `json:"filename,omitempty"`
	Size     int       `json:"size"`
}

func handleManifest(offer Offer) func(w http.ResponseWriter, _ *http.Request) {
	return func(w http.ResponseWriter, _ *http.Request) {
		marshalled, _ := json.Marshal(offer)
		io.WriteString(w, string(marshalled))
	}
}

func handleAcceptOffer(offer Offer, r io.Reader) func(w http.ResponseWriter, req *http.Request) {
	return func(w http.ResponseWriter, req *http.Request) {
		idString := req.PathValue("id")
		if uuid.MustParse(idString) != offer.UUID {
			http.Error(w, "no such offer", http.StatusNotFound)
			return
		}
		data, _ := io.ReadAll(r)
		io.WriteString(w, string(data))
	}
}

type Server struct {
	Port     int
	server   *http.Server
	listener net.Listener
}

func (s *Server) Serve() {
	s.server.Serve(s.listener)
}

func NewServer(offer Offer, r io.Reader) (*Server, error) {
	mux := http.NewServeMux()
	mux.HandleFunc("/offer", handleManifest(offer))
	mux.HandleFunc("/offer/{id}", handleAcceptOffer(offer, r))

	// Get an OS-assigned port
	listener, err := net.Listen("tcp", ":0")
	if err != nil {
		return nil, err
	}
	port := listener.Addr().(*net.TCPAddr).Port

	server := &http.Server{Handler: mux}

	return &Server{Port: port, server: server, listener: listener}, nil
}
