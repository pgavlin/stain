// Layout example: a full-page TUI layout demonstrating tabs, title block with
// gradient background, dialog box, list columns, color grid, marmalade history
// paragraphs, and a status bar. Ported from the lipgloss "kitchen sink" layout
// example.
//
// Differences from the lipgloss original:
//   - The floating "Now with Compositing!" modal is omitted. stain has no
//     Compositor/Layer/Canvas API; compositing over arbitrary content requires
//     that functionality.
//   - All colors use the dark-background variants (no lightDark adaptive helper).
//   - The document width is pinned to 96 columns (the original's constant).
package main

import (
	"fmt"
	"image/color"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/pgavlin/stain"
)

const (
	// In real life situations we'd adjust the document to fit the width we've
	// detected. In the case of this example we're hardcoding the width.
	width = 96

	// How wide to render various columns in the layout.
	columnWidth = 30
)

func main() {
	// ── General ─────────────────────────────────────────────────────────────────

	subtle := lipgloss.Color("#383838")
	highlight := lipgloss.Color("#7D56F4")
	special := lipgloss.Color("#73F59F")

	dividerStyle := stain.Compile(
		lipgloss.NewStyle().
			Padding(0, 1).
			Foreground(subtle),
		stain.TrueColor,
	)
	divider := dividerStyle.Render("•").String()

	urlStyle := stain.Compile(
		lipgloss.NewStyle().Foreground(special),
		stain.TrueColor,
	)

	// ── Tabs ─────────────────────────────────────────────────────────────────────

	activeTabBorder := lipgloss.Border{
		Top:         "─",
		Bottom:      " ",
		Left:        "│",
		Right:       "│",
		TopLeft:     "╭",
		TopRight:    "╮",
		BottomLeft:  "┘",
		BottomRight: "└",
	}

	tabBorder := lipgloss.Border{
		Top:         "─",
		Bottom:      "─",
		Left:        "│",
		Right:       "│",
		TopLeft:     "╭",
		TopRight:    "╮",
		BottomLeft:  "┴",
		BottomRight: "┴",
	}

	tabStyle := lipgloss.NewStyle().
		Border(tabBorder, true).
		BorderForeground(highlight).
		Padding(0, 1)

	activeTabStyle := tabStyle.Border(activeTabBorder, true)

	tabGapStyle := tabStyle.
		BorderTop(false).
		BorderLeft(false).
		BorderRight(false)

	tab := stain.Compile(tabStyle, stain.TrueColor)
	activeTab := stain.Compile(activeTabStyle, stain.TrueColor)
	tabGap := stain.Compile(tabGapStyle, stain.TrueColor)

	// ── Title ─────────────────────────────────────────────────────────────────

	descStyle := stain.Compile(
		lipgloss.NewStyle().MarginTop(1),
		stain.TrueColor,
	)

	infoStyle := stain.Compile(
		lipgloss.NewStyle().
			BorderStyle(lipgloss.NormalBorder()).
			BorderTop(true).
			BorderForeground(subtle),
		stain.TrueColor,
	)

	// ── Dialog ───────────────────────────────────────────────────────────────────

	dialogBoxStyle := stain.Compile(
		lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#874BFD")).
			Padding(1, 0).
			BorderTop(true).
			BorderLeft(true).
			BorderRight(true).
			BorderBottom(true),
		stain.TrueColor,
	)

	buttonStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#FFF7DB")).
		Background(lipgloss.Color("#888B7E")).
		Padding(0, 3).
		MarginTop(1)

	activeButtonStyle := buttonStyle.
		Foreground(lipgloss.Color("#FFF7DB")).
		Background(lipgloss.Color("#F25D94")).
		MarginRight(2).
		Underline(true)

	button := stain.Compile(buttonStyle, stain.TrueColor)
	activeButton := stain.Compile(activeButtonStyle, stain.TrueColor)

	questionStyle := stain.Compile(
		lipgloss.NewStyle().
			Width(50).
			Align(lipgloss.Center),
		stain.TrueColor,
	)

	// ── List ──────────────────────────────────────────────────────────────────────

	listStyle := stain.Compile(
		lipgloss.NewStyle().
			Border(lipgloss.NormalBorder(), false, true, false, false).
			BorderForeground(subtle).
			MarginRight(1).
			Height(8).
			Width(width/3),
		stain.TrueColor,
	)

	listHeaderStyle := stain.Compile(
		lipgloss.NewStyle().
			BorderStyle(lipgloss.NormalBorder()).
			BorderBottom(true).
			BorderForeground(subtle).
			MarginRight(2),
		stain.TrueColor,
	)

	listItemStyle := stain.Compile(
		lipgloss.NewStyle().PaddingLeft(2),
		stain.TrueColor,
	)

	checkMarkStyle := stain.Compile(
		lipgloss.NewStyle().
			Foreground(special).
			PaddingRight(1),
		stain.TrueColor,
	)
	checkMark := checkMarkStyle.Render("✓").String()

	listDoneStyle := stain.Compile(
		lipgloss.NewStyle().
			Strikethrough(true).
			Foreground(lipgloss.Color("#696969")),
		stain.TrueColor,
	)

	listDone := func(s string) stain.Block {
		done := listDoneStyle.Render(s)
		return stain.JoinStringHorizontal(lipgloss.Top, checkMark, done.String())
	}

	// ── Paragraphs/History ────────────────────────────────────────────────────────

	historyStyleBase := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#FAFAFA")).
		Background(highlight).
		Margin(1, 3, 0, 0).
		Padding(1, 2).
		Height(19).
		Width(columnWidth)

	historyRight := stain.Compile(historyStyleBase.Align(lipgloss.Right), stain.TrueColor)
	historyCenter := stain.Compile(historyStyleBase.Align(lipgloss.Center), stain.TrueColor)
	historyNoMR := stain.Compile(historyStyleBase.Align(lipgloss.Left).MarginRight(0), stain.TrueColor)

	// ── Status Bar ────────────────────────────────────────────────────────────────

	statusNuggetStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#FFFDF5")).
		Padding(0, 1)

	statusBarStyleLG := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#C1C6B2")).
		Background(lipgloss.Color("#353533"))

	// Merged (flattened) style: statusStyle inherits statusBarStyle
	statusStyleLG := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#FFFDF5")).
		Background(lipgloss.Color("#FF5F87")).
		Padding(0, 1).
		MarginRight(1)

	statusStyle := stain.Compile(statusStyleLG, stain.TrueColor)

	encodingStyleLG := statusNuggetStyle.
		Background(lipgloss.Color("#A550DF")).
		Align(lipgloss.Right)
	encodingStyle := stain.Compile(encodingStyleLG, stain.TrueColor)

	fishCakeStyleLG := statusNuggetStyle.Background(lipgloss.Color("#6124DF"))
	fishCakeStyle := stain.Compile(fishCakeStyleLG, stain.TrueColor)

	statusBarFullStyle := stain.Compile(statusBarStyleLG.Width(width), stain.TrueColor)

	// statusTextStyle compiles a status text style for a given width (must be
	// done per-render since width varies). The text style inherits the bar colors.
	statusTextStyle := func(w int) *stain.Style {
		return stain.Compile(
			lipgloss.NewStyle().
				Foreground(lipgloss.Color("#C1C6B2")).
				Background(lipgloss.Color("#353533")).
				Width(w),
			stain.TrueColor,
		)
	}

	// ── Page ─────────────────────────────────────────────────────────────────────

	docStyle := stain.Compile(
		lipgloss.NewStyle().Padding(1, 2, 1, 2),
		stain.TrueColor,
	)

	doc := strings.Builder{}

	// ── Tabs ─────────────────────────────────────────────────────────────────────
	{
		row := stain.JoinHorizontal(
			lipgloss.Top,
			activeTab.Render("Lip Gloss"),
			tab.Render("Blush"),
			tab.Render("Eye Shadow"),
			tab.Render("Mascara"),
			tab.Render("Foundation"),
		)
		gapWidth := max(0, width-row.Width()-2)
		gap := tabGap.Render(strings.Repeat(" ", gapWidth))
		row = stain.JoinHorizontal(lipgloss.Bottom, row, gap)
		doc.WriteString(row.String())
		doc.WriteString("\n\n")
	}

	// ── Title ─────────────────────────────────────────────────────────────────────
	{
		colors := colorGrid(1, 5)
		var titleRows []string
		for i, v := range colors {
			const offset = 2
			// Each row gets a fresh compile because MarginLeft and Background differ.
			titleRowStyle := stain.Compile(
				lipgloss.NewStyle().
					MarginLeft(i*offset).
					MarginRight(5).
					Padding(0, 1).
					Italic(true).
					Foreground(lipgloss.Color("#FFF7DB")).
					Background(v[0]),
				stain.TrueColor,
			)
			titleRows = append(titleRows, titleRowStyle.Render("Lip Gloss").String())
		}
		titleStr := strings.Join(titleRows, "\n")

		desc := stain.JoinVertical(
			lipgloss.Left,
			descStyle.Render("Style Definitions for Nice Terminal Layouts"),
			infoStyle.Render("From Charm"+divider+urlStyle.Render("https://github.com/charmbracelet/lipgloss").String()),
		)

		row := stain.JoinStringHorizontal(lipgloss.Top, titleStr, desc.String())
		doc.WriteString(row.String())
		doc.WriteString("\n\n")
	}

	// ── Dialog ────────────────────────────────────────────────────────────────────
	{
		okButton := activeButton.Render("Yes")
		cancelButton := button.Render("Maybe")

		grad := applyGradient(
			"Are you sure you want to eat marmalade?",
			lipgloss.Color("#EDFF82"),
			lipgloss.Color("#F25D94"),
		)

		question := questionStyle.Render(grad)
		buttons := stain.JoinHorizontal(lipgloss.Top, okButton, cancelButton)
		ui := stain.JoinVertical(lipgloss.Center, question, buttons)

		dialog := stain.Place(width, 9,
			lipgloss.Center, lipgloss.Center,
			dialogBoxStyle.RenderBlock(ui),
		)

		doc.WriteString(dialog.String())
		doc.WriteString("\n\n")
	}

	// ── Color grid + Lists ────────────────────────────────────────────────────────
	{
		colors := colorGrid(14, 8)
		cellStyle := lipgloss.NewStyle()
		colorStr := strings.Builder{}
		for _, row := range colors {
			for _, c := range row {
				s := stain.Compile(cellStyle.Background(c), stain.TrueColor)
				colorStr.WriteString(s.Render("  ").String())
			}
			colorStr.WriteRune('\n')
		}

		lists := stain.JoinHorizontal(lipgloss.Top,
			listStyle.RenderBlock(
				stain.JoinVertical(lipgloss.Left,
					listHeaderStyle.Render("Citrus Fruits to Try"),
					listDone("Grapefruit"),
					listDone("Yuzu"),
					listItemStyle.Render("Citron"),
					listItemStyle.Render("Kumquat"),
					listItemStyle.Render("Pomelo"),
				),
			),
			listStyle.RenderBlock(
				stain.JoinVertical(lipgloss.Left,
					listHeaderStyle.Render("Actual Lip Gloss Vendors"),
					listItemStyle.Render("Glossier"),
					listItemStyle.Render("Claire's Boutique"),
					listDone("Nyx"),
					listItemStyle.Render("Mac"),
					listDone("Milk"),
				),
			),
		)

		marginLeftStyle := stain.Compile(
			lipgloss.NewStyle().MarginLeft(1),
			stain.TrueColor,
		)
		colorBlock := marginLeftStyle.Render(colorStr.String())

		row := stain.JoinHorizontal(lipgloss.Top, lists, colorBlock)
		doc.WriteString(row.String())
	}

	// ── Marmalade history ─────────────────────────────────────────────────────────
	{
		const (
			historyA = `The Romans learned from the Greeks that quinces slowly cooked with honey would "set" when cool. The Apicius gives a recipe for preserving whole quinces, stems and leaves attached, in a bath of honey diluted with defrutum: Roman marmalade. Preserves of quince and lemon appear (along with rose, apple, plum and pear) in the Book of ceremonies of the Byzantine Emperor Constantine VII Porphyrogennetos.`
			historyB = `Medieval quince preserves, which went by the French name cotignac, produced in a clear version and a fruit pulp version, began to lose their medieval seasoning of spices in the 16th century. In the 17th century, La Varenne provided recipes for both thick and clear cotignac.`
			historyC = `In 1524, Henry VIII, King of England, received a "box of marmalade" from Mr. Hull of Exeter. This was probably marmelada, a solid quince paste from Portugal, still made and sold in southern Europe today. It became a favourite treat of Anne Boleyn and her ladies in waiting.`
		)

		row := stain.JoinHorizontal(
			lipgloss.Top,
			historyRight.Render(historyA),
			historyCenter.Render(historyB),
			historyNoMR.Render(historyC),
		)
		doc.WriteString(row.String())
		doc.WriteString("\n\n")
	}

	// ── Status bar ────────────────────────────────────────────────────────────────
	{
		statusKey := statusStyle.Render("STATUS")
		encoding := encodingStyle.Render("UTF-8")
		fishCake := fishCakeStyle.Render("🍥 Fish Cake")

		// Compute remaining width for the middle text segment.
		usedWidth := statusKey.Width() + encoding.Width() + fishCake.Width()
		statusVal := statusTextStyle(width - usedWidth).Render("Ravishingly Dark!")

		bar := stain.JoinHorizontal(lipgloss.Top,
			statusKey,
			statusVal,
			encoding,
			fishCake,
		)

		doc.WriteString(statusBarFullStyle.RenderBlock(bar).String())
	}

	// Render and print the full document.
	document := docStyle.Render(doc.String())
	fmt.Println(document.String())
}

// colorGrid blends colors from 4 corner quadrants into a box region.
func colorGrid(xSteps, ySteps int) [][]color.Color {
	leftColors := lipgloss.Blend1D(ySteps, lipgloss.Color("#F25D94"), lipgloss.Color("#643AFF"))
	rightColors := lipgloss.Blend1D(ySteps, lipgloss.Color("#EDFF82"), lipgloss.Color("#14F9D5"))

	grid := make([][]color.Color, ySteps)
	for y := range ySteps {
		rowColors := lipgloss.Blend1D(xSteps, leftColors[y], rightColors[y])
		grid[y] = make([]color.Color, xSteps)
		for x := range xSteps {
			grid[y][x] = rowColors[x]
		}
	}
	return grid
}

// applyGradient applies a left-to-right color gradient to input text.
// Each grapheme cluster is rendered with its own foreground color interpolated
// between from and to.
func applyGradient(input string, from, to color.Color) string {
	// Walk rune-by-rune. For this ASCII-heavy demo, rune == grapheme cluster.
	// (A production version would use uniseg.NewGraphemes for full Unicode correctness.)
	runes := []rune(input)
	chars := make([]string, len(runes))
	for i, r := range runes {
		chars[i] = string(r)
	}

	gradient := lipgloss.Blend1D(len(chars), from, to)
	var output strings.Builder
	for i, char := range chars {
		s := stain.Compile(
			lipgloss.NewStyle().Foreground(gradient[i]),
			stain.TrueColor,
		)
		output.WriteString(s.Render(char).String())
	}
	return output.String()
}
