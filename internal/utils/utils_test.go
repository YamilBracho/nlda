package utils

import (
	"path/filepath"
	"testing"
)

func TestGetDbNameFromPath(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    string
		wantErr bool
	}{
		{
			name:    "sqlite file with extension",
			input:   filepath.FromSlash("/var/data/northwind.db"),
			want:    "northwind",
			wantErr: false,
		},
		{
			name:    "windows path with sqlite3 extension",
			input:   `C:\data\nlda\northwind.sqlite3`,
			want:    "northwind",
			wantErr: false,
		},
		{
			name:    "filename with multiple dots",
			input:   "/tmp/app.prod.v2.db",
			want:    "app.prod.v2",
			wantErr: false,
		},
		{
			name:    "filename without extension",
			input:   "/data/northwind",
			want:    "northwind",
			wantErr: false,
		},
		{
			name:    "relative filename only",
			input:   "northwind.sqlite",
			want:    "northwind",
			wantErr: false,
		},
		{
			name:    "empty path returns error",
			input:   "",
			want:    "",
			wantErr: true,
		},
		{
			name:    "root slash returns error",
			input:   "/",
			want:    "",
			wantErr: true,
		},
		{
			name:    "dotfile without stem returns error",
			input:   "/data/.db",
			want:    "",
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := GetDbNameFromPath(tc.input)

			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error for input %q, got nil (value %q)", tc.input, got)
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error for input %q: %v", tc.input, err)
			}

			if got != tc.want {
				t.Errorf("GetDbNameFromPath(%q) = %q, want %q", tc.input, got, tc.want)
			}
		})
	}
}

func TestContainsFold(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		input2   string
		expected bool
	}{
		{
			name:     "Coincidencia exacta",
			input:    "Test",
			input2:   "Test",
			expected: true,
		},
		{
			name:     "Diferencias de mayúsculas y minúsculas",
			input:    "Esta es una PRUEBA",
			input2:   "esta es una prueba",
			expected: true,
		},
		{
			name:     "Subcadena inexistente",
			input:    "Esta es una PRUEBA",
			input2:   "esta esuna prueba",
			expected: false,
		},
		{
			name:     "Subcadena vacia",
			input:    "Esta es una PRUEBA",
			input2:   "",
			expected: false,
		},
		{
			name:     "Texto Unicode",
			input:    "año: 2027",
			input2:   "AÑO: 2027",
			expected: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := ContainsFold(tc.input, tc.input2)
			if got != tc.expected {
				t.Fatalf("Error in %s: input=%s, input2=%s, expected=%t, got=%t",
					tc.name,
					tc.input,
					tc.input2,
					tc.expected,
					got,
				)
			}
		})
	}
}
