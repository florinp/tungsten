package main

import (
	"os"
	"testing"
)

func TestGenerateMatchesTheGoldenFile(t *testing.T) {
	src, err := os.ReadFile("testdata/input.go.txt")
	if err != nil {
		t.Fatal(err)
	}
	want, err := os.ReadFile("testdata/golden.ts")
	if err != nil {
		t.Fatal(err)
	}

	got, err := Generate(src)
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	if string(got) != string(want) {
		t.Errorf("Generate output differs from testdata/golden.ts:\n--- got ---\n%s", got)
	}
}

func TestTheCommittedWireTypesAreUpToDate(t *testing.T) {
	src, err := os.ReadFile("../../../wire/wire.go")
	if err != nil {
		t.Fatal(err)
	}
	want, err := os.ReadFile("../../../packages/core/src/wire.gen.ts")
	if err != nil {
		t.Fatalf("%v: run go generate ./wire", err)
	}

	got, err := Generate(src)
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	if string(got) != string(want) {
		t.Error("packages/core/src/wire.gen.ts is out of date: run go generate ./wire")
	}
}
