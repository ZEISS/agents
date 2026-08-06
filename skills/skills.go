package skills

import (
	"fmt"
	"io"
	"io/fs"
	"path/filepath"
	"strings"

	"go.yaml.in/yaml/v2"
)

const (
	defaultSkillsRootPath   = "skills"
	skillFileName           = "SKILL.md"
	yamlFrontmatterDelim    = "---"
	yamlFrontmatterSections = 3
	toolNameRead            = "read"
	toolNameWrite           = "write"
	toolNameEdit            = "edit"
	toolNameBash            = "bash"
)

var (
	// ErrMissingYAMLFrontmatter is returned when the yaml frontmatter is missing.
	ErrMissingYAMLFrontmatter = fmt.Errorf("agents: missing yaml frontmatter")
	// ErrInvalidSkillFormat is returned when the skill format is invalid.
	ErrInvalidSkillFormat = fmt.Errorf("agents: invalid skill format")
)

// Skill represents a skill parsed from a SKILL.md file.
type Skill struct {
	// RootPath is the root path of the skill.
	RootPath string `yaml:"-"`
	// Name is the name of the skill.
	Name string `yaml:"name"`
	// Description is the description of the skill.
	Description string `yaml:"description"`
	// License is the license of the skill.
	License string `yaml:"license,omitempty"`
	// Compatibility is the compatibility of the skill.
	Compatibility string `yaml:"compatibility,omitempty"`
	// Metadata is the metadata of the skill.
	Metadata map[string]any `yaml:"metadata,omitempty"`
	// AllowedTools is the allowed tools of the skill.
	AllowedTools string `yaml:"allowed-tools,omitempty"`
	// Body is the body of the skill.
	Body string `yaml:"-"`
}

// Parser respresents a parser that can parse SKILL.md files.
type Parser interface {
	// Parse parses a SKILL.md file and returns a Skill.
	Parse(r io.Reader) (*Skill, error)
}

var _ Parser = (*ParserImpl)(nil)

// ParserImpl is an implementation of the Parser interface.
type ParserImpl struct{}

// NewParser returns a new Parser.
func NewParser() *ParserImpl {
	return &ParserImpl{}
}

// Parse parses a skill definition from an io.Reader.
func (p *ParserImpl) Parse(r io.Reader) (*Skill, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}

	content := string(data)

	content = strings.TrimSpace(content)
	if !strings.HasPrefix(content, yamlFrontmatterDelim) {
		return nil, ErrMissingYAMLFrontmatter
	}

	parts := strings.SplitN(content, yamlFrontmatterDelim, yamlFrontmatterSections)
	if len(parts) < yamlFrontmatterSections {
		return nil, ErrInvalidSkillFormat
	}

	yamlPart := parts[1]
	body := strings.TrimSpace(parts[2])

	var skill Skill
	if unmarshalErr := yaml.Unmarshal([]byte(yamlPart), &skill); unmarshalErr != nil {
		return nil, unmarshalErr
	}

	skill.Body = body

	return &skill, nil
}

// LoadSkills loads a skill by seeking skills files in the given path.
func LoadSkills(path string) ([]*Skill, error) {
	skills := make([]*Skill, 0)
	parser := NewParser()

	err := filepath.WalkDir(path, func(path string, d fs.DirEntry, err error) error {
		if d.IsDir() {
			return nil
		}

		if !strings.Contains(d.Name(), skillFileName) {
			return nil
		}

		skill, errr := parser.Parse(strings.NewReader(d.Name()))
		if errr != nil {
			return errr
		}
		skills = append(skills, skill)

		return nil
	})

	return skills, err
}
