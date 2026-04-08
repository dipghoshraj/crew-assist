package identity

type Identity struct {
	ID     string `json:"id"`
	policy string `json:"policy,omitempty"`
}

func NewIdentity() *Identity {
	return &Identity{}
}
