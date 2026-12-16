package model

const (
	DocPassport = "passport"
	DocMedical  = "medical"
	DocOther    = "other"
)

type Document struct {
	ID         int64
	StudentID  int64
	DocType    string
	Number     string
	IssuedAt   *string
	IssuedBy   *string
	ValidUntil *string
}
