package nl2sql

import (
	"strings"
	"testing"
)

func TestNewNorthwindBusinessGlossary(t *testing.T) {
	glossary := NewNorthwindBusinessGlossary()

	if glossary == nil {
		t.Fatal("expected glossary, got nil")
	}

	content := glossary.Build()

	requiredTerms := []string{
		"REVENUE",
		"PROFIT",
		"GROSS PROFIT",
		"DISCOUNT",
		"UnitPrice represents the selling price, not product cost.",
		"Never substitute revenue or discounted revenue for profit.",
		"If product cost is unavailable in the schema, profit cannot be calculated.",
	}

	for _, term := range requiredTerms {
		if !strings.Contains(content, term) {
			t.Errorf("glossary does not contain expected term: %s", term)
		}
	}
}

func TestBusinessGlossary_BuildNil(t *testing.T) {
	var glossary *BusinessGlossary

	if result := glossary.Build(); result != "" {
		t.Errorf("expected empty string, got %q", result)
	}
}

func TestBusinessGlossary_BuildEmpty(t *testing.T) {
	glossary := &BusinessGlossary{}

	if result := glossary.Build(); result != "" {
		t.Errorf("expected empty string, got %q", result)
	}
}
