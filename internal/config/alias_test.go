package config

import "testing"

func TestIsValidAliasName(t *testing.T) {
	tests := []struct {
		name string
		want bool
	}{
		{name: "g", want: true},
		{name: "_reload", want: true},
		{name: "g1", want: true},
		{name: "", want: false},
		{name: "1g", want: false},
		{name: "git status", want: false},
		{name: "x;rm", want: false},
		{name: "$(touch hacked)", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsValidAliasName(tt.name); got != tt.want {
				t.Fatalf("IsValidAliasName(%q) = %v, want %v", tt.name, got, tt.want)
			}
		})
	}
}
