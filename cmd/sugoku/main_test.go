package main

import "testing"

func TestPickTheme(t *testing.T) {
	got, err := pickTheme("catppuccin_latte")
	if err != nil || got.ID != "catppuccin_latte" {
		t.Fatalf("pickTheme(latte) = %v, %v", got, err)
	}
	if auto, err := pickTheme(""); auto != nil || err != nil {
		t.Errorf("pickTheme(\"\") = %v, %v, want nil, nil", auto, err)
	}
	if _, err := pickTheme("nope"); err == nil {
		t.Error("unknown theme accepted")
	}
}

func TestCatppuccin(t *testing.T) {
	if catppuccin(true).ID != "catppuccin_mocha" || catppuccin(false).ID != "catppuccin_latte" {
		t.Error("wrong variant for the terminal background")
	}
}
