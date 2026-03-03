package tests

import (
	"testing"
)

func TestAddition(t *testing.T) {
	result := 1 + 1
	expected := 2
	if result != expected {
		t.Errorf("Expected %d, but got %d", expected, result)
	}
}

func TestSimpleSample(t *testing.T) {
	t.Log("This is a sample test that always passes.")
}
