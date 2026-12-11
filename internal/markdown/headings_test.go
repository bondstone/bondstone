package markdown

import (
	"slices"
	"testing"
)

func TestShownHeadings(t *testing.T) {
	s := "# One\n\nText.\n\n## Run `check` twice ##\n\n### An *emphasised* **word** and a [link](x.md) <b>here</b>\n\n" +
		"- #### Below a list item\n\n> ##### In a quote\n\nSet\next\n---\n\n```\n# in code\n```\n\n" +
		"###### Escaped \\* and &amp; and `&amp;`\n"
	want := []ShownHeading{
		{1, "One"},
		{5, "Run check twice"},
		{7, "An emphasised word and a link here"},
		{9, "Below a list item"},
		{11, "In a quote"},
		{13, "Set ext"},
		{21, "Escaped * and & and &amp;"},
	}
	if got := Headings(s); !slices.Equal(got, want) {
		t.Errorf("Headings =\n%v\nwant\n%v", got, want)
	}
}
