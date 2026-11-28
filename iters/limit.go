package iters

import "github.com/nicfit/bsides"

type limitIter struct {
	iteratorWrapper
	limit, count int
}

func NewLimitIter(iter bsides.Iterator, limit int) bsides.Iterator {
	return &limitIter{base: iter, limit: limit}
}

func (i *limitIter) Reset() {
	i.count = 0
	i.base.Reset()
}

func (i *limitIter) Next() bsides.Entry {
	if i.count >= i.limit {
		return bsides.Entry{}
	}

	next := i.base.Next()
	if !next.IsZero() {
		i.count++
	}
	return next
}

func (i *limitIter) Prev() bsides.Entry {
	if i.count >= i.limit {
		return bsides.Entry{}
	}

	prev := i.base.Prev()
	if !prev.IsZero() {
		i.count++
	}
	return prev
}

func (i *limitIter) HasNext() bool {
	return i.count < i.limit && i.base.HasNext()
}

func (i *limitIter) HasPrev() bool {
	return i.count < i.limit && i.base.HasPrev()
}
