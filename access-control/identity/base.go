package identity

type Identity struct {
	ID     string `json:"id"`
	Policy string `json:"policy,omitempty"`
}

func NewIdentity() *Identity {
	return &Identity{}
}
