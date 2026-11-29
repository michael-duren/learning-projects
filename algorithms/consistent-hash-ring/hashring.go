package hashring

type HashRing struct {
	// TODO: Define your data structure.
}

func Constructor(replicas int, hash func(string) uint64) HashRing {
	panic("TODO: Constructor")
}

func (r *HashRing) Add(server string) {
	panic("TODO: Add")
}

func (r *HashRing) Remove(server string) {
	panic("TODO: Remove")
}

func (r *HashRing) Get(key string) string {
	panic("TODO: Get")
}
