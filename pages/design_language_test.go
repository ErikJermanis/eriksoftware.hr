package pages

import (
	"os"
	"regexp"
	"testing"
)

// The design-language page must show the same colours the site uses.
func TestDesignColorsMatchStyles(t *testing.T) {
	css, err := os.ReadFile("../public/styles.css")
	if err != nil {
		t.Fatal(err)
	}
	root := regexp.MustCompile(`(?s):root\s*\{(.*?)\}`).FindSubmatch(css)
	if root == nil {
		t.Fatal(":root not found in styles.css")
	}
	found := map[string]string{}
	for _, m := range regexp.MustCompile(`--([a-z]+):\s*(#[0-9a-fA-F]{6});`).FindAllSubmatch(root[1], -1) {
		found[string(m[1])] = string(m[2])
	}
	if len(found) != len(designColors) {
		t.Errorf("styles.css has %d colour tokens, design page lists %d", len(found), len(designColors))
	}
	for _, c := range designColors {
		if found[c.Name] != c.Hex {
			t.Errorf("--%s: styles.css %q, design page %q", c.Name, found[c.Name], c.Hex)
		}
	}
	for _, c := range designColors {
		if !regexp.MustCompile(`--` + c.Name + `: ` + c.Hex + `;`).MatchString(designTokensCSS) {
			t.Errorf("designTokensCSS missing --%s", c.Name)
		}
		if !regexp.MustCompile(`#let ` + c.Name + ` +=\s*rgb\("` + c.Hex + `"\)`).MatchString(designTokensTypst) {
			t.Errorf("designTokensTypst missing %s", c.Name)
		}
	}
}

func TestContrastRatio(t *testing.T) {
	if r := contrastRatio("#000000", "#ffffff"); r < 20.99 || r > 21.01 {
		t.Errorf("black on white = %v, want 21", r)
	}
	for _, p := range designContrast {
		p.Ratio() // panics on an unknown token
	}
}
