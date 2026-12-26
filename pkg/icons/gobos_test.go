package icons

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"
)

type testFixturesFile struct {
	Fixtures []struct {
		ID       int    `yaml:"id"`
		Name     string `yaml:"name"`
		Label    string `yaml:"label"`
		Type     string `yaml:"type"`
		Channels []struct {
			Number   int    `yaml:"number"`
			Name     string `yaml:"name"`
			Settings []struct {
				Number int    `yaml:"number"`
				Name   string `yaml:"name"`
				Value  string `yaml:"value"`
				Gobo   string `yaml:"gobo"`
			} `yaml:"settings"`
		} `yaml:"channels"`
	} `yaml:"fixtures"`
}

func TestGoboIconNamesResolve(t *testing.T) {
	if len(GoboIconNames) == 0 {
		t.Fatal("GoboIconNames is empty")
	}

	seen := make(map[string]bool, len(GoboIconNames))
	for _, name := range GoboIconNames {
		if seen[name] {
			t.Errorf("duplicate entry in GoboIconNames: %q", name)
		}
		seen[name] = true

		if name == "None" {
			if got := GetGoboIcon(name); got != nil {
				t.Errorf("GetGoboIcon(%q) = %v, want nil", name, got)
			}
			continue
		}

		res := GetGoboIcon(name)
		if res == nil {
			t.Errorf("GetGoboIcon(%q) returned nil", name)
			continue
		}
		if len(res.Content()) == 0 {
			t.Errorf("GetGoboIcon(%q) has empty SVG content", name)
		}
		if !strings.Contains(string(res.Content()), "<svg") {
			t.Errorf("GetGoboIcon(%q) content does not look like SVG", name)
		}
	}
}

func TestComscanGobosAndDMXLookup(t *testing.T) {
	if len(ComscanGobos) != 9 {
		t.Fatalf("len(ComscanGobos) = %d, want 9", len(ComscanGobos))
	}

	for _, g := range ComscanGobos {
		if g.Resource == nil {
			t.Errorf("ComscanGobo %q has nil Resource", g.Name)
		}
		if got := GetGoboIcon(g.Name); got != g.Resource {
			t.Errorf("GetGoboIcon(%q) != ComscanGobo.Resource", g.Name)
		}
		for dmx := int(g.DMXStart); dmx <= int(g.DMXEnd); dmx++ {
			if got := GoboResourceForDMX(uint8(dmx)); got != g.Resource {
				t.Errorf("GoboResourceForDMX(%d) = %v, want %v (%s)", dmx, got, g.Resource, g.Name)
			}
		}
	}
}

func TestFixturesYAMLGobosResolve(t *testing.T) {
	candidates := []string{
		filepath.Join("..", "..", "fixtures.yaml"),
		"fixtures.yaml",
	}

	var raw []byte
	var err error
	for _, p := range candidates {
		raw, err = os.ReadFile(p)
		if err == nil {
			break
		}
	}
	if err != nil {
		t.Skipf("fixtures.yaml not found at %v: %v", candidates, err)
	}

	var parsed testFixturesFile
	if err := yaml.Unmarshal(raw, &parsed); err != nil {
		t.Fatalf("failed to unmarshal fixtures.yaml: %v", err)
	}
	if len(parsed.Fixtures) == 0 {
		t.Fatal("fixtures.yaml contains 0 fixtures")
	}

	goboFixtures := 0
	goboSettings := 0

	for _, f := range parsed.Fixtures {
		hasGobo := false
		for chIdx, ch := range f.Channels {
			if ch.Number != chIdx+1 {
				t.Errorf("fixture %d (%s) channel %d (%s) has number %d, want %d",
					f.ID, f.Name, chIdx+1, ch.Name, ch.Number, chIdx+1)
			}
			if !strings.Contains(strings.ToLower(ch.Name), "gobo") || len(ch.Settings) == 0 {
				continue
			}

			hasGobo = true
			for sIdx, s := range ch.Settings {
				goboSettings++
				if s.Number != sIdx+1 {
					t.Errorf("fixture %d (%s) gobo setting %d (%s) has number %d, want %d",
						f.ID, f.Name, sIdx+1, s.Name, s.Number, sIdx+1)
				}

				key := s.Gobo
				if key == "" {
					key = s.Name
				}
				if res := GetGoboIcon(key); res == nil {
					t.Errorf("fixture %d (%s) setting %q (gobo=%q) does not resolve in GetGoboIcon",
						f.ID, f.Name, s.Name, s.Gobo)
				}
			}
		}
		if hasGobo {
			goboFixtures++
		}
	}

	t.Logf("verified %d fixtures (%d gobo-equipped fixtures, %d gobo settings)",
		len(parsed.Fixtures), goboFixtures, goboSettings)
}
