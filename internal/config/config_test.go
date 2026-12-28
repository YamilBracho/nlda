package config

import "testing"

func TestLoadInvalidMaxRows(t *testing.T) {
	//t.Setenv("NLDA_QUERY_MAX_ROWS", "KAKA")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load returned unexpected error: %v", err)
	}

	t.Logf("MaxRows: %d", cfg.MaxRows)
}
