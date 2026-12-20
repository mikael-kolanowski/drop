package service

import (
	"encoding/json"
	"io"
	"net/http"
	"os"

	"charm.land/log/v2"
)

func GetManifest(peer *Peer) (Offer, string) {
	url := peer.URL() + "/offer"
	res, err := http.Get(url)
	body, err := io.ReadAll(res.Body)
	if res.StatusCode > 299 {
		log.Fatalf("Response failed with status code: %d", res.StatusCode)
	}
	if err != nil {
		log.Fatal(err)
	}

	var offer Offer
	err = json.Unmarshal(body, &offer)
	return offer, peer.Host
}

func AcceptOffer(peer *Peer, offer Offer) {
	url := peer.URL() + "/offer/" + offer.UUID.String()
	res, err := http.Get(url)

	var w io.Writer
	switch offer.Kind {
	case OfferKindText:
		w = os.Stdout
	case OfferKindFile:
		w, err = os.Create(offer.Filename)
	}

	io.Copy(w, res.Body)
	if err != nil {
		log.Fatal(err)
	}
}
