package skills_test

import (
	"strings"
	"testing"

	"github.com/zeiss/agents/skills"

	"github.com/stretchr/testify/require"
)

func TestParserSkill(t *testing.T) {
	tests := []struct {
		name        string
		description string
		markdown    string
		expected    *skills.Skill
		wantErr     bool
		expectedErr error
	}{
		{
			name:        "test skill",
			description: "test skill description",
			markdown: `
---
name: pdf-processing
description: Extract text and tables from PDF files, fill forms, merge documents.
license: Apache-2.0
compatibility: Linux, macOS
metadata:
  author: example-org
  version: "1.0"
allowed-tools: pdftk pdftotext
---
BODY`,
			expected: &skills.Skill{
				Name:          "pdf-processing",
				Description:   "Extract text and tables from PDF files, fill forms, merge documents.",
				License:       "Apache-2.0",
				Compatibility: "Linux, macOS",
				Metadata: map[string]any{
					"author":  "example-org",
					"version": "1.0",
				},
				AllowedTools: "pdftk pdftotext",
				Body:         "BODY",
			},
			wantErr:     false,
			expectedErr: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := skills.NewParser()
			s, err := p.Parse(strings.NewReader(tt.markdown))

			if tt.wantErr {
				require.Error(t, err)
				return
			}

			require.NoError(t, err)
			require.Equal(t, tt.expected, s)
		})
	}
}
