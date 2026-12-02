package editor

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/dhowlett99/dmxlights/pkg/fixture"
)

// TestReadFixtureConfigFromFile_Success tests the happy path with valid YAML.
func TestReadFixtureConfigFromFile_Success(t *testing.T) {
	// 1. Create a temporary directory and valid YAML file
	tempDir := t.TempDir()
	validFile := filepath.Join(tempDir, "valid_fixture.yaml")

	// Adjust this YAML content to match the actual fields of fixture.Fixture
	yamlContent := `
name: sample-fixture
enabled: true
`
	if err := os.WriteFile(validFile, []byte(yamlContent), 0644); err != nil {
		t.Fatalf("failed to write temp file: %v", err)
	}

	// 2. Execute the function
	got := ReadFixtureConfigFromFile(validFile)

	// 3. Assert the fields match your expected fixture.Fixture values
	// Example:
	// if got.Name != "sample-fixture" {
	// 	t.Errorf("expected Name 'sample-fixture', got '%s'", got.Name)
	// }
	_ = got // Remove this line once you add your field assertions above
}

// TestReadFixtureConfigFromFile_Failures tests error cases that trigger log.Fatalf.
func TestReadFixtureConfigFromFile_Failures(t *testing.T) {
	tempDir := t.TempDir()
	invalidYAMLFile := filepath.Join(tempDir, "invalid.yaml")
	if err := os.WriteFile(invalidYAMLFile, []byte(":::not_valid_yaml\n\t[unclosed"), 0644); err != nil {
		t.Fatalf("failed to write invalid yaml file: %v", err)
	}

	tests := []struct {
		name           string
		filePath       string
		expectedErrMsg string
	}{
		{
			name:           "File does not exist",
			filePath:       filepath.Join(tempDir, "non_existent.yaml"),
			expectedErrMsg: "error: reading config:",
		},
		{
			name:           "Invalid YAML syntax",
			filePath:       invalidYAMLFile,
			expectedErrMsg: "error:  reading fixture config:",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// If this environment variable is set, we are inside the subprocess
			if os.Getenv("BE_CRASHER") == "1" {
				ReadFixtureConfigFromFile(tc.filePath)
				return
			}

			// Re-run this specific subtest as a separate OS process
			cmd := exec.Command(os.Args[0], "-test.run=^TestReadFixtureConfigFromFile_Failures$/^"+strings.ReplaceAll(tc.name, " ", "_")+"$")
			cmd.Env = append(os.Environ(), "BE_CRASHER=1")

			// Capture stderr (where log.Fatalf writes) and run
			output, err := cmd.CombinedOutput()

			// Verify the process exited with a non-zero status code
			if e, ok := err.(*exec.ExitError); ok && !e.Success() {
				if !strings.Contains(string(output), tc.expectedErrMsg) {
					t.Errorf("expected log output to contain %q, got %q", tc.expectedErrMsg, string(output))
				}
				return
			}

			t.Fatalf("process ran with err %v, expected exit status 1", err)
		})
	}
}

// TestGetPresetNamePath verifies the constructed file path format.
func TestGetPresetNamePath(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "Standard fixture name",
			input:    "par_can_rgb",
			expected: "./fixturesLibrary/par_can_rgb.yaml",
		},
		{
			name:     "Empty string",
			input:    "",
			expected: "./fixturesLibrary/.yaml",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := GetPresetNamePath(tc.input)
			if got != tc.expected {
				t.Errorf("GetPresetNamePath(%q) = %q; want %q", tc.input, got, tc.expected)
			}
		})
	}
}

// TestWriteFixtureConfigToFile_Success tests writing a fixture and reading it back.
func TestWriteFixtureConfigToFile_Success(t *testing.T) {
	// Switch to an isolated temp directory so we don't touch the real ./fixturesLibrary
	tempDir := t.TempDir()
	t.Chdir(tempDir)

	// Create the expected subdirectory inside the temp dir
	if err := os.MkdirAll("fixturesLibrary", 0755); err != nil {
		t.Fatalf("failed to create temp fixturesLibrary dir: %v", err)
	}

	fileName := "test_moving_head"

	// Populate a sample fixture with non-empty slices so nil vs empty slice doesn't trip DeepEqual
	expectedFixture := fixture.Fixture{
		ID:          1,
		Name:        "Test Moving Head",
		Label:       "MH1",
		Number:      1,
		Description: "16-channel moving head spot",
		Type:        "moving-head",
		Group:       1,
		Address:     10,
		UseFixture:  "true",
		Channels: []fixture.Channel{
			{Number: 1, Name: "Pan"},
		},
		States: []fixture.State{
			{Name: "Open", Number: 1},
		},
		// Leave FixtureInfo unset if it has `yaml:"-"` on the struct
	}

	// Execute the write function
	WriteFixtureConfigToFile(expectedFixture, fileName)

	// Verify the file was created at the expected path
	expectedPath := filepath.Join(tempDir, "fixturesLibrary", fileName+".yaml")
	if _, err := os.Stat(expectedPath); os.IsNotExist(err) {
		t.Fatalf("expected file %s was not created", expectedPath)
	}

	// Round-trip check: read it back using ReadFixtureConfigFromFile and compare
	gotFixture := ReadFixtureConfigFromFile(expectedPath)
	if !reflect.DeepEqual(gotFixture, expectedFixture) {
		t.Errorf("written fixture mismatch:\ngot:  %+v\nwant: %+v", gotFixture, expectedFixture)
	}
}

// TestWriteFixtureConfigToFile_WriteFailure tests log.Fatalf when the target directory does not exist.
func TestWriteFixtureConfigToFile_WriteFailure(t *testing.T) {
	if os.Getenv("BE_CRASHER_WRITE") == "1" {
		// Switch to an empty temp dir WITHOUT creating ./fixturesLibrary so os.WriteFile fails
		t.Chdir(t.TempDir())
		WriteFixtureConfigToFile(fixture.Fixture{}, "failing_fixture")
		return
	}

	cmd := exec.Command(os.Args[0], "-test.run=^TestWriteFixtureConfigToFile_WriteFailure$")
	cmd.Env = append(os.Environ(), "BE_CRASHER_WRITE=1")

	output, err := cmd.CombinedOutput()
	if e, ok := err.(*exec.ExitError); ok && !e.Success() {
		expectedMsg := "error: writing fixture config:"
		if !strings.Contains(string(output), expectedMsg) {
			t.Errorf("expected log output to contain %q, got %q", expectedMsg, string(output))
		}
		return
	}

	t.Fatalf("process ran with err %v, expected exit status 1", err)
}
