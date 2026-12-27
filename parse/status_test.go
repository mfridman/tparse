package parse_test

import (
	"strings"
	"testing"

	"github.com/mfridman/tparse/parse"
	"github.com/stretchr/testify/require"
)

// With -count or -cpu a test runs more than once under the same name. go test fails if any of those
// runs fails, so a later pass must not hide the failure.
func TestStatusOfRepeatedTest(t *testing.T) {
	t.Parallel()

	input := `{"Time":"2026-01-01T00:00:01Z","Action":"run","Package":"p","Test":"TestFlaky"}
{"Time":"2026-01-01T00:00:02Z","Action":"fail","Package":"p","Test":"TestFlaky","Elapsed":0}
{"Time":"2026-01-01T00:00:03Z","Action":"run","Package":"p","Test":"TestFlaky"}
{"Time":"2026-01-01T00:00:04Z","Action":"pass","Package":"p","Test":"TestFlaky","Elapsed":0}
{"Time":"2026-01-01T00:00:05Z","Action":"fail","Package":"p","Elapsed":0.1}
`
	summary, err := parse.Process(strings.NewReader(input))
	require.NoError(t, err)

	pkg := summary.Packages["p"]
	require.Len(t, pkg.TestsByAction(parse.ActionFail), 1)
	require.Empty(t, pkg.TestsByAction(parse.ActionPass))
}
