package internal

// identity is the default Identity implementation.
type Generator struct{}

// New constructs a private identity implementation.
func NewGenerator() Generator {
	return Generator{}
}
