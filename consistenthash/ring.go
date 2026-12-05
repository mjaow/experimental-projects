// Package consistenthash teaches virtual-node placement, clockwise lookup,
// deterministic collision handling, and how membership changes key ownership.
package consistenthash

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"sort"
)

type point struct {
	node string
	hash uint64
}

// Ring keeps a sorted slice to make the algorithm easy to follow. Membership
// changes mutate it in place; concurrent Add/Remove and Lookup are unsupported.
// For live updates, an RWMutex is a simple extension. Atomically swapping immutable
// snapshots avoids read locks, at the cost of extra memory and coordinating writers.
type Ring struct {
	virtualNodes int
	points       []point
}

// New uses the same point count for each node. More points usually improve balance,
// but grow the ring and lookup cost; weighted rings give larger nodes more points.
func New(virtualNodes int) *Ring {
	if virtualNodes < 1 {
		panic("virtualNodes must be positive")
	}
	return &Ring{virtualNodes: virtualNodes}
}

func (r *Ring) Add(name string) {
	if name == "" {
		panic("node name must not be empty")
	}
	for _, p := range r.points {
		if p.node == name {
			return
		}
	}
	// Hashing "node#index" gives reproducible positions scattered around the ring.
	// Adding i to hash(node) would cluster them. Ketama instead derives multiple
	// points from each MD5 digest; compatibility requires its exact generation scheme.
	for i := 0; i < r.virtualNodes; i++ {
		id := fmt.Sprintf("%s#%d", name, i)
		r.points = append(r.points, point{name, hashKey(id)})
	}
	sort.Slice(r.points, func(i, j int) bool {
		// If points share a hash, keep them all and sort by node name.
		// Example: node-a and node-b both land at 100. Lookup chooses node-a.
		// Removing node-a lets node-b take over. Until then, node-b's point at 100
		// gets no keys; its other virtual points still work. Sorting by name makes
		// routers agree even when they add nodes in different orders.
		//
		// We accept these rare unused points to keep the example simple.
		// A 128-bit hash would reduce collisions but use more memory. Another option
		// is to add a suffix (a "salt") and hash again. All routers would need the
		// same rule for which point moves and how to choose its new position.
		if r.points[i].hash == r.points[j].hash {
			return r.points[i].node < r.points[j].node
		}
		return r.points[i].hash < r.points[j].hash
	})
}

func (r *Ring) Remove(name string) {
	points := r.points[:0]
	for _, p := range r.points {
		if p.node != name {
			points = append(points, p)
		}
	}
	r.points = points
}

func (r *Ring) Lookup(key string) string {
	if len(r.points) == 0 {
		return ""
	}
	hash := hashKey(key)
	// Search returns the first point at a position, including the name tie-break.
	// Different keys with the same hash share a shard; storage must retain the
	// original keys rather than use this routing hash as a unique record ID.
	i := sort.Search(len(r.points), func(i int) bool {
		return r.points[i].hash >= hash
	})
	if i == len(r.points) {
		i = 0
	}
	return r.points[i].node
}

// hashKey uses SHA-256 for reproducible, well-distributed positions using only Go's
// standard library. For higher throughput with trusted keys, xxHash64 or MurmurHash3
// are common alternatives; we accept extra CPU work here to avoid a dependency.
// Keeping 64 bits reduces ring-point collisions versus 32 bits, and a fixed byte
// order makes clients agree. Changing the algorithm or encoding remaps keys, which
// requires coordinated routing changes and, for stored records, data migration.
func hashKey(key string) uint64 {
	sum := sha256.Sum256([]byte(key))
	return binary.BigEndian.Uint64(sum[:8])
}
