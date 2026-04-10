package identity

import (
	"github.com/google/uuid"
)

type Identity struct {
	ID        string   `json:"id"`
	AgentName string   `json:"agentname,omitempty"`
	Role      string   `json:"role,omitempty"`
	PolicyID  string   `json:"policyid,omitempty"`
	Metadata  Metadata `json:"metadata,omitempty"`
}

type Metadata struct {
	Model  string `json:"model,omitempty"`
	Region string `json:"region,omitempty"`
}

func NewIdentity(policyId string, agentName string, role string, metaData Metadata) *Identity {
	id := uuid.New().String()
	return &Identity{
		ID:        id,
		PolicyID:  policyId,
		AgentName: agentName,
		Role:      role,
		Metadata:  metaData,
	}
}
