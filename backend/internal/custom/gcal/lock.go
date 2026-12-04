package gcal

import (
	"sync"

	"github.com/google/uuid"
)

// groupLocks serializes everything that writes one group's links or events: a reconcile run,
// a calendar switch, disconnect, reconnect and the orphan sweep. It is package-level because
// the HTTP handlers, the reconciler and the sweeper each hold their own *Service.
var groupLocks sync.Map // uuid.UUID -> *sync.Mutex

func groupLock(gid uuid.UUID) *sync.Mutex {
	m, _ := groupLocks.LoadOrStore(gid, &sync.Mutex{})
	mu, _ := m.(*sync.Mutex)
	return mu
}

// withGroupLock runs fn while holding the group's lock.
func withGroupLock[T any](gid uuid.UUID, fn func() (T, error)) (T, error) {
	mu := groupLock(gid)
	mu.Lock()
	defer mu.Unlock()
	return fn()
}
