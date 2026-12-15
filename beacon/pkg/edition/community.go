//go:build !enterprise

package edition

type communityPolicy struct{}

// NewPolicy returns the Community edition policy for default builds.
func NewPolicy() Policy {
	return communityPolicy{}
}

func (communityPolicy) Edition() string {
	return Community
}

func (communityPolicy) MaxAgents() int {
	return 1
}

func (communityPolicy) AllowTransport(transport Transport, _ bool) bool {
	return transport == TransportSocket
}

func (communityPolicy) AllowAgent(_ string, known bool, current int) bool {
	if known {
		return true
	}
	return current < 1
}
