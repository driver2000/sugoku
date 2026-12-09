package main

import "testing"

func TestPickTheme(t *testing.T) {
	got, err := pickTheme("catppuccin_latte")
	if err != nil || got.ID != "catppuccin_latte" {
		t.Fatalf("pickTheme(latte) = %v, %v", got, err)
	}
	if _, err := pickTheme("nope"); err == nil {
		t.Error("unknown theme accepted")
	}
}
