package main

import "testing"

func TestProcessText(t *testing.T) {
    tests := []struct {
        in   string
        want string
    }{
        {"hello       world", "hello world"},
        {"", ""},
    }
    for _, tt := range tests {
        got := processText(tt.in)
        if got != tt.want {
            t.Errorf("entrée %q : obtenu %q, attendu %q", tt.in, got, tt.want)
        }
    }
}

func TestCapitalize(t *testing.T) {
	if got := capitalize("bRIDGE"); got != "Bridge" {
		t.Errorf("obtenu %q, attendu Bridge", got)
	}
}

func TestConvert(t *testing.T) {
	if got := convertBase("1E", 16); got != "30" {
		t.Errorf("obtenu %q, attendu 30", got)
	}
	if got := convertBase("10", 2); got != "2" {
    t.Errorf("obtenu %q, attendu 2", got)
	}
	if got := convertBase("zz", 16); got != "zz" {
    t.Errorf("obtenu %q, attendu zz", got)
	}
}