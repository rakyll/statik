package main

import (
	"path/filepath"
	"testing"
)

func TestToSymbolSafe(t *testing.T) {
	testCase := [][]string{
		{"abc", "Abc"},
		{"_abc", "Abc"},
		{"3abc", "Abc"},
		{"abc3", "Abc3"},
		{"/abc", "Abc"},
		{"abc abc", "AbcAbc"},
	}
	for i, test := range testCase {
		got := toSymbolSafe(test[0])
		wont := test[1]
		if got != wont {
			t.Errorf("#%02d toSymbolSafe(%s) => %s != %s", i, test[0], got, wont)
		}
	}
}

func TestMatchExtensionlessFile(t *testing.T) {
	name := filepath.Join("testdata", "deep", "aa", "bb", "c")
	for _, tc := range []struct {
		patterns []string
		want     bool
	}{
		{[]string{*flagInclude}, false},
		{[]string{"*"}, true},
		{[]string{"*.txt", "c*"}, true},
	} {
		got, err := match(tc.patterns, name)
		if err != nil {
			t.Fatal(err)
		}
		if got != tc.want {
			t.Errorf("match(%q, %q) = %t, want %t", tc.patterns, name, got, tc.want)
		}
	}
}
