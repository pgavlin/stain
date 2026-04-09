// Color example: a bordered "moderately ripe banana?" dialog with styled
// text and active/inactive buttons.
//
// Ported from charm.land/lipgloss/v2/examples/color/standalone. Stain pins
// its color profile at compile time, so this example uses fixed (dark
// background) colors instead of lipgloss's runtime light/dark detection.
package main

import (
	"fmt"

	"charm.land/lipgloss/v2"

	"github.com/pgavlin/stain"
)

func main() {
	// Compile each style once.
	frameStyle := stain.Compile(
		lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#864EFF")).
			Padding(1, 3).
			Margin(1, 3),
		stain.TrueColor,
	)
	paragraphStyle := stain.Compile(
		lipgloss.NewStyle().
			Width(40).
			MarginBottom(1).
			Align(lipgloss.Center),
		stain.TrueColor,
	)
	textStyle := stain.Compile(
		lipgloss.NewStyle().
			Foreground(lipgloss.Color("#bdbdbd")),
		stain.TrueColor,
	)
	keywordStyle := stain.Compile(
		lipgloss.NewStyle().
			Foreground(lipgloss.Color("#22C78A")).
			Bold(true),
		stain.TrueColor,
	)
	activeButton := stain.Compile(
		lipgloss.NewStyle().
			Padding(0, 3).
			Background(lipgloss.Color("#FF6AD2")).
			Foreground(lipgloss.Color("#FFFCC2")),
		stain.TrueColor,
	)
	inactiveButton := stain.Compile(
		lipgloss.NewStyle().
			Padding(0, 3).
			Background(lipgloss.Color("#978692")).
			Foreground(lipgloss.Color("#FBFAE7")),
		stain.TrueColor,
	)

	// Build the inline text by joining styled fragments. Because Render
	// returns a Block (not a string), we use String() here so we can
	// concatenate, then re-render the whole paragraph through the
	// paragraph style. For most cases you'd compose with JoinHorizontal
	// instead, but this matches the lipgloss original.
	text := paragraphStyle.Render(
		textStyle.String("Are you sure you want to eat that ") +
			keywordStyle.String("moderatly ripe") +
			textStyle.String(" banana?"),
	)

	// Buttons side by side.
	buttons := stain.JoinHorizontal(lipgloss.Top,
		activeButton.Render("Yes"),
		stain.Compile(lipgloss.NewStyle(), stain.TrueColor).Render("  "),
		inactiveButton.Render("No"),
	)

	// Stack text above buttons inside the rounded frame.
	body := stain.JoinVertical(lipgloss.Center, text, buttons)
	block := frameStyle.RenderBlock(body)

	fmt.Println(block.String())
}
