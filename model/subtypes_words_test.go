package model_test

import (
	"testing"

	"mtg-engine/model"
)

// TestRule205_3m_ObjectsShareACreatureTypeByTheSubtypesThatAreCreatureTypes checks 205.3m: two objects share a creature type when a subtype of both is one.
func TestRule205_3m_ObjectsShareACreatureTypeByTheSubtypesThatAreCreatureTypes(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		a, b model.List[string]
		want bool
	}{
		{name: "one of several creature types", a: model.ListOf("Elf", "Warrior"), b: model.ListOf("Human", "Warrior"), want: true},
		{name: "no type in common", a: model.ListOf("Bear"), b: model.ListOf("Giant"), want: false},
		{name: "only an artifact type in common", a: model.ListOf("Vehicle"), b: model.ListOf("Vehicle"), want: false},
		{name: "no subtype", want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := model.ShareCreatureType(tt.a, tt.b); got != tt.want {
				t.Errorf("ShareCreatureType(%v, %v) = %t, want %t", tt.a, tt.b, got, tt.want)
			}
		})
	}
}
