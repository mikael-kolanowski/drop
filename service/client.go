package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode"
	"uuid"
)

func get(url string, timeout time.Duration) (*http.Response, error) {
	client := http.Client{
		Timeout: timeout,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	res, err := client.Get(url)
	if err != nil {
		return nil, err
	}
	if res.StatusCode != http.StatusOK {
		res.Body.Close()
		return nil, fmt.Errorf("GET %s: %s", url, res.Status)
	}
	return res, nil
}

func GetManifest(peer *Peer) (Offer, error) {
	res, err := get(peer.URL()+"/offer", 5*time.Second)
	if err != nil {
		return Offer{}, err
	}
	defer res.Body.Close()

	const maxSize = 64 << 10
	body, err := io.ReadAll(http.MaxBytesReader(nil, res.Body, maxSize))
	if err != nil {
		return Offer{}, fmt.Errorf("reading manifest: %w", err)
	}

	// Zero is valid for both text offers and empty files.
	offer := Offer{Kind: -1, Size: -1}
	if err := json.Unmarshal(body, &offer); err != nil {
		return Offer{}, fmt.Errorf("invalid manifest: %w", err)
	}
	if err := offer.validate(); err != nil {
		return Offer{}, err
	}
	return offer, nil
}

func (offer Offer) validate() error {
	if offer.UUID == uuid.Nil() || offer.Size < 0 {
		return fmt.Errorf("invalid offer ID or size")
	}
	switch offer.Kind {
	case OfferKindText:
		return nil
	case OfferKindFile:
		name := offer.Filename
		if !filepath.IsLocal(name) || name == "." || filepath.Base(name) != name || strings.ContainsFunc(name, unicode.IsControl) {
			return fmt.Errorf("invalid filename %q", name)
		}
		return nil
	default:
		return fmt.Errorf("unknown offer kind %d", offer.Kind)
	}
}

func AcceptOffer(peer *Peer, offer Offer) error {
	if err := offer.validate(); err != nil {
		return err
	}
	if offer.Kind == OfferKindText {
		return download(peer, offer, os.Stdout)
	}

	// Reserve the name before consuming the sender's single-use offer.
	file, err := os.OpenFile(offer.Filename, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	err = download(peer, offer, file)
	err = errors.Join(err, file.Close())
	if err != nil {
		return errors.Join(err, os.Remove(offer.Filename))
	}
	return nil
}

func download(peer *Peer, offer Offer, w io.Writer) error {
	res, err := get(peer.URL()+"/offer/"+offer.UUID.String(), transferTimeout)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.ContentLength >= 0 && res.ContentLength != offer.Size {
		return fmt.Errorf("expected %d bytes, server reported %d", offer.Size, res.ContentLength)
	}
	n, err := io.Copy(w, http.MaxBytesReader(nil, res.Body, offer.Size))
	if err == nil && n != offer.Size {
		err = io.ErrUnexpectedEOF
	}
	if err != nil {
		return fmt.Errorf("received %d of %d bytes: %w", n, offer.Size, err)
	}
	return nil
}
