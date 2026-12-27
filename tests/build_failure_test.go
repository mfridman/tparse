package parsetest

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mfridman/tparse/internal/app"
	"github.com/mfridman/tparse/parse"
)

// TestBuildFailure checks build and setup failures in the go test -json format
// of go1.24 and later. In this format, the go command reports these failures as
// JSON events, and not as raw text lines.
func TestBuildFailure(t *testing.T) {
	t.Parallel()

	inputFile := filepath.Join("testdata", "build-failure", "test_01.jsonl")

	t.Run("summary", func(t *testing.T) {
		t.Parallel()
		inputReader, err := os.Open(inputFile)
		require.NoError(t, err)
		defer inputReader.Close()

		summary, err := parse.Process(inputReader)
		require.NoError(t, err)
		assert.Equal(t, 2, summary.ExitCode())

		wantReasons := map[string]string{
			"example.com/demo/broken": "build failed",
			"example.com/demo/setup":  "setup failed",
		}
		require.Len(t, summary.Packages, 4)
		wantDiagnostics := map[string]string{
			"example.com/demo/broken": "broken/broken_test.go:5:28: undefined: undefined",
			"example.com/demo/setup":  "setup/setup_test.go:6:2: no required module provides package example.com/demo/doesnotexist",
		}
		for name, pkg := range summary.Packages {
			wantReason, wantFailure := wantReasons[name]
			assert.Equal(t, wantFailure, pkg.HasFailedBuildOrSetup, name)
			if wantFailure {
				assert.Equal(t, parse.ActionFail, pkg.Summary.Action, name)
				assert.Equal(t, wantReason, pkg.Summary.Output, name)
				assert.NotEmpty(t, pkg.BuildErrorOutput, name)
				assert.Contains(t, pkg.BuildErrorOutput[1], wantDiagnostics[name], name)
			}
		}
	})

	t.Run("app", func(t *testing.T) {
		t.Parallel()
		var output bytes.Buffer
		gotExitCode, err := app.Run(app.Options{
			FileName:     inputFile,
			Output:       &output,
			DisableColor: true,
			Sorter:       parse.SortByPackageName,
		})
		require.NoError(t, err)
		assert.Equal(t, 2, gotExitCode)
		out := output.String()
		assert.Contains(t, out, "[build failed]")
		assert.Contains(t, out, "[setup failed]")
		assert.Contains(t, out, "BUILD ERROR")
		assert.Contains(t, out, "SETUP FAILED")
		assert.Contains(t, out, "broken/broken_test.go:5:28: undefined: undefined")
		assert.Contains(t, out, "setup/setup_test.go:6:2: no required module provides package example.com/demo/doesnotexist")
		// Diagnostics appear before the summary table.
		diagIdx := bytes.Index(output.Bytes(), []byte("broken/broken_test.go:5:28"))
		tableIdx := bytes.Index(output.Bytes(), []byte("Status"))
		assert.Greater(t, diagIdx, -1)
		assert.Greater(t, tableIdx, diagIdx)
	})

	t.Run("markdown", func(t *testing.T) {
		t.Parallel()
		var output bytes.Buffer
		gotExitCode, err := app.Run(app.Options{
			FileName:     inputFile,
			Output:       &output,
			DisableColor: true,
			Format:       app.OutputFormatMarkdown,
			Sorter:       parse.SortByPackageName,
		})
		require.NoError(t, err)
		assert.Equal(t, 2, gotExitCode)
		out := output.String()
		assert.Contains(t, out, "## BUILD ERROR • example.com/demo/broken")
		assert.Contains(t, out, "## SETUP FAILED • example.com/demo/setup")
		assert.Contains(t, out, "```\n# example.com/demo/broken")
		assert.Contains(t, out, "broken/broken_test.go:5:28: undefined: undefined")
	})
}

// TestExitCodeBuildFailureFirst checks that a build or setup failure sets exit
// code 2, also when the package map gives another failed package first.
func TestExitCodeBuildFailureFirst(t *testing.T) {
	t.Parallel()

	summary := &parse.GoTestSummary{
		Packages: map[string]*parse.Package{
			"example.com/failed": {
				Summary: &parse.Event{Action: parse.ActionFail},
			},
			"example.com/panic": {
				Summary:  &parse.Event{Action: parse.ActionFail},
				HasPanic: true,
			},
			"example.com/build": {
				Summary:               &parse.Event{Action: parse.ActionFail},
				HasFailedBuildOrSetup: true,
			},
		},
	}
	// Map iteration order is random, so run many times to cover each order.
	for range 100 {
		require.Equal(t, 2, summary.ExitCode())
	}
}
