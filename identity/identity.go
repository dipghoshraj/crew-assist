package identity

import "github.com/dipghoshraj/crew-assist/identity/internal"

// Identity defines the public contract for agent identifier generation.
// Consumers should depend on this interface and use New() to obtain an implementation.
type Identity interface {
	GenerateAgentID() string
}

// NewIdentity returns a production-ready Identity implementation.
func NewIdentity() Identity {
	return internal.NewGenerator()
}
