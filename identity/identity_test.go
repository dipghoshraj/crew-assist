package identity

import (
	"testing"

	"github.com/google/uuid"
)

func TestNewIdentity_ReturnsValidUUID(t *testing.T) {
	i := NewIdentity()
	id := i.GenerateAgentID()

	if _, err := uuid.Parse(id); err != nil {
		t.Fatalf("expected valid UUID, got %q: %v", id, err)
	}
}
