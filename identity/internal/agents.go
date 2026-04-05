// Package internal contains the private implementation for the identity module.
package internal

import "github.com/google/uuid"

// GenerateAgentID returns a new UUIDv4 string.
func (Generator) GenerateAgentID() string {
	return uuid.New().String()
}
