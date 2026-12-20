package service

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
)

func GetManifest(peer *Peer) (Offer, string) {
	url := peer.URL() + "/offer"
	fmt.Println(url)
	res, err := http.Get(url)
	body, err := io.ReadAll(res.Body)
	if res.StatusCode > 299 {
		log.Fatalf("Response failed with status code: %d\n", res.StatusCode)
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
