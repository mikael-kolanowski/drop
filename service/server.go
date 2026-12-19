package service

import "uuid"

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


