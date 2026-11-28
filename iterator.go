package bsides

// NewSequentialIter iterates in sequence. Next will halt at the end, and Prev will halt at the beginning.
func NewSequentialIter(p Playlist) Iterator {
	iter := &SequentialIter{
		playlist: p,
	}
	iter.Reset()
	return iter
}

type SequentialIter struct {
	playlist Playlist
	curr     ID
	started  bool
}

func (it *SequentialIter) Playlist() Playlist {
	return it.playlist
}

func (it *SequentialIter) Reset() {
	it.curr = NilID
	it.started = false
}

func (it *SequentialIter) Current() Entry {
	return it.playlist.Get(it.curr)
}

func (it *SequentialIter) Next() (next Entry) {
	defer func() {
		if !next.IsZero() {
			it.started = true
		}
	}()

	if it.curr == NilID {
		it.curr = it.playlist.Front()
		next = it.playlist.Get(it.curr)
		return
	}

	if n := it.playlist.Next(it.curr); !n.IsNil() {
		it.curr = n
		next = it.playlist.Get(n)
		return
	}

	return
}

func (it *SequentialIter) Prev() Entry {
	if prev := it.playlist.Prev(it.curr); !prev.IsNil() {
		it.curr = prev
		return it.playlist.Get(prev)
	}

	return Entry{}
}

func (it *SequentialIter) Select(id ID) bool {
	if it.playlist.Get(id).IsZero() {
		return false
	}
	it.curr = id
	return true
}

func (it *SequentialIter) HasNext() bool {
	if !it.started && it.playlist.Len() > 0 {
		return true
	}
	return !it.playlist.Next(it.curr).IsNil()
}

func (it *SequentialIter) HasPrev() bool {
	return !it.playlist.Prev(it.curr).IsNil()
}
