package iters

import (
	"fmt"
	"sort"
	"testing"

	"github.com/nicfit/bsides"
	"github.com/stretchr/testify/assert"
)

// -- ShuffleIter
func TestNewShuffleIterator(t *testing.T) {
	pl := bsides.MakeTestPlaylist(t, 87)

	ordered := make([]string, 0, pl.Len())
	pl.ForEach(func(id bsides.ID, item bsides.Item) bool {
		ordered = append(ordered, id.String())
		return true
	})
	assert.Equal(t, pl.Len(), len(ordered))

	iter := NewShuffleIter(pl).(*ShuffleIter)
	assert.Equal(t, pl, iter.Playlist())
	assert.Zero(t, iter.Current())
	assert.Equal(t, pl.Len(), len(iter.shuffled))

	shuffled := make([]string, 0, pl.Len())
	for _, id := range iter.shuffled {
		shuffled = append(shuffled, id.String())
	}
	assert.NotEqual(t, ordered, shuffled)
	// Using uuidV7 means a string short can get back to the original order
	sort.Strings(shuffled)
	assert.Equal(t, ordered, shuffled)
}

func TestNewShuffleIteratorHasNextPrev(t *testing.T) {
	pl := bsides.MakeTestPlaylist(t, 8)
	iter := NewShuffleIter(pl).(*ShuffleIter)
	assert.Equal(t, pl.Len(), len(iter.shuffled))
	assert.Zero(t, iter.Current())
	assert.True(t, iter.HasNext())
	assert.True(t, iter.HasPrev())
}

func TestNewShuffleIteratorNext(t *testing.T) {
	pl := bsides.MakeTestPlaylist(t, 92)
	iter := NewShuffleIter(pl).(*ShuffleIter)
	assert.Equal(t, pl.Len(), len(iter.shuffled))
	assert.Zero(t, iter.Current())
	assert.True(t, iter.HasNext())

	var next bsides.Entry
	count := 0
	for iter.HasNext() {
		next = iter.Next()
		count++
		assert.LessOrEqual(t, count, pl.Len())
	}
	assert.Equal(t, pl.Len(), count)
	// The loop never resulted in a call to Next when !HasNext, so Current is valid
	assert.NotZero(t, iter.Current())
	assert.Equal(t, next, iter.Current())
	assert.False(t, iter.HasNext())
	assert.Zero(t, iter.Next())
	assert.Zero(t, iter.Current())
}

func TestNewShuffleIteratorPrev(t *testing.T) {
	pl := bsides.MakeTestPlaylist(t, 41)
	iter := NewShuffleIter(pl).(*ShuffleIter)
	assert.Equal(t, pl.Len(), len(iter.shuffled))
	assert.Zero(t, iter.Current())
	assert.True(t, iter.HasPrev())

	var prev bsides.Entry
	count := 0
	for iter.HasPrev() {
		prev = iter.Prev()
		count++
		assert.LessOrEqual(t, count, pl.Len())
	}
	assert.Equal(t, pl.Len(), count)
	// The loop never resulted in a call to Prev when !Hasprev, so Current is valid
	assert.NotZero(t, iter.Current())
	assert.Equal(t, prev, iter.Current())
	assert.False(t, iter.HasPrev())
	assert.Zero(t, iter.Prev())
	assert.Zero(t, iter.Current())
}

func TestNewShuffleIteratorEmpty(t *testing.T) {
	pl := bsides.MakeTestPlaylist(t, 0)
	iter := NewShuffleIter(pl).(*ShuffleIter)
	assert.False(t, iter.HasPrev())
	assert.False(t, iter.HasNext())
	assert.Zero(t, iter.Current())
	assert.Zero(t, iter.Next())
}

func TestNewShuffleIteratorSelect(t *testing.T) {
	pl := bsides.MakeTestPlaylist(t, 4)
	third := pl.Entries()[2].ID
	iter := NewShuffleIter(pl).(*ShuffleIter)

	assert.True(t, iter.Select(third))
	assert.Equal(t, pl.Get(third), iter.Current())
	assert.NotContains(t, iter.shuffled, third)

	assert.False(t, iter.Select(bsides.NewID()))

	assert.True(t, iter.Select(pl.Entries()[3].ID))
	assert.True(t, iter.Select(pl.Entries()[0].ID))
	assert.True(t, iter.HasNext())

	// Last item...
	assert.True(t, iter.Select(pl.Entries()[1].ID))
	assert.False(t, iter.HasNext())

	iter.Reset()
	assert.True(t, iter.HasNext())
}

func TestShuffleWithRepeating(t *testing.T) {
	pl := bsides.MakeTestPlaylist(t, 634)
	shuffle := NewShuffleIter(pl)
	repeating := NewRepeatingIter(shuffle, 5)
	for range 3 {
		assert.NotZero(t, repeating.Next())
	}
	for range 5 {
		assert.NotZero(t, repeating.Prev())
	}
}

// -- RepeatIter
func TestNewRepeatingIteratorSizeZero(t *testing.T) {
	// An empty playlist
	var iter bsides.Iterator
	empty := bsides.NewPlaylist()
	iter = NewRepeatingIter(bsides.NewSequentialIter(empty), 3)
	assert.Equal(t, empty, iter.Playlist())
	assert.False(t, iter.HasNext())
	assert.False(t, iter.HasPrev())
	assert.Zero(t, iter.Next())
	assert.Zero(t, iter.Prev())
	assert.False(t, iter.Select(bsides.NewID()))
	assert.False(t, iter.Select(empty.Front()))
	assert.False(t, iter.Select(empty.Back()))
}

func TestNewRepeatingIteratorSizeOne(t *testing.T) {
	pl := bsides.MakeTestPlaylist(t, 1)

	iter := NewRepeatingIter(bsides.NewSequentialIter(pl), 3)
	// The iterator is not started, so...
	assert.Zero(t, iter.Current())
	// Size >0 means there is always a next/prev
	assert.True(t, iter.HasNext())
	assert.True(t, iter.HasPrev())

	next := iter.Next()
	assert.Equal(t, "Track 0", next.Item.DisplayName())
	assert.True(t, iter.HasNext())
	assert.True(t, iter.HasPrev())
	next = iter.Next()
	assert.Equal(t, "Track 0", next.Item.DisplayName())
}

func TestNewRepeatingIteratorSizeTwo(t *testing.T) {
	var iter bsides.Iterator
	pl := bsides.MakeTestPlaylist(t, 2)

	iter = NewRepeatingIter(bsides.NewSequentialIter(pl), 3)
	assert.Zero(t, iter.Current())
	assert.True(t, iter.HasNext())
	assert.True(t, iter.HasPrev())
	next := iter.Next()
	assert.Equal(t, "Track 0", next.Item.DisplayName())
	next = iter.Next()
	assert.Equal(t, "Track 1", next.Item.DisplayName())
	next = iter.Next()
	assert.Equal(t, "Track 0", next.Item.DisplayName())
	next = iter.Prev()
	assert.Equal(t, "Track 1", next.Item.DisplayName())
	next = iter.Prev()
	assert.Equal(t, "Track 0", next.Item.DisplayName())
}

func TestRepeatingIteratorPlaylistForward(t *testing.T) {
	pl := bsides.MakeTestPlaylist(t, 99)

	iter := NewRepeatingIter(bsides.NewSequentialIter(pl), 100)
	count := 0
	for range 1000 {
		assert.True(t, iter.HasNext())
		assert.True(t, iter.HasPrev())
		next := iter.Next()
		assert.Equal(t, fmt.Sprintf("Track %d", count), next.Item.DisplayName())
		count++
		if count == 99 {
			count = 0
		}
	}
}

func TestRepeatingIteratorPlaylistBackward(t *testing.T) {
	pl := bsides.MakeTestPlaylist(t, 99)

	iter := NewRepeatingIter(bsides.NewSequentialIter(pl), 100)
	count := 98
	for range 1000 {
		assert.True(t, iter.HasNext())
		assert.True(t, iter.HasPrev())
		next := iter.Prev()
		assert.Equal(t, fmt.Sprintf("Track %d", count), next.Item.DisplayName())
		count--
		if count == -1 {
			count = 98
		}
	}
}

func TestRepeatExhaustionNext(t *testing.T) {
	sz, times := 99, 2
	pl := bsides.MakeTestPlaylist(t, sz)
	iter := NewRepeatingIter(bsides.NewSequentialIter(pl), times)
	for i := range sz * (times + 1) {
		next := iter.Next()
		if i < sz*times {
			assert.NotZero(t, next)
		} else {
			assert.Zero(t, next)
			assert.False(t, iter.HasNext())
		}
	}
}

func TestRepeatExhaustionPrev(t *testing.T) {
	sz, times := 56, 3
	pl := bsides.MakeTestPlaylist(t, sz)
	iter := NewRepeatingIter(bsides.NewSequentialIter(pl), times)
	for i := range sz * (times + 1) {
		prev := iter.Prev()
		if i < sz*times {
			assert.NotZero(t, prev)
		} else {
			assert.Zero(t, prev)
			assert.False(t, iter.HasPrev())
		}
	}
}

// -- LimitIter
func TestLimitIterNext(t *testing.T) {
	const MAX = 324
	pl := bsides.MakeTestPlaylist(t, MAX)
	seq := bsides.NewSequentialIter(pl)

	for _, limit := range []int{0, 2, 45, 76, 295, MAX - 1, MAX} {
		t.Run(fmt.Sprintf("next limit=%d", limit), func(t *testing.T) {
			limiter := NewLimitIter(seq, limit)
			count := 0
			for limiter.HasNext() && count < MAX+1 {
				assert.NotZero(t, limiter.Next())
				count++
			}
			assert.LessOrEqual(t, count, MAX)
			assert.Equal(t, limit, count)
			assert.False(t, limiter.HasNext())
			assert.Zero(t, limiter.Next())
			if limit < MAX {
				assert.True(t, seq.HasNext())
			} else {
				assert.False(t, seq.HasNext())
			}
			limiter.Reset()
			if limit == 0 {
				assert.False(t, limiter.HasNext())
			} else {
				assert.True(t, limiter.HasNext())
			}
			assert.True(t, seq.HasNext())
		})
	}
}

func TestLimitIterPrev(t *testing.T) {
	const MAX = 243
	pl := bsides.MakeTestPlaylist(t, MAX)
	shuffle := NewShuffleIter(pl)

	for _, limit := range []int{0, 56, 89, 199, 203, MAX - 1, MAX} {
		t.Run(fmt.Sprintf("prev limit=%d", limit), func(t *testing.T) {
			limiter := NewLimitIter(shuffle, limit)
			count := 0
			for limiter.HasPrev() && count < MAX+1 {
				assert.NotZero(t, limiter.Prev())
				count++
			}
			assert.LessOrEqual(t, count, MAX)
			assert.Equal(t, limit, count)
			assert.False(t, limiter.HasPrev())
			assert.Zero(t, limiter.Prev())
			if limit < MAX {
				assert.True(t, shuffle.HasPrev())
			} else {
				assert.False(t, shuffle.HasPrev())
			}
			limiter.Reset()
			if limit == 0 {
				assert.False(t, limiter.HasPrev())
			} else {
				assert.True(t, limiter.HasPrev())
			}
			assert.True(t, shuffle.HasPrev())
		})
	}
}
