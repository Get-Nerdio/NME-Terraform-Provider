package provider

import "testing"

func TestSamePtr(t *testing.T) {
	one := 1
	anotherOne := 1
	two := 2

	if !samePtr[int](nil, nil) {
		t.Fatalf("expected nil pointers to compare equal")
	}
	if samePtr(nil, &one) {
		t.Fatalf("expected nil and non-nil pointers to compare different")
	}
	if !samePtr(&one, &anotherOne) {
		t.Fatalf("expected equal pointed values to compare equal")
	}
	if samePtr(&one, &two) {
		t.Fatalf("expected different pointed values to compare different")
	}
}

func TestSameDesiredPtr(t *testing.T) {
	current := "current"
	matching := "current"
	different := "different"

	if !sameDesiredPtr(&current, nil) {
		t.Fatalf("expected nil desired pointer to be treated as unmanaged")
	}
	if sameDesiredPtr[string](nil, &matching) {
		t.Fatalf("expected nil current and non-nil desired pointers to compare different")
	}
	if !sameDesiredPtr(&current, &matching) {
		t.Fatalf("expected matching desired pointer to compare equal")
	}
	if sameDesiredPtr(&current, &different) {
		t.Fatalf("expected different desired pointer to compare different")
	}
}

func TestSameDesiredSlice(t *testing.T) {
	current := []string{"a", "b"}
	matching := []string{"a", "b"}
	different := []string{"b", "a"}
	empty := []string{}

	if !sameDesiredSlice(current, nil) {
		t.Fatalf("expected nil desired slice to be treated as unmanaged")
	}
	if sameDesiredSlice[string](nil, matching) {
		t.Fatalf("expected nil current and non-nil desired slices to compare different")
	}
	if !sameDesiredSlice(current, matching) {
		t.Fatalf("expected matching desired slice to compare equal")
	}
	if sameDesiredSlice(current, different) {
		t.Fatalf("expected different desired slice to compare different")
	}
	if sameDesiredSlice(nil, empty) {
		t.Fatalf("expected empty desired slice to be managed and compare different from nil current")
	}
	if !sameDesiredSlice(empty, empty) {
		t.Fatalf("expected matching empty slices to compare equal")
	}
}
