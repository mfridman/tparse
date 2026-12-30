package parse

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestProcessGroupsEventsByPackageAndTest(t *testing.T) {
	input := strings.NewReader(`{"Action":"run","Package":"first","Test":"TestShared"}
{"Action":"run","Package":"second","Test":"TestShared"}
{"Action":"run","Package":"first","Test":"TestShared/subtest"}
{"Action":"pass","Package":"first","Test":"TestShared/subtest"}
{"Action":"pass","Package":"second","Test":"TestShared"}
{"Action":"fail","Package":"first","Test":"TestShared"}
`)
	summary, err := Process(input)
	require.NoError(t, err)

	first := summary.Packages["first"]
	require.Len(t, first.Tests, 2)
	require.Equal(t, "TestShared", first.Tests[0].Name)
	require.Equal(t, ActionFail, first.Tests[0].Status())
	require.Equal(t, "TestShared/subtest", first.Tests[1].Name)
	require.Equal(t, ActionPass, first.Tests[1].Status())

	second := summary.Packages["second"]
	require.Len(t, second.Tests, 1)
	require.Equal(t, ActionPass, second.Tests[0].Status())
}

func TestAddEventUsesExistingPublicTestSlice(t *testing.T) {
	test := &Test{Name: "TestAdded", Package: "example"}
	pkg := &Package{Summary: &Event{}, Tests: []*Test{test}}
	summary := &GoTestSummary{Packages: map[string]*Package{"example": pkg}}

	start := &Event{Action: ActionRun, Package: "example", Test: "TestAdded"}
	summary.AddEvent(start)
	pass := &Event{Action: ActionPass, Package: "example", Test: "TestAdded"}
	pkg.AddEvent(pass)
	require.Equal(t, []*Event{start, pass}, test.Events)
	require.Len(t, pkg.Tests, 1)

	pkg.AddEvent(&Event{Action: ActionRun, Package: "example", Test: "TestNew"})
	require.Len(t, pkg.Tests, 2)
	require.Equal(t, "TestNew", pkg.Tests[1].Name)
}

func BenchmarkProcessLargePackage(b *testing.B) {
	var input strings.Builder
	for i := 0; i < 10000; i++ {
		fmt.Fprintf(&input, "{\"Action\":\"run\",\"Package\":\"example\",\"Test\":\"Test%d\"}\n", i)
		fmt.Fprintf(&input, "{\"Action\":\"pass\",\"Package\":\"example\",\"Test\":\"Test%d\"}\n", i)
	}
	data := input.String()

	b.ReportAllocs()
	b.SetBytes(int64(len(data)))
	for b.Loop() {
		summary, err := Process(strings.NewReader(data))
		if err != nil || len(summary.Packages["example"].Tests) != 10000 {
			b.Fatalf("incomplete test summary: %v", err)
		}
	}
}
