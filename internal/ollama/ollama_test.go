package ollama

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

const (
	programmingLanguageAnswer = "A programming language"
	goQuestion                = "What is Go?"
)

func TestParseFlashcards(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected []map[string]string
	}{
		{
			name:  "single Q&A",
			input: "Q: " + goQuestion + "\nA: " + programmingLanguageAnswer,
			expected: []map[string]string{
				{questionField: goQuestion, answerField: programmingLanguageAnswer},
			},
		},
		{
			name:  "multiple Q&A",
			input: "Q: " + goQuestion + "\nA: " + programmingLanguageAnswer + "\nQ: What is Python?\nA: Another language",
			expected: []map[string]string{
				{questionField: goQuestion, answerField: programmingLanguageAnswer},
				{questionField: "What is Python?", answerField: "Another language"},
			},
		},
		{
			name:  "orphan and repeated answers",
			input: "A: orphan\nQ: First?\nA: One\nA: stray\nQ: Second?\nA: Two",
			expected: []map[string]string{
				{questionField: "First?", answerField: "One"},
				{questionField: "Second?", answerField: "Two"},
			},
		},
		{
			name:     "no Q&A",
			input:    "Some text",
			expected: []map[string]string{},
		},
		{
			name:     "incomplete Q",
			input:    "Q: " + goQuestion,
			expected: []map[string]string{},
		},
		{
			name:  "with extra spaces",
			input: "Q:  " + goQuestion + "  \nA:  " + programmingLanguageAnswer + "  ",
			expected: []map[string]string{
				{questionField: goQuestion, answerField: programmingLanguageAnswer},
			},
		},
		{
			name:  "multiple Q without A",
			input: "Q: Question 1\nQ: Question 2\nA: Answer 2",
			expected: []map[string]string{
				{questionField: "Question 2", answerField: "Answer 2"},
			},
		},
		{
			name:  "empty lines",
			input: "Q: " + goQuestion + "\n\n\nA: A language\n\n",
			expected: []map[string]string{
				{questionField: goQuestion, answerField: "A language"},
			},
		},
		{
			name:  "lines too short",
			input: "Q:\nA:\nQ: Q\nA: A",
			expected: []map[string]string{
				{questionField: "Q", answerField: "A"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := ParseFlashcards(tt.input)
			if err != nil {
				t.Errorf("ParseFlashcards() error = %v", err)
				return
			}
			if len(result) != len(tt.expected) {
				t.Errorf("ParseFlashcards() len = %d, expected %d", len(result), len(tt.expected))
				return
			}
			for i, qa := range result {
				if qa["question"] != tt.expected[i]["question"] || qa["answer"] != tt.expected[i]["answer"] {
					t.Errorf("ParseFlashcards() = %v, expected %v", qa, tt.expected[i])
				}
			}
		})
	}
}

func TestGenerateQA(t *testing.T) {
	const (
		model  = "study-model:stable"
		prompt = "Use these notes exactly:\n# Orbital periods"
		path   = "/api/generate"
	)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != path {
			t.Errorf("request = %s %s; want POST %s", r.Method, r.URL.Path, path)
		}
		if contentType := r.Header.Get("Content-Type"); contentType != "application/json" {
			t.Errorf("Content-Type = %q; want application/json", contentType)
		}
		var req OllamaRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Errorf("decode JSON request: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if req.Model != model || req.Prompt != prompt {
			t.Errorf("request = %+v; want model %q and prompt %q", req, model, prompt)
		}

		w.Header().Set("Content-Type", "application/x-ndjson")
		encoder := json.NewEncoder(w)
		chunks := []map[string]any{
			{responseField: "Q: " + goQuestion + "\nA: ", doneField: false},
			{responseField: programmingLanguageAnswer, doneField: false},
			{responseField: "\nQ: What is Python?\nA: ", doneField: false},
			{responseField: "Another language", doneField: true},
			{responseField: "\nQ: Unexpected extra card?\nA: Discard this", doneField: false},
		}
		for i, chunk := range chunks {
			if err := encoder.Encode(chunk); err != nil {
				t.Errorf("encode chunk: %v", err)
				return
			}
			// Buffer the completion and surplus records together so the
			// client receives both and must honor done, not just EOF.
			if i < len(chunks)-2 {
				w.(http.Flusher).Flush()
			}
		}
	}))
	defer server.Close()

	got, err := GenerateQA(context.Background(), model, server.URL+path, prompt)
	if err != nil {
		t.Fatal(err)
	}
	want := "Q: " + goQuestion + "\nA: " + programmingLanguageAnswer + "\nQ: What is Python?\nA: Another language"
	if got != want {
		t.Errorf("GenerateQA() = %q; want %q", got, want)
	}
}

func TestGenerateQAErrorCases(t *testing.T) {
	tests := []struct {
		name    string
		handler http.HandlerFunc
		wantErr bool
	}{
		{
			name: "server error",
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusInternalServerError)
			},
			wantErr: true,
		},
		{
			name: "invalid JSON response",
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write([]byte("invalid json"))
			},
			wantErr: false, // Should handle gracefully
		},
		{
			name: "empty response",
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write([]byte(""))
			},
			wantErr: false, // Should return empty string
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(tt.handler)
			defer server.Close()

			ctx := context.Background()
			result, err := GenerateQA(ctx, "test-model", server.URL, "test prompt")

			if (err != nil) != tt.wantErr {
				t.Errorf("GenerateQA() error = %v, wantErr %v", err, tt.wantErr)
			}
			if !tt.wantErr && result == "" && tt.name != "empty response" {
				t.Logf("GenerateQA() returned empty result for %s", tt.name)
			}
		})
	}
}

func TestGenerateQATimeout(t *testing.T) {
	release := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
		case <-release:
		}
	}))
	defer server.Close()
	defer close(release)

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	response, err := GenerateQA(ctx, "test-model", server.URL, "test prompt")
	if response != "" || !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("GenerateQA() = (%q, %v); want no response and a deadline error", response, err)
	}
}

func TestGenerateQAInvalidURL(t *testing.T) {
	ctx := context.Background()
	_, err := GenerateQA(ctx, "test-model", "http://%", "test prompt")
	if err == nil || !strings.Contains(err.Error(), "failed to create request") {
		t.Fatalf("GenerateQA() error = %v; want a request creation error", err)
	}
}
