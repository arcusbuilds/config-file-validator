package yamlfmt_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/Boeing/config-file-validator/v3/pkg/formatter"
	"github.com/Boeing/config-file-validator/v3/pkg/formatter/yamlfmt"
)

// Rule tests: each test names and asserts ONE formatting rule.
// These are cfv's YAML formatting spec expressed as code.

// Test_YAML_SequenceIndentedUnderMapping asserts that sequence items under a
// mapping key are indented by tabWidth (default 2) from the key.
func Test_YAML_SequenceIndentedUnderMapping(t *testing.T) {
	t.Parallel()
	src := "items:\n- one\n- two\n"
	opts := yamlfmt.DefaultOptions()

	got, err := yamlfmt.Formatter{}.Format([]byte(src), opts)
	require.NoError(t, err)
	out := string(got)

	// "- one" should be indented 2 spaces under "items:"
	require.Contains(t, out, "items:\n  - one\n  - two\n",
		"sequence items must be indented by tabWidth under mapping key")
}

// Test_YAML_BlankLineMaxOneBetweenElements asserts that consecutive blank lines
// between mapping entries or sequence items are collapsed to at most 1.
func Test_YAML_BlankLineMaxOneBetweenElements(t *testing.T) {
	t.Parallel()
	src := "a: 1\n\n\n\nb: 2\n\n\nc: 3\n"
	opts := yamlfmt.DefaultOptions()

	got, err := yamlfmt.Formatter{}.Format([]byte(src), opts)
	require.NoError(t, err)
	out := string(got)

	// No more than 1 blank line between any elements.
	require.NotContains(t, out, "\n\n\n", "max 1 blank line between elements")
	// But single blank lines ARE preserved.
	require.Contains(t, out, "a: 1\n\nb: 2", "single blank line preserved")
}

// Test_YAML_BlockScalarIndentNormalized asserts that block scalar content is
// indented to parentIndent + tabWidth regardless of source indentation.
func Test_YAML_BlockScalarIndentNormalized(t *testing.T) {
	t.Parallel()
	// Source has 4-space indent but parentIndent=0 + tabWidth=2 → should be 2.
	src := "text: |\n    line one\n    line two\n"
	opts := yamlfmt.DefaultOptions()

	got, err := yamlfmt.Formatter{}.Format([]byte(src), opts)
	require.NoError(t, err)
	out := string(got)

	// Content lines should be at 2-space indent (0 + 2).
	require.Contains(t, out, "text: |\n  line one\n  line two\n",
		"block scalar content must be normalized to parentIndent + tabWidth")
}

// Test_YAML_BlockScalarClipRemovesTrailingBlanks asserts that clip-chomped block
// scalars have trailing blank lines removed from their content.
func Test_YAML_BlockScalarClipRemovesTrailingBlanks(t *testing.T) {
	t.Parallel()
	src := "key: |\n  content\n\n\nnext: value\n"
	opts := yamlfmt.DefaultOptions()

	got, err := yamlfmt.Formatter{}.Format([]byte(src), opts)
	require.NoError(t, err)
	out := string(got)

	// The blank lines between the scalar content and "next:" should be removed.
	// Clip chomping means one trailing newline after content, then next key.
	require.NotContains(t, out, "content\n\n\n",
		"clip chomping must remove trailing blank lines in block scalar")
}

// Test_YAML_CommentHasSingleSpaceBefore asserts that inline comments are
// normalized to have exactly one space before the #.
func Test_YAML_CommentHasSingleSpaceBefore(t *testing.T) {
	t.Parallel()
	src := "key: value    # too many spaces\nother: val  # also too many\n"
	opts := yamlfmt.DefaultOptions()

	got, err := yamlfmt.Formatter{}.Format([]byte(src), opts)
	require.NoError(t, err)
	out := string(got)

	// Each comment should have exactly " # " (one space before #).
	for _, line := range strings.Split(out, "\n") {
		if idx := strings.Index(line, "#"); idx > 0 {
			// Character before # should be exactly one space.
			before := line[:idx]
			require.True(t, strings.HasSuffix(before, " "),
				"comment must be preceded by a space: %q", line)
			require.False(t, strings.HasSuffix(before, "  "),
				"comment must have exactly ONE space before #: %q", line)
		}
	}
}

// Test_YAML_NoBlankLineBetweenKeyAndValue asserts that blank lines between a
// mapping key's colon and its first child value are stripped.
func Test_YAML_NoBlankLineBetweenKeyAndValue(t *testing.T) {
	t.Parallel()
	src := "automation:\n\n  - alias: Turn off\n  - alias: Turn on\n"
	opts := yamlfmt.DefaultOptions()

	got, err := yamlfmt.Formatter{}.Format([]byte(src), opts)
	require.NoError(t, err)
	out := string(got)

	// No blank line between "automation:" and its first child.
	require.Contains(t, out, "automation:\n  - alias",
		"blank line between key colon and first child must be stripped")
	// But blank lines between siblings are still allowed.
	require.NotContains(t, out, "automation:\n\n",
		"no blank line allowed after colon before value")
}

// Test_YAML_SortKeysOffByDefault asserts that without SortKeys option, key
// order is preserved from source.
func Test_YAML_SortKeysOffByDefault(t *testing.T) {
	t.Parallel()
	src := "zebra: 1\nalpha: 2\nmango: 3\n"
	opts := yamlfmt.DefaultOptions()
	// Explicitly confirm SortKeys is false by default.
	require.False(t, opts.SortKeys, "SortKeys must be false by default")

	got, err := yamlfmt.Formatter{}.Format([]byte(src), opts)
	require.NoError(t, err)
	out := string(got)

	zPos := strings.Index(out, "zebra")
	aPos := strings.Index(out, "alpha")
	mPos := strings.Index(out, "mango")
	require.Less(t, zPos, aPos, "original order: zebra before alpha")
	require.Less(t, aPos, mPos, "original order: alpha before mango")
}

// Test_YAML_QuoteSingleWhenConfigured asserts that QuoteSingle option causes
// double-quoted strings to be converted to single quotes.
func Test_YAML_QuoteSingleWhenConfigured(t *testing.T) {
	t.Parallel()
	src := "key: \"value\"\n"
	opts := yamlfmt.DefaultOptions()
	opts.QuoteStyle = formatter.QuoteSingle

	got, err := yamlfmt.Formatter{}.Format([]byte(src), opts)
	require.NoError(t, err)
	out := string(got)

	require.Contains(t, out, "'value'", "QuoteSingle must convert double to single quotes")
	require.NotContains(t, out, "\"value\"", "QuoteSingle must not retain double quotes")
}

// Test_YAML_NoBlankLineAtDocumentStart asserts that blank lines before the first
// content line are dropped entirely — a formatted file never opens with an empty
// line. There is no preceding content for a leading newline to terminate, so
// every one of them is a blank line.
func Test_YAML_NoBlankLineAtDocumentStart(t *testing.T) {
	t.Parallel()

	got, err := yamlfmt.Formatter{}.Format([]byte("\n\n\nfirst: 1\n"), yamlfmt.DefaultOptions())
	require.NoError(t, err)
	require.Equal(t, "first: 1\n", string(got))

	// A single leading blank line is equally unwanted.
	got, err = yamlfmt.Formatter{}.Format([]byte("\nfirst: 1\n"), yamlfmt.DefaultOptions())
	require.NoError(t, err)
	require.Equal(t, "first: 1\n", string(got))
}

// Test_YAML_NoBlankLineAroundDocumentMarkers asserts that --- and ... sit flush
// against neighbouring content on both sides, matching prettier.
func Test_YAML_NoBlankLineAroundDocumentMarkers(t *testing.T) {
	t.Parallel()
	opts := yamlfmt.DefaultOptions()

	got, err := yamlfmt.Formatter{}.Format([]byte("---\n\n\nfirst: 1\n"), opts)
	require.NoError(t, err)
	require.Equal(t, "---\nfirst: 1\n", string(got))

	got, err = yamlfmt.Formatter{}.Format([]byte("a: 1\n\n\n---\nb: 2\n"), opts)
	require.NoError(t, err)
	require.Equal(t, "a: 1\n---\nb: 2\n", string(got))

	got, err = yamlfmt.Formatter{}.Format([]byte("a: 1\n\n\n...\n"), opts)
	require.NoError(t, err)
	require.Equal(t, "a: 1\n...\n", string(got))
}

// Test_YAML_BlankLinesInPlainScalarArePreserved asserts that blank lines inside a
// multi-line plain scalar survive. YAML folds each one into a newline in the
// value, so collapsing them would change the parsed data, and prettier leaves
// them alone. Block and quoted scalars get the same treatment for the same
// reason — those already work because their tokens are opaque.
func Test_YAML_BlankLinesInPlainScalarArePreserved(t *testing.T) {
	t.Parallel()
	opts := yamlfmt.DefaultOptions()

	for _, src := range []string{
		"a: foo\n\n\n  bar\n",       // plain scalar continuation
		"a: \"foo\n\n\n  bar\"\n",   // double-quoted
		"a: 'foo\n\n\n  bar'\n",     // single-quoted
		"a: |\n  x\n\n\n  y\n",      // literal block
		"a: >\n  x\n\n\n  y\n",      // folded block
		"a: foo\n\n\n  !!str bar\n", // continuation starting with a tag
		"a: foo\n\n\n  &anch bar\n", // continuation starting with an anchor
		"a: foo\n\n\n  *ref\n",      // continuation starting with an alias
		"a: foo\n\n\n  - bar\n",     // continuation starting with a dash
		"a: foo\n\n\n  [x]\n",       // continuation starting with a flow collection
		"a: 1\n\n\n\n  http://u\n",  // a run longer than one blank line is content too
	} {
		got, err := yamlfmt.Formatter{}.Format([]byte(src), opts)
		require.NoError(t, err, "input %q", src)
		require.Equal(t, src, string(got), "blank lines are scalar content in %q", src)
	}
}

// Test_YAML_BlankLineMaxOneBetweenStructuralLines asserts that ordinary layout
// blank lines still collapse — the behaviour #634 asks for. This is the other
// half of the plain-scalar guard: widen that guard and these stop collapsing.
func Test_YAML_BlankLineMaxOneBetweenStructuralLines(t *testing.T) {
	t.Parallel()
	opts := yamlfmt.DefaultOptions()

	for _, c := range []struct{ in, want string }{
		{"first: 1\n\n\n\nsecond: 2\n\n\nthird: 3\n", "first: 1\n\nsecond: 2\n\nthird: 3\n"},
		{"- a\n\n\n- b\n", "- a\n\n- b\n"},
		{"a:\n  - x\n\n\n  - y\n", "a:\n  - x\n\n  - y\n"},
		{"a: 1\n\n\n  # c\nb: 2\n", "a: 1\n\n  # c\nb: 2\n"},
	} {
		got, err := yamlfmt.Formatter{}.Format([]byte(c.in), opts)
		require.NoError(t, err, "input %q", c.in)
		require.Equal(t, c.want, string(got), "layout blank lines collapse in %q", c.in)
	}
}

// Test_YAML_BlankLineMaxOneInsideFlowCollection asserts that blank-line runs
// between entries of a multi-line flow collection collapse to one, and that runs
// inside a multi-line plain scalar within a flow are left alone — YAML folds
// those into newlines in the value.
func Test_YAML_BlankLineMaxOneInsideFlowCollection(t *testing.T) {
	t.Parallel()
	opts := yamlfmt.DefaultOptions()

	collapsed := []struct{ in, want string }{
		{"a: [\n  1,\n\n\n  2,\n]\n", "a: [\n  1,\n\n  2,\n]\n"},
		{"a: {\n  x: 1,\n\n\n  y: 2,\n}\n", "a: {\n  x: 1,\n\n  y: 2,\n}\n"},
		{"a: [\n  [1,\n\n\n  2],\n]\n", "a: [\n  [1,\n\n  2],\n]\n"},
		{"a: [\n  x, # note\n\n\n  y,\n]\n", "a: [\n  x, # note\n\n  y,\n]\n"},
		// A run is also structural when the *next* byte closes or separates.
		{"a: [foo\n\n\n  , x]\n", "a: [foo\n\n  , x]\n"},
		{"a: [foo\n\n\n  ]\n", "a: [foo\n\n  ]\n"},
	}
	for _, c := range collapsed {
		got, err := yamlfmt.Formatter{}.Format([]byte(c.in), opts)
		require.NoError(t, err, "input %q", c.in)
		require.Equal(t, c.want, string(got), "flow blank lines collapse in %q", c.in)
	}

	preserved := []string{
		"a: [\n  foo\n\n\n  bar,\n]\n", // plain scalar spanning lines
		"a: [foo\n\n\n  bar]\n",
		"a: [\"foo\n\n\n  bar\"]\n",   // quoted scalar spanning lines
		"a: [\"foo,\n\n\n  bar\"]\n",  // a , inside quotes is not an entry boundary
		"a: [don't care,\n\n\n  x]\n", // an unpaired ' desyncs the scan; it must preserve
	}
	for _, src := range preserved {
		got, err := yamlfmt.Formatter{}.Format([]byte(src), opts)
		require.NoError(t, err, "input %q", src)
		require.Equal(t, src, string(got), "blank lines are scalar content in %q", src)
	}

	// Regression: inputs that a differential fuzzer found breaking earlier
	// drafts of the two structural guards.
	guards := []struct{ in, want string }{
		// isClosedFlow: an unterminated { that yaml.v3 reads as part of a
		// multi-line plain scalar, not as a flow mapping.
		{"A: 0\n {\n\n\n 0", "A: 0\n {\n\n\n 0\n"},
		// comment boundary: 00# is a plain scalar, not a comment.
		{"[00#\n\n\n0]", "[00#\n\n\n0]\n"},
	}
	for _, c := range guards {
		got, err := yamlfmt.Formatter{}.Format([]byte(c.in), opts)
		require.NoError(t, err, "input %q", c.in)
		require.Equal(t, c.want, string(got), "guard regression for %q", c.in)
	}

	// Regression: a byte-level rewrite of a flow interior must not flatten CRLF
	// terminators to LF. This fires even when nothing is collapsed.
	crlf := []struct{ in, want string }{
		{"a: [\r\n  1,\r\n\r\n  2,\r\n]\r\n", "a: [\r\n  1,\r\n\r\n  2,\r\n]\n"},
		{"a: {\r\n  x: 1,\r\n\r\n\r\n  y: 2,\r\n}\r\n", "a: {\r\n  x: 1,\r\n\r\n  y: 2,\r\n}\n"},
	}
	for _, c := range crlf {
		got, err := yamlfmt.Formatter{}.Format([]byte(c.in), opts)
		require.NoError(t, err, "input %q", c.in)
		require.Equal(t, c.want, string(got), "CRLF terminators preserved for %q", c.in)
	}
}
