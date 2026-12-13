package vers

import "testing"

func TestParseConstraint(t *testing.T) {
	tests := []struct {
		input    string
		operator string
		version  string
		wantErr  bool
	}{
		{">=1.0.0", ">=", "1.0.0", false},
		{"<=2.0.0", "<=", "2.0.0", false},
		{">1.0.0", ">", "1.0.0", false},
		{"<2.0.0", "<", "2.0.0", false},
		{"=1.0.0", "=", "1.0.0", false},
		{"!=1.5.0", "!=", "1.5.0", false},
		{"1.0.0", "=", "1.0.0", false}, // No operator defaults to =
		{"1.0%2Bmeta", "=", "1.0+meta", false},
		{"", "", "", true},
		{">=", "", "", true}, // Missing version
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			c, err := ParseConstraint(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("ParseConstraint(%q) error = %v, wantErr %v", tt.input, err, tt.wantErr)
				return
			}
			if err != nil {
				return
			}
			if c.Operator != tt.operator {
				t.Errorf("Operator = %q, want %q", c.Operator, tt.operator)
			}
			if c.Version != tt.version {
				t.Errorf("Version = %q, want %q", c.Version, tt.version)
			}
		})
	}
}

func TestConstraintSatisfies(t *testing.T) {
	tests := []struct {
		constraint string
		version    string
		want       bool
	}{
		{">=1.0.0", "1.0.0", true},
		{">=1.0.0", "1.5.0", true},
		{">=1.0.0", "0.9.0", false},
		{">1.0.0", "1.0.0", false},
		{">1.0.0", "1.0.1", true},
		{"<=2.0.0", "2.0.0", true},
		{"<=2.0.0", "1.5.0", true},
		{"<=2.0.0", "2.0.1", false},
		{"<2.0.0", "2.0.0", false},
		{"<2.0.0", "1.9.9", true},
		{"=1.0.0", "1.0.0", true},
		{"=1.0.0", "1.0.1", false},
		{"!=1.5.0", "1.5.0", false},
		{"!=1.5.0", "1.4.0", true},
	}

	for _, tt := range tests {
		t.Run(tt.constraint+"_"+tt.version, func(t *testing.T) {
			c, err := ParseConstraint(tt.constraint)
			if err != nil {
				t.Fatalf("ParseConstraint(%q) error = %v", tt.constraint, err)
			}
			got := c.Satisfies(tt.version)
			if got != tt.want {
				t.Errorf("Satisfies(%q) = %v, want %v", tt.version, got, tt.want)
			}
		})
	}
}

func TestConstraintString(t *testing.T) {
	c, _ := ParseConstraint(">=1.0.0")
	if c.String() != ">=1.0.0" {
		t.Errorf("String() = %q, want %q", c.String(), ">=1.0.0")
	}
}

func TestParseConstraintWithSchemeVPrefix(t *testing.T) {
	tests := []struct {
		scheme  string
		input   string
		version string
	}{
		// The scheme compares v1.2.3 equal to 1.2.3, so the prefix is dropped.
		{"", "<v1.2.3", "1.2.3"},
		{"generic", "<v1.2.3", "1.2.3"},
		{"npm", "<v1.2.3", "1.2.3"},
		{"semver", "<v1.2.3", "1.2.3"},
		{"cargo", "<v1.2.3", "1.2.3"},
		{"hex", "<v1.2.3", "1.2.3"},
		{"pub", "<v1.2.3", "1.2.3"},
		{"composer", "<v1.2.3", "1.2.3"},
		{"pypi", "<v1.2.3", "1.2.3"},
		{"pypi", "<V1.2.3", "1.2.3"},
		{"pypi", "v1.2.3", "1.2.3"},

		// The scheme orders on the prefix, so it is kept.
		{"rpm", "<v1.11.1-8.oe1", "v1.11.1-8.oe1"},
		{"rpm", "v.1.4.2~0-1.1", "v.1.4.2~0-1.1"},
		{"rpm", "V1.2.3", "V1.2.3"},
		{"apk", "<v1.2.3", "v1.2.3"},
		{"alpm", "<v1.2.3", "v1.2.3"},
		{"gem", "<v1.2.3", "v1.2.3"},
		{"maven", "<v1.2.3", "v1.2.3"},
		{"nuget", "<v1.2.3", "v1.2.3"},
		{"deb", "<v1.2.3", "v1.2.3"},
		{"conan", "<v1.2.3", "v1.2.3"},
		{"gentoo", "<v1.2.3", "v1.2.3"},
		{"intdot", "<v1.2.3", "v1.2.3"},
		{"lexicographic", "<v1.2.3", "v1.2.3"},
		{"go", "<v1.2.3", "v1.2.3"},
		{"golang", "v1.2.3", "v1.2.3"},

		// Semver-like schemes ignore only a lowercase v on a valid version.
		{"npm", "<V1.2.3", "V1.2.3"},
		{"openssl", "<v1.1.1w", "v1.1.1w"},
		{"openssl", "<v1.2.3", "1.2.3"},
		{"composer", "v1.x-dev", "1.x-dev"},
		{"composer", "v1.2.x-dev", "1.2.x-dev"},
		{"composer", "V1.x-dev", "1.x-dev"},
	}

	for _, tt := range tests {
		t.Run(tt.scheme+"/"+tt.input, func(t *testing.T) {
			c, err := ParseConstraintWithScheme(tt.input, tt.scheme)
			if err != nil {
				t.Fatalf("ParseConstraintWithScheme(%q, %q) error = %v", tt.input, tt.scheme, err)
			}
			if c.Version != tt.version {
				t.Errorf("Version = %q, want %q", c.Version, tt.version)
			}
		})
	}
}
