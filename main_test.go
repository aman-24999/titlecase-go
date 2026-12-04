package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTitlecaseCoreRules(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{"empty", "", ""},
		{"basic small words", "the lord of the rings", "The Lord of the Rings"},
		{"small word at end", "what is this for", "What Is This For"},
		{"subphrase colon", "title: a guide to go", "Title: A Guide to Go"},
		{"mac and mc", "mrs. mcclelland and mcdonald", "Mrs. McClelland and McDonald"},
		{"apostrophe prefix", "l'enfant and o'malley", "l'Enfant and O'Malley"},
		{"inline period and camelcase", "iPhone and example.com", "iPhone and example.com"},
		{"hyphenated and slash", "step-by-step up/down", "Step-by-Step Up/Down"},
		{"all caps normalization", "THE QUICK BROWN FOX", "The Quick Brown Fox"},
		{"all consonants acronym", "AT THE BBC AND CNN", "At the BBC and CNN"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := Titlecase(tc.input, true)
			if got != tc.want {
				t.Fatalf("Titlecase(%q) = %q, want %q", tc.input, got, tc.want)
			}
		})
	}
}

func TestTitlecaseReferenceDataset(t *testing.T) {
	inBytes, err := os.ReadFile(filepath.Join("testdata", "inputs.txt"))
	if err != nil {
		t.Fatalf("failed to read testdata/inputs.txt: %v", err)
	}
	expBytes, err := os.ReadFile(filepath.Join("testdata", "expected.txt"))
	if err != nil {
		t.Fatalf("failed to read testdata/expected.txt: %v", err)
	}

	inputs := strings.Split(strings.TrimSuffix(strings.ReplaceAll(string(inBytes), "\r\n", "\n"), "\n"), "\n")
	expected := strings.Split(strings.TrimSuffix(strings.ReplaceAll(string(expBytes), "\r\n", "\n"), "\n"), "\n")

	if len(inputs) != len(expected) {
		t.Fatalf("dataset length mismatch: %d inputs vs %d expected", len(inputs), len(expected))
	}
	if len(inputs) == 0 {
		t.Fatal("dataset is empty")
	}

	failures := 0
	for i := range inputs {
		got := Titlecase(inputs[i], true)
		if got != expected[i] {
			if failures < 10 {
				t.Errorf("line %d: input=%q got=%q want=%q", i+1, inputs[i], got, expected[i])
			}
			failures++
		}
	}
	if failures > 0 {
		t.Fatalf("%d/%d cases failed", failures, len(inputs))
	}
}
