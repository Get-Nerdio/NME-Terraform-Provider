package provider

import "reflect"

func samePtr[T comparable](a, b *T) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}

func sameDesiredPtr[T comparable](current, desired *T) bool {
	if desired == nil {
		return true
	}
	return current != nil && *current == *desired
}

func sameDesiredSlice[T comparable](current, desired []T) bool {
	if desired == nil {
		return true
	}
	return reflect.DeepEqual(current, desired)
}
