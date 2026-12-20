package service

import (
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"uuid"

	"charm.land/log/v2"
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

func (o Offer) String() string {
	switch o.Kind {
	case OfferKindText:
		return fmt.Sprintf("%d bytes", o.Size)
	case OfferKindFile:
		return fmt.Sprintf("%s (%d bytes)", o.Filename, o.Size)
	default:
		return ""
	}
}

func NewFileOffer(filePath string) (Offer, *os.File) {
	file, _ := os.Open(filePath)
	fileInfo, _ := file.Stat()
	return Offer{
		UUID:     uuid.New(),
		Kind:     OfferKindFile,
		Filename: filePath,
		Size:     int(fileInfo.Size()),
	}, file
}

func handleManifest(offer Offer) func(w http.ResponseWriter, _ *http.Request) {
	return func(w http.ResponseWriter, _ *http.Request) {
		marshalled, _ := json.Marshal(offer)
		io.WriteString(w, string(marshalled))
	}
}

func handleAcceptOffer(offer Offer, r io.Reader, done chan<- bool) func(w http.ResponseWriter, req *http.Request) {
	return func(w http.ResponseWriter, req *http.Request) {
		idString := req.PathValue("id")
		if uuid.MustParse(idString) != offer.UUID {
			http.Error(w, "no such offer", http.StatusNotFound)
			return
		}
		data, _ := io.ReadAll(r)
		io.WriteString(w, string(data))
		done <- true
		log.Info("Done.")
	}
}

type Server struct {
	Port     int
	Done     <-chan bool
	server   *http.Server
	listener net.Listener
}

func (s *Server) Serve() {
	s.server.Serve(s.listener)
}

func NewServer(offer Offer, r io.Reader) (*Server, error) {
	done := make(chan bool)
	mux := http.NewServeMux()
	mux.HandleFunc("/offer", handleManifest(offer))
	mux.HandleFunc("/offer/{id}", handleAcceptOffer(offer, r, done))

	// Get an OS-assigned port
	listener, err := net.Listen("tcp", ":0")
	if err != nil {
		return nil, err
	}
	port := listener.Addr().(*net.TCPAddr).Port

	server := &http.Server{Handler: mux}

	return &Server{Port: port, server: server, listener: listener, Done: done}, nil
}
