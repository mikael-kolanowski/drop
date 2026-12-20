package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"strconv"
	"sync/atomic"
	"time"
	"uuid"

	"charm.land/log/v2"
)

type OfferKind int

const transferTimeout = 2 * time.Minute

const (
	OfferKindText = iota
	OfferKindFile
)

type Offer struct {
	UUID     uuid.UUID `json:"uuid"`
	Kind     OfferKind `json:"kind"`
	Filename string    `json:"filename,omitempty"`
	Size     int64     `json:"size"`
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

func NewFileOffer(filePath string) (Offer, *os.File, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return Offer{}, nil, err
	}
	info, err := file.Stat()
	if err != nil {
		file.Close()
		return Offer{}, nil, err
	}
	if !info.Mode().IsRegular() {
		file.Close()
		return Offer{}, nil, fmt.Errorf("%s is not a regular file", filePath)
	}
	return Offer{
		UUID:     uuid.New(),
		Kind:     OfferKindFile,
		Filename: info.Name(),
		Size:     info.Size(),
	}, file, nil
}

func handleManifest(offer Offer) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(offer); err != nil {
			log.Error("Sending manifest", "err", err)
		}
	}
}

func handleAcceptOffer(offer Offer, r io.Reader, done chan<- error) http.HandlerFunc {
	var claimed atomic.Bool
	return func(w http.ResponseWriter, req *http.Request) {
		// Go also routes HEAD requests to GET handlers. Only GET consumes the reader.
		if req.Method != http.MethodGet {
			w.Header().Set("Allow", http.MethodGet)
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		if claimed.Swap(true) {
			http.Error(w, "offer already accepted", http.StatusGone)
			return
		}

		w.Header().Set("Content-Length", strconv.FormatInt(offer.Size, 10))
		n, err := io.CopyN(w, r, offer.Size)
		if err == nil {
			err = http.NewResponseController(w).Flush()
		}
		if err != nil {
			err = fmt.Errorf("sent %d of %d bytes: %w", n, offer.Size, err)
		}
		done <- err
	}
}

type Server struct {
	*http.Server
	Port int
	Done <-chan error
}

func StartServer(offer Offer, r io.Reader) (*Server, error) {
	listener, err := net.Listen("tcp", ":0")
	if err != nil {
		return nil, err
	}
	port := listener.Addr().(*net.TCPAddr).Port

	done := make(chan error, 1)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /offer", handleManifest(offer))
	mux.HandleFunc("GET /offer/"+offer.UUID.String(), handleAcceptOffer(offer, r, done))

	server := &http.Server{
		Handler:      mux,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: transferTimeout,
	}
	go func() {
		if err := server.Serve(listener); !errors.Is(err, http.ErrServerClosed) {
			done <- err
		}
	}()
	return &Server{Server: server, Port: port, Done: done}, nil
}
