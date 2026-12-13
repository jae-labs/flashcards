package components

import (
	"strings"
	"testing"
)

const successText = "Success"

func TestStatusMessageRendersCurrentMessage(t *testing.T) {
	tests := []struct {
		name     string
		error    string
		success  string
		contains string
	}{
		{
			name:     "error message",
			error:    "Something went wrong",
			success:  "",
			contains: "✗ Something went wrong",
		},
		{
			name:     "success message",
			error:    "",
			success:  "Operation successful",
			contains: "✓ Operation successful",
		},
		{
			name:     "error takes precedence",
			error:    "Error occurred",
			success:  successText,
			contains: "✗ Error occurred",
		},
		{
			name:     "empty message",
			error:    "",
			success:  "",
			contains: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &StatusMessage{
				Error:   tt.error,
				Success: tt.success,
			}
			result := s.Render()

			if tt.contains == "" {
				if result != "" {
					t.Errorf("Render() = %q, want empty string", result)
				}
			} else {
				if !strings.Contains(result, tt.contains) {
					t.Errorf("Render() = %q, want it to contain %q", result, tt.contains)
				}
			}

			if tt.error != "" && tt.success != "" && strings.Contains(result, tt.success) {
				t.Errorf("Render() = %q, want no success message while an error is displayed", result)
			}
		})
	}
}

func TestStatusMessageSetErrorReplacesSuccess(t *testing.T) {
	s := &StatusMessage{
		Error:   "",
		Success: "Previous success",
	}

	s.SetError("New error")

	if s.Error != "New error" {
		t.Errorf("SetError() error = %q, want %q", s.Error, "New error")
	}
	if s.Success != "" {
		t.Errorf("SetError() success = %q, want empty string", s.Success)
	}
}

func TestStatusMessageSetSuccessReplacesError(t *testing.T) {
	s := &StatusMessage{
		Error:   "Previous error",
		Success: "",
	}

	s.SetSuccess("New success")

	if s.Success != "New success" {
		t.Errorf("SetSuccess() success = %q, want %q", s.Success, "New success")
	}
	if s.Error != "" {
		t.Errorf("SetSuccess() error = %q, want empty string", s.Error)
	}
}

func TestStatusMessageClearsBothMessages(t *testing.T) {
	s := &StatusMessage{
		Error:   "Some error",
		Success: "Some success",
	}

	s.Clear()

	if s.Error != "" {
		t.Errorf("Clear() error = %q, want empty string", s.Error)
	}
	if s.Success != "" {
		t.Errorf("Clear() success = %q, want empty string", s.Success)
	}
}

func TestStatusMessageReportsWhetherSet(t *testing.T) {
	tests := []struct {
		name     string
		error    string
		success  string
		expected bool
	}{
		{
			name:     "has error",
			error:    "Error",
			success:  "",
			expected: true,
		},
		{
			name:     "has success",
			error:    "",
			success:  successText,
			expected: true,
		},
		{
			name:     "has both",
			error:    "Error",
			success:  successText,
			expected: true,
		},
		{
			name:     "has neither",
			error:    "",
			success:  "",
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &StatusMessage{
				Error:   tt.error,
				Success: tt.success,
			}
			result := s.HasMessage()
			if result != tt.expected {
				t.Errorf("HasMessage() = %v, want %v", result, tt.expected)
			}
		})
	}
}
