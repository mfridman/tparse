package app

import (
	"io"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/mfridman/tparse/parse"
)

func TestMarkdownPanic(t *testing.T) {
	t.Parallel()

	c := newConsoleWriter(io.Discard, OutputFormatMarkdown, true)
	events := []*parse.Event{
		{Output: "panic: unexpected *value*\n"},
		{Output: "\tfile.go:42\n"},
	}
	got := c.prepareStyledPanic("pkg", "TestFoo", events, 12)
	assert.Equal(t, "## PANIC • pkg • TestFoo\n\n```\npanic: unexpected *value*\n\tfile.go:42\n```\n", got)

	// A literal fence in the output must not end the code block.
	events = append(events, &parse.Event{Output: "```\nmore"})
	got = c.prepareStyledPanic("pkg", "", events, 12)
	assert.Equal(t, "## PANIC • pkg\n\n````\npanic: unexpected *value*\n\tfile.go:42\n```\nmore\n````\n", got)
}
