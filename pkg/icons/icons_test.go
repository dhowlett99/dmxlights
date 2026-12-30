package icons

import (
	"strings"
	"testing"
)

func assertValidSVGResource(t *testing.T, lookupName string) {
	t.Helper()
	res := GetFixtureIcon(lookupName)
	if res == nil {
		t.Fatalf("GetFixtureIcon(%q) returned nil, want non-nil SVG resource", lookupName)
	}
	if !strings.HasSuffix(res.Name(), ".svg") {
		t.Errorf("GetFixtureIcon(%q).Name() = %q, want .svg suffix", lookupName, res.Name())
	}
	content := string(res.Content())
	if !strings.Contains(content, "<svg") || !strings.Contains(content, "</svg>") {
		t.Errorf("GetFixtureIcon(%q) content is not valid SVG: %q", lookupName, content)
	}
}

func TestGetFixtureIcon_ScannerPatterns(t *testing.T) {
	for _, name := range ScannerPatternIconNames {
		assertValidSVGResource(t, name)
	}

	// Also verify lowercase internal pattern Names resolve properly.
	for _, internalName := range []string{"circle", "leftright", "updown", "zigzag", "sweep", "figure8", "stop"} {
		assertValidSVGResource(t, internalName)
	}
}

func TestGetFixtureIcon_RGBPatterns(t *testing.T) {
	for _, name := range RGBPatternIconNames {
		assertValidSVGResource(t, name)
	}

	// Also verify lowercase internal pattern Names and spaced Labels resolve properly.
	aliases := []string{
		"Chase",
		"Flash",
		"RGB Chase",
		"Pairs",
		"Inward",
		"Color Chase",
		"Multi Color",
		"VU Meter",
	}
	for _, alias := range aliases {
		assertValidSVGResource(t, alias)
	}
}

func TestGetFixtureIcon_FixturesAndEmpty(t *testing.T) {
	if got := GetFixtureIcon(""); got != nil {
		t.Errorf("GetFixtureIcon(\"\") = %v, want nil", got)
	}
	if got := GetFixtureIcon("None"); got != nil {
		t.Errorf("GetFixtureIcon(\"None\") = %v, want nil", got)
	}

	for _, name := range FixtureIconNames {
		if name == "None" {
			continue
		}
		assertValidSVGResource(t, name)
	}
}

func TestGetGoboIcon(t *testing.T) {
	if got := GetGoboIcon("None"); got != nil {
		t.Errorf("GetGoboIcon(\"None\") = %v, want nil", got)
	}

	for _, name := range GoboIconNames {
		if name == "None" {
			continue
		}
		res := GetGoboIcon(name)
		if res == nil {
			t.Fatalf("GetGoboIcon(%q) returned nil", name)
		}
		if !strings.Contains(string(res.Content()), "<svg") {
			t.Errorf("GetGoboIcon(%q) content missing <svg tag", name)
		}
	}
}
