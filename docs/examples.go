package docs

import "slices"

// examples is every example, by category. Each example with a File is a template in
// examples/<File>.html, shown as the demo and printed as the code. sections() in sections.go puts
// them on pages.
func examples() []Example {
	return slices.Concat(basics(), foundations(), layout(), components(), pages(), effects())
}
