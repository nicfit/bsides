package bsides

import (
	"encoding/json"
	"fmt"
	"sort"
	"testing"
	"uuid"

	"github.com/stretchr/testify/assert"
)

func TestID(t *testing.T) {
	assert.Equal(t, ID(uuid.Nil()), NilID)

	id := ID{}
	assert.Zero(t, id)
	assert.True(t, id.IsNil())
	assert.Equal(t, "00000000-0000-0000-0000-000000000000", id.String())
	assert.Equal(t, id, NilID)
}

func TestNewID(t *testing.T) {
	id := NewID()
	assert.False(t, id.IsNil())
	assert.NotEqual(t, NilID, id)
	assert.NotEqual(t, NewID().String(), NewID().String())

	id2 := NewID()
	id3 := NewID()
	series := []string{id2.String(), id3.String(), id.String(), NilID.String()}
	sort.Strings(series)
	assert.Equal(t, series[0], NilID.String())
	assert.Equal(t, series[1], id.String())
	assert.Equal(t, series[2], id2.String())
	assert.Equal(t, series[3], id3.String())
}

func TestEntry(t *testing.T) {
	e := Entry{}
	assert.True(t, e.IsZero())
	assert.Equal(t, NilID, e.ID)
	assert.Nil(t, e.Item)
}

func TestURL(t *testing.T) {
	url, err := ParseURL("http://nhl.com/1205.ogg")
	assert.NoError(t, err)
	assert.Equal(t, "http", url.Scheme)
	assert.Equal(t, "/1205.ogg", url.Path)

	type obj struct {
		Url    URL
		UrlPtr *URL
	}
	type tcase struct {
		path         string
		expectScheme bool
	}
	for _, tc := range []tcase{
		{"/games/1205.ogg", true},
		{"/1205.ogg", true},
		{"games/1205.ogg", false},
		{"1205.ogg", false},
	} {
		t.Run(tc.path, func(t *testing.T) {
			url, err := ParseURL(tc.path)
			assert.NoError(t, err)
			if tc.expectScheme {
				assert.Equal(t, "file", url.Scheme)
				assert.Equal(t, "file://"+tc.path, url.String())
			} else {
				assert.Equal(t, "", url.Scheme)
				assert.Equal(t, tc.path, url.String())
			}
			assert.Equal(t, tc.path, url.Path)

			o := obj{*url, url}
			j, err := json.Marshal(o)
			assert.NoError(t, err)
			assert.Equal(t,
				fmt.Sprintf(`{"Url":"%s","UrlPtr":"%s"}`, o.Url.String(), o.UrlPtr.String()),
				string(j))

			var o2 obj
			err = json.Unmarshal(j, &o2)
			assert.NoError(t, err)
			assert.Equal(t, o.Url, o2.Url)
			assert.Equal(t, *o.UrlPtr, *o2.UrlPtr)
		})
	}
}

func TestURLInvalid(t *testing.T) {
	type tcase struct {
		url string
	}
	for _, tc := range []tcase{
		{""},
		{"http:// LGR.com"},
	} {
		t.Run(tc.url, func(t *testing.T) {
			url, err := ParseURL(tc.url)
			assert.Error(t, err)
			assert.Nil(t, url)
		})
	}
}
