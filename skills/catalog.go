package skills

// Catalog represents a catalog of skills.
type Catalog interface {
	// Load loads the catalog from the configured roots.
	Load() error
	// Skills returns the list of skills in the catalog.
	Skills() []*Skill
}

// CatalogImpl represents a catalog of skills.
type CatalogImpl struct {
	// Skills is the list of skills in the catalog.
	Skills []*Skill `yaml:"skills"`
	// Opts is the options for creating the catalog.
	Opts *CatalogImplOpts `yaml:"-"`
}

// CatalogOpt represents options for creating a Catalog.
type CatalogOpt func(*CatalogImplOpts)

// CatalogOpts is a slice of CatalogOpt functions.
type CatalogImplOpts struct {
	// Roots is the list of root directories to scan for skills.
	Roots []string
}

// DefaultCatalogOpts returns the default options for creating a Catalog.
func DefaultCatalogOpts() *CatalogImplOpts {
	return &CatalogImplOpts{}
}

// WithRoots returns a CatalogOpt that sets the roots of the catalog.
func WithRoots(roots ...string) CatalogOpt {
	return func(opts *CatalogImplOpts) {
		opts.Roots = roots
	}
}

// NewCatalog creates a new Catalog.
func NewCatalog(opts ...CatalogOpt) *CatalogImpl {
	options := DefaultCatalogOpts()

	for _, opt := range opts {
		opt(options)
	}

	catalog := new(CatalogImpl)
	catalog.Opts = options

	return catalog
}

// Load loads the catalog from the configured roots.
func (c *CatalogImpl) Load() error {
	for _, root := range c.Opts.Roots {
		skills, err := LoadSkills(root)
		if err != nil {
			return err
		}

		c.Skills = append(c.Skills, skills...)
	}

	return nil
}
