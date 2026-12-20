package service

import (
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/hashicorp/mdns"
)

func localPeer(port int) *Peer {
	return &Peer{&mdns.ServiceEntry{AddrV4: net.IPv4(127, 0, 0, 1), Port: port}}
}

func TestFileTransfer(t *testing.T) {
	t.Chdir(t.TempDir())
	path := filepath.Join(t.TempDir(), "picture.jpg")
	data := strings.Repeat("\x00\xff\x01", 32768)
	if err := os.WriteFile(path, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	offer, file, err := NewFileOffer(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	server, err := StartServer(offer, file)
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()
	peer := localPeer(server.Port)
	manifest, err := GetManifest(peer)
	if err != nil || manifest != offer || manifest.Filename != "picture.jpg" {
		t.Fatalf("unexpected manifest %+v, error %v", manifest, err)
	}

	if err := os.WriteFile(manifest.Filename, []byte("keep"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := AcceptOffer(peer, manifest); !errors.Is(err, os.ErrExist) {
		t.Fatalf("expected name collision, got %v", err)
	}
	if got, err := os.ReadFile(manifest.Filename); err != nil || string(got) != "keep" {
		t.Fatalf("existing file changed: %q, %v", got, err)
	}

	t.Chdir(t.TempDir())
	if err := AcceptOffer(peer, manifest); err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(manifest.Filename); err != nil || string(got) != data {
		t.Fatalf("incorrect download (%d bytes): %v", len(got), err)
	}
}

func TestIncompleteTransfer(t *testing.T) {
	t.Chdir(t.TempDir())
	offer := Offer{UUID: uuid.New(), Kind: OfferKindFile, Filename: "short", Size: 10}
	server, err := StartServer(offer, strings.NewReader("abc"))
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()
	if err := AcceptOffer(localPeer(server.Port), offer); err == nil {
		t.Fatal("receiver accepted a truncated response")
	}
	if _, err := os.Stat(offer.Filename); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("partial file left behind: %v", err)
	}
	select {
	case err := <-server.Done:
		if err == nil {
			t.Fatal("sender reported success")
		}
	case <-time.After(time.Second):
		t.Fatal("sender did not report the failed transfer")
	}
}

func TestFailedDownloadLeavesNoFile(t *testing.T) {
	t.Chdir(t.TempDir())
	offer := Offer{UUID: uuid.New(), Kind: OfferKindFile, Filename: "download", Size: 3}
	for _, status := range []int{http.StatusNotFound, http.StatusOK} {
		s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(status)
			w.(http.Flusher).Flush() // No Content-Length, as with a chunked response.
			io.WriteString(w, "bad")
			if status == http.StatusOK {
				io.WriteString(w, "extra bytes")
			}
		}))
		err := AcceptOffer(localPeer(s.Listener.Addr().(*net.TCPAddr).Port), offer)
		s.Close()
		if err == nil {
			t.Fatalf("accepted invalid HTTP %d response", status)
		}
		if _, err := os.Stat(offer.Filename); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("unexpected output after HTTP %d: %v", status, err)
		}
	}
}

func TestSingleUseOffer(t *testing.T) {
	offer := Offer{UUID: uuid.New(), Size: 5}
	server, err := StartServer(offer, strings.NewReader("hello"))
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()
	url := localPeer(server.Port).URL() + "/offer/"
	res, err := http.Head(url + offer.UUID.String())
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusMethodNotAllowed {
		t.Fatalf("HEAD: %s", res.Status)
	}
	res, err = http.Get(url + "bad-id")
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusNotFound {
		t.Fatalf("bad ID: %s", res.Status)
	}

	results := make(chan int, 2)
	for range 2 {
		go func() {
			res, err := http.Get(url + offer.UUID.String())
			if err != nil {
				t.Error(err)
				results <- 0
				return
			}
			defer res.Body.Close()
			body, err := io.ReadAll(res.Body)
			if err != nil || res.StatusCode == http.StatusOK && string(body) != "hello" {
				t.Errorf("unexpected payload %q, error %v", body, err)
			}
			results <- res.StatusCode
		}()
	}
	statuses := map[int]bool{<-results: true, <-results: true}
	if !statuses[http.StatusOK] || !statuses[http.StatusGone] {
		t.Fatalf("unexpected responses: %v", statuses)
	}
}

func TestRejectInvalidManifest(t *testing.T) {
	for _, body := range []string{
		`{"uuid":`,
		`{"uuid":"` + uuid.New().String() + `","kind":1,"filename":"../file","size":1}`,
		`{"uuid":"` + uuid.New().String() + `","kind":42,"size":1}`,
	} {
		s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			io.WriteString(w, body)
		}))
		_, err := GetManifest(localPeer(s.Listener.Addr().(*net.TCPAddr).Port))
		s.Close()
		if err == nil {
			t.Errorf("accepted %q", body)
		}
	}
}
