package security

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

const helloWorld = "Hello World"

func TestValidateFilePath(t *testing.T) {
	// Create a temporary file for testing
	tempDir := t.TempDir()
	testFile := filepath.Join(tempDir, "test.md")
	err := os.WriteFile(testFile, []byte("# Test"), 0600)
	if err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	tests := []struct {
		name    string
		path    string
		wantErr bool
	}{
		{
			name:    "valid file",
			path:    testFile,
			wantErr: false,
		},
		{
			name:    "valid directory",
			path:    tempDir,
			wantErr: false,
		},
		{
			name:    "path traversal",
			path:    filepath.Join(tempDir, "..", "etc", "passwd"),
			wantErr: true,
		},
		{
			name:    "non-existent file",
			path:    filepath.Join(tempDir, "nonexistent.md"),
			wantErr: true,
		},
		{
			name:    "relative path with traversal",
			path:    "../test.md",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateFilePath(tt.path)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateFilePath() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidateFilePathSpecialCases(t *testing.T) {
	tempDir := t.TempDir()
	target := filepath.Join(tempDir, "target.md")
	link := filepath.Join(tempDir, "symlink")
	if err := os.WriteFile(target, []byte("# Test"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, link); err != nil {
		if runtime.GOOS == "windows" && errors.Is(err, os.ErrPermission) {
			t.Skipf("symlinks unavailable: %v", err)
		}
		t.Fatal(err)
	}
	if err := ValidateFilePath(link); err != nil {
		t.Fatalf("valid deck symlink rejected: %v", err)
	}
	if err := os.Remove(target); err != nil {
		t.Fatal(err)
	}
	if err := ValidateFilePath(link); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("dangling symlink error = %v, want os.ErrNotExist", err)
	}
}

func TestValidateURL(t *testing.T) {
	tests := []struct {
		name    string
		rawURL  string
		wantErr bool
	}{
		{
			name:    "valid localhost HTTP",
			rawURL:  "http://localhost:11434/api/generate",
			wantErr: false,
		},
		{
			name:    "valid 127.0.0.1 HTTP",
			rawURL:  "http://127.0.0.1:11434/api/generate",
			wantErr: false,
		},
		{
			name:    "valid localhost HTTPS",
			rawURL:  "https://localhost:11434/api/generate",
			wantErr: false,
		},
		{
			name:    "invalid scheme",
			rawURL:  "ftp://localhost:11434/api/generate",
			wantErr: true,
		},
		{
			name:    "external host",
			rawURL:  "http://example.com:11434/api/generate",
			wantErr: true,
		},
		{
			name:    "malformed URL",
			rawURL:  "not-a-url",
			wantErr: true,
		},
		{
			name:    "missing scheme",
			rawURL:  "localhost:11434/api/generate",
			wantErr: true,
		},
		{
			name:    "empty URL",
			rawURL:  "",
			wantErr: true,
		},
		{
			name:    "localhost without port",
			rawURL:  "http://localhost/api/generate",
			wantErr: false,
		},
		{
			name:    "127.0.0.1 without port",
			rawURL:  "http://127.0.0.1/api/generate",
			wantErr: false,
		},
		{
			name:    "non-loopback documentation address",
			rawURL:  "http://192.0.2.1:11434/api/generate",
			wantErr: true,
		},
		{
			name:    "localhost with subdomain",
			rawURL:  "http://sub.localhost:11434/api/generate",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateURL(tt.rawURL)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateURL() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestSanitizeInput(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "normal text",
			input:    helloWorld,
			expected: helloWorld,
		},
		{
			name:     "text with null bytes",
			input:    "Hello\x00World",
			expected: "HelloWorld",
		},
		{
			name:     "text with carriage return",
			input:    "Hello\rWorld",
			expected: helloWorld,
		},
		{
			name:     "text with newline",
			input:    "Hello\nWorld",
			expected: helloWorld,
		},
		{
			name:     "text with extra whitespace",
			input:    "  " + helloWorld + "  ",
			expected: helloWorld,
		},
		{
			name:     "mixed control characters",
			input:    "  Hello\x00\r\nWorld  ",
			expected: "Hello  World",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := SanitizeInput(tt.input)
			if result != tt.expected {
				t.Errorf("SanitizeInput() = %q, expected %q", result, tt.expected)
			}
		})
	}
}

func TestValidateURLReportsMalformedEndpoint(t *testing.T) {
	err := ValidateURL("http://localhost:port/api/generate")
	if err == nil || !strings.Contains(err.Error(), "invalid URL format:") {
		t.Fatalf("want an invalid URL format diagnostic for a nonnumeric port, got %v", err)
	}
}
