// Uses map[T]struct{} with a specified capacity.
// Concurrent operations need protection.
package set

type Set[T comparable] map[T]struct{}

func New[T comparable](capacity int) Set[T] {
	capacity = max(0, capacity)
	return make(map[T]struct{}, capacity)
}

func (s Set[T]) Add(v T) {
	s[v] = struct{}{}
}

func (s Set[T]) Contains(v T) bool {
	_, ok := s[v]
	return ok
}

func (s Set[T]) Delete(v T) {
	delete(s, v)
}
