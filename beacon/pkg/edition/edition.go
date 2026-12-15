// Package edition selects the product edition at build time.
//
// The default build is Community. Enterprise builds must pass
// `-tags enterprise`. Community is the safe default so a missing build tag
// can never unlock multi-node transport.
package edition

const (
	// Community is the open-source, single-agent edition.
	Community = "community"
	// Enterprise is the private edition.
	Enterprise = "enterprise"

	// UnlimitedAgents means the edition policy does not cap the agent count.
	UnlimitedAgents = -1
)

// Transport identifies the control-plane transport requested by an Agent.
type Transport string

const (
	// TransportSocket is the local Unix Socket channel used by Community.
	TransportSocket Transport = "socket"
	// TransportTCP is the multi-node TCP + mTLS channel.
	TransportTCP Transport = "tcp"
)

// Policy is the immutable build-level edition policy used by admission.
type Policy interface {
	// Edition returns the build edition code.
	Edition() string
	// MaxAgents returns the build-level agent cap; UnlimitedAgents means no cap.
	MaxAgents() int
	// AllowTransport reports whether a new or known agent may use transport.
	AllowTransport(transport Transport, known bool) bool
	// AllowAgent reports whether an agent may be admitted. current is the
	// number of distinct known agents before this admission.
	AllowAgent(agentID string, known bool, current int) bool
}
