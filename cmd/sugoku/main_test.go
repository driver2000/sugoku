package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPickTheme(t *testing.T) {
	got, err := pickTheme("catppuccin_latte")
	require.NoError(t, err)
	require.Equal(t, "catppuccin_latte", got.ID)

	auto, err := pickTheme("")
	assert.NoError(t, err)
	assert.Nil(t, auto)

	_, err = pickTheme("nope")
	assert.Error(t, err)
}

func TestCatppuccin(t *testing.T) {
	assert.Equal(t, "catppuccin_mocha", catppuccin(true).ID)
	assert.Equal(t, "catppuccin_latte", catppuccin(false).ID)
}
