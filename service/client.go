package service

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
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
		// fmt.Printf("%s", body)

	var offer Offer
		err = json.Unmarshal(body, &offer)
	return offer, peer.Host
}

func AcceptOffer(peer *Peer, offer Offer) {
		url := peer.URL() + "/offer/" + offer.UUID.String()
		res, err := http.Get(url)
		// TODO io.Copy
		body, err := io.ReadAll(res.Body)
		if err != nil {
				log.Fatal(err)
		}

		// TODO: decide what do to with the bloody thing based on it's kind
		fmt.Println(string(body))
}


