// Package backup receives, cleans, masks, versions and releases configuration files.
package backup

// DiffLine is one line of a hunk. Op is " ", "+" or "-".
type DiffLine struct {
	Op      string `json:"op"`
	OldLine *int   `json:"old_line"`
	NewLine *int   `json:"new_line"`
	Text    string `json:"text"`
}

// Hunk is a group of nearby changes with context.
type Hunk struct {
	Lines []DiffLine `json:"lines"`
}

// Diff compares two versions line by line, keeping the given number of context lines.
func Diff(_, _ []string, _ int) []Hunk { return nil }
