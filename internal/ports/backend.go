// Package ports defines the INTERFACES (contracts) that the outside world
// must implement in order to talk to our service.
//
// In Hexagonal Architecture, a PORT is like a plug socket on a wall:
//   - It says "I need something that looks like THIS".
//   - The ADAPTER is the actual plug that fits into that socket.
//
// Our service layer depends on these interfaces — never on concrete
// implementations.  This means we can swap adapters (e.g. replace a
// real HTTP client with a mock) without touching business logic.
package ports

import "github.com/gauthambinu/pos-transport/internal/domain"

// BackendClient is the PORT for talking to any backend system.
//
// Right now we have one adapter (HTTP client pointing at a mock server),
// but later this same interface could be satisfied by a gRPC client,
// an AWS SDK adapter, or even a test stub.
type BackendClient interface {
	// ForwardTransaction sends the transaction request to the backend
	// and returns whatever the backend responds with.
	//
	// The method signature uses domain types so the port stays
	// framework-agnostic — no Fiber, no net/http leaking in.
	ForwardTransaction(req domain.TransactionRequest) ([]byte, error)
	GetPushChannel() chan []byte
}
