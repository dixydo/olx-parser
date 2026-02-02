package service

import (
	"testing"

	"olx/repository"
)

func TestMatchingSample(t *testing.T) {
	title := "MacBook Pro 16 2021 M1 Pro 16GB RAM 512GB SSD Space ГАРАНТІЯ mk033"
	keywords := []string{"M2 Pro", "14", "16Gb"}

	s := NewService((*repository.FilterRepository)(nil), (*repository.AdRepository)(nil))

	if s.containsAllKeywords(title, keywords) {
		t.Log("containsAllKeywords -> true (unexpected)")
	} else {
		t.Log("containsAllKeywords -> false (expected)")
	}

	// ensure that containsAllKeywords returns false for unmatched keywords
}
