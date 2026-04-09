package application

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestPaginationValues(t *testing.T) {
	t.Run("defaults for invalid page and size", func(t *testing.T) {
		off, lim := paginationValues(0, 0)
		require.Equal(t, 0, off)
		require.Equal(t, 20, lim)
	})

	t.Run("caps page size at 100", func(t *testing.T) {
		off, lim := paginationValues(1, 500)
		require.Equal(t, 0, off)
		require.Equal(t, 100, lim)
	})

	t.Run("page 2 with size 10", func(t *testing.T) {
		off, lim := paginationValues(2, 10)
		require.Equal(t, 10, off)
		require.Equal(t, 10, lim)
	})
}

func TestTokenTTL(t *testing.T) {
	require.Equal(t, 24*time.Hour, TokenTTL(0))
	require.Equal(t, 24*time.Hour, TokenTTL(-1))
	require.Equal(t, 5*time.Hour, TokenTTL(5))
}
