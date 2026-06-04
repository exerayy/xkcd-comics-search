package words

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNorm(t *testing.T) {
	tests := []struct {
		name        string
		ctx         context.Context
		phrase      string
		expected    []string
		expectError bool
	}{
		{
			name:        "Context canceled",
			ctx:         canceledContext(),
			phrase:      "test phrase",
			expected:    nil,
			expectError: true,
		},
		{
			name:        "Empty phrase",
			ctx:         context.Background(),
			phrase:      "",
			expected:    []string{},
			expectError: false,
		},
		{
			name:        "Stop words removal",
			ctx:         context.Background(),
			phrase:      "the and for",
			expected:    []string{},
			expectError: false,
		},
		{
			name:        "Duplicate words after stemming",
			ctx:         context.Background(),
			phrase:      "testing tests tested",
			expected:    []string{"test"},
			expectError: false,
		},
		{
			name:        "Mixed case with stop words and duplicates",
			ctx:         context.Background(),
			phrase:      "The Testing Tests AND running",
			expected:    []string{"test", "run"},
			expectError: false,
		},
		{
			name:        "Only special characters",
			ctx:         context.Background(),
			phrase:      "!@#$%^&*()",
			expected:    []string{},
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := Norm(tt.ctx, tt.phrase)

			if tt.expectError {
				assert.Error(t, err)
				assert.Nil(t, result)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expected, result)
			}
		})
	}
}

func canceledContext() context.Context {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	return ctx
}
