package identity

import "github.com/dipghoshraj/crew-assist/identity/internal"

type Identity interface {
	GenerateAgentID() string
}

// NewIdentity returns a production-ready Identity implementation.
func NewIdentity() Identity {
	return internal.NewGenerator()
}
