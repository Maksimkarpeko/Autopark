package model

type Contract struct {
	ID                 int64
	StudentID          int64
	Number             string
	SignedAt           string
	Price              float64
	Status             string
	Note               *string
	ArchiveNumber      *string
	PDNConsentReceived bool
}
