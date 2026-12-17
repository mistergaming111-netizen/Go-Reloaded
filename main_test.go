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
