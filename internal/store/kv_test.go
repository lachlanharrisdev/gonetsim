package store

import (
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStoreCRUD(t *testing.T) {
	s := NewStore(nil) // nil budget gets the default budget

	_, ok := s.Get("missing")
	assert.False(t, ok)
	assert.False(t, s.Has("missing"))

	require.NoError(t, s.Set("k", "v"))
	v, ok := s.Get("k")
	assert.True(t, ok)
	assert.Equal(t, "v", v)
	assert.True(t, s.Has("k"))

	_ = s.Set("k", "v2")
	v, _ = s.Get("k")
	assert.Equal(t, "v2", v)

	s.Delete("k")
	assert.False(t, s.Has("k"))
}

func TestStoreLimits(t *testing.T) {
	tests := []struct {
		name    string
		key     string
		value   string
		wantErr string
	}{
		{name: "empty key", key: "", value: "v", wantErr: "key must not be empty"},
		{name: "oversized key", key: string(make([]byte, MaxKeyLen+1)), value: "v", wantErr: "key exceeds maximum size"},
		{name: "oversized value", key: "k", value: string(make([]byte, MaxValueLen+1)), wantErr: "value exceeds maximum size"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := NewStore(nil).Set(tt.key, tt.value)
			require.Error(t, err)
			assert.Contains(t, err.Error(), tt.wantErr)
		})
	}
}

func TestBudget(t *testing.T) {
	b := NewBudget(8)
	a, c := NewStore(b), NewStore(b) // both stores share the budget

	require.NoError(t, a.Set("a", "1234"))
	require.ErrorContains(t, c.Set("c", "567890"), "state limit")

	a.Delete("a")
	require.NoError(t, c.Set("c", "5678"))

	_ = c.Set("c", "12")
	require.NoError(t, a.Set("a", "123456"))
}

func TestStoreConcurrent(t *testing.T) {
	s := NewStore(NewBudget(DefaultTotalLimit))
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			key := string(rune('a' + i))
			for j := 0; j < 100; j++ {
				_ = s.Set(key, "some value")
				s.Has(key)
				s.Get(key)
				s.Delete(key)
			}
		}(i)
	}
	wg.Wait()
}
