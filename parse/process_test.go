package parse

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

func TestProcessJSONErrorLine(t *testing.T) {
	const start = `{"Action":"start","Package":"example"}` + "\n"
	const pass = `{"Action":"pass","Package":"example","Elapsed":0.2}` + "\n"
	const invalid = "not JSON\n"

	tests := []struct {
		name      string
		input     string
		errorLine int
	}{
		{"after events", start + pass + invalid, 3},
		{"after preamble and events", invalid + start + pass + invalid, 4},
		{"preamble limit exceeded", strings.Repeat(invalid, 51) + start, 51},
		{"allowed preamble", strings.Repeat(invalid, 50) + start + pass, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			summary, err := Process(strings.NewReader(tt.input))
			if tt.errorLine == 0 {
				if err != nil || summary == nil || summary.Packages["example"] == nil {
					t.Fatalf("Process() = %v, %v; want a summary for example", summary, err)
				}
				return
			}
			if !errors.Is(err, ErrNotParsable) {
				t.Fatalf("Process() error = %v; want ErrNotParsable", err)
			}
			if prefix := fmt.Sprintf("line %d JSON error:", tt.errorLine); !strings.HasPrefix(err.Error(), prefix) {
				t.Errorf("Process() error = %q; want prefix %q", err, prefix)
			}
		})
	}
}
