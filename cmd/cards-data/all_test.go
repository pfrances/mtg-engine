package main

import (
	"strings"
	"testing"
)

// TestConstructorNameIsTheCardsNameAsAGoName checks the name of the constructor of each of these cards of names.txt.
func TestConstructorNameIsTheCardsNameAsAGoName(t *testing.T) {
	t.Parallel()

	tests := []struct{ card, want string }{
		{"Sol Ring", "solRing"},
		{"Captain Janeway, Endgame", "captainJanewayEndgame"},
		{"K'Vort-Class Raider", "kvortClassRaider"},
		{"McCoy, Not a Bricklayer", "mccoyNotABricklayer"},
		{"U.S.S. Enterprise-C, Time-Tossed", "ussEnterpriseCTimeTossed"},
		{"I.K.S. Negh'Var, Imperial Flagship", "iksNeghVarImperialFlagship"},
		{"Võx, Child of the Collective", "voxChildOfTheCollective"},
		{"Everett K. Ross, Hapless Attaché", "everettKRossHaplessAttache"},
	}
	for _, tc := range tests {
		got, err := constructorName(tc.card)
		if err != nil {
			t.Errorf("constructorName(%q): %v", tc.card, err)
			continue
		}
		if got != tc.want {
			t.Errorf("constructorName(%q) = %q, want %q", tc.card, got, tc.want)
		}
	}
}

// TestAllCallsOneConstructorForEachName checks the generated All: the constructors in the order of the names, and no source for names it can't be written for.
func TestAllCallsOneConstructorForEachName(t *testing.T) {
	t.Parallel()

	src, err := renderAll([]string{"Sol Ring", "Abrade"})
	if err != nil {
		t.Fatalf("renderAll: %v", err)
	}
	if want := "return []*model.OracleCard{\n\t\tsolRing(),\n\t\tabrade(),\n\t}"; !strings.Contains(string(src), want) {
		t.Errorf("renderAll wrote\n%s\nwant it to contain\n%s", src, want)
	}
	for name, names := range map[string][]string{
		"two names of one constructor":                       {"S.S. Botany Bay", "SS Botany Bay"},
		"a letter with an accent the generator doesn't know": {"Lim-Dûl's Vault"},
		"a Go keyword": {"Return"},
	} {
		if _, err := renderAll(names); err == nil {
			t.Errorf("renderAll of %s: no error", name)
		}
	}
}
