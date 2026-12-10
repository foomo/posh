package flair

import (
	"strings"
)

// glyphHeight is the pixel height of every glyph. Two pixel rows share one
// text row through half blocks, so a glyph prints as three text rows.
const glyphHeight = 5

// glyphs is a 5x5 pixel font; '#' is a set pixel.
//
//nolint:goconst // font data, not repeated literals
var glyphs = map[rune][glyphHeight]string{
	'A': {".###.", "#...#", "#####", "#...#", "#...#"},
	'B': {"####.", "#...#", "####.", "#...#", "####."},
	'C': {".####", "#....", "#....", "#....", ".####"},
	'D': {"####.", "#...#", "#...#", "#...#", "####."},
	'E': {"#####", "#....", "####.", "#....", "#####"},
	'F': {"#####", "#....", "####.", "#....", "#...."},
	'G': {".####", "#....", "#..##", "#...#", ".####"},
	'H': {"#...#", "#...#", "#####", "#...#", "#...#"},
	'I': {"###", ".#.", ".#.", ".#.", "###"},
	'J': {"..###", "...#.", "...#.", "#..#.", ".##.."},
	'K': {"#...#", "#..#.", "###..", "#..#.", "#...#"},
	'L': {"#....", "#....", "#....", "#....", "#####"},
	'M': {"#...#", "##.##", "#.#.#", "#...#", "#...#"},
	'N': {"#...#", "##..#", "#.#.#", "#..##", "#...#"},
	'O': {".###.", "#...#", "#...#", "#...#", ".###."},
	'P': {"####.", "#...#", "####.", "#....", "#...."},
	'Q': {".###.", "#...#", "#.#.#", "#..#.", ".##.#"},
	'R': {"####.", "#...#", "####.", "#..#.", "#...#"},
	'S': {".####", "#....", ".###.", "....#", "####."},
	'T': {"#####", "..#..", "..#..", "..#..", "..#.."},
	'U': {"#...#", "#...#", "#...#", "#...#", ".###."},
	'V': {"#...#", "#...#", "#...#", ".#.#.", "..#.."},
	'W': {"#...#", "#...#", "#.#.#", "##.##", "#...#"},
	'X': {"#...#", ".#.#.", "..#..", ".#.#.", "#...#"},
	'Y': {"#...#", ".#.#.", "..#..", "..#..", "..#.."},
	'Z': {"#####", "...#.", "..#..", ".#...", "#####"},
	'0': {".###.", "#..##", "#.#.#", "##..#", ".###."},
	'1': {".#.", "##.", ".#.", ".#.", "###"},
	'2': {"####.", "....#", ".###.", "#....", "#####"},
	'3': {"####.", "....#", ".###.", "....#", "####."},
	'4': {"#...#", "#...#", "#####", "....#", "....#"},
	'5': {"#####", "#....", "####.", "....#", "####."},
	'6': {".###.", "#....", "####.", "#...#", ".###."},
	'7': {"#####", "....#", "...#.", "..#..", "..#.."},
	'8': {".###.", "#...#", ".###.", "#...#", ".###."},
	'9': {".###.", "#...#", ".####", "....#", ".###."},
	'-': {".....", ".....", ".###.", ".....", "....."},
	'_': {".....", ".....", ".....", ".....", "#####"},
	' ': {"...", "...", "...", "...", "..."},
}

// blankGlyph stands in for runes the font does not cover.
var blankGlyph = [glyphHeight]string{".....", ".....", ".....", ".....", "....."}

// renderBig returns title in the block font as uncolored text rows of equal
// width. Lowercase letters are shown as uppercase.
func renderBig(title string) []string {
	// pixel rows, padded to an even count so they pair into half blocks
	pixels := make([]strings.Builder, glyphHeight+glyphHeight%2)

	for i, r := range strings.ToUpper(title) {
		glyph, ok := glyphs[r]
		if !ok {
			glyph = blankGlyph
		}

		for y := range pixels {
			if i > 0 {
				pixels[y].WriteByte('.')
			}

			if y < glyphHeight {
				pixels[y].WriteString(glyph[y])
			} else {
				pixels[y].WriteString(strings.Repeat(".", len(glyph[0])))
			}
		}
	}

	ret := make([]string, 0, len(pixels)/2)

	for y := 0; y < len(pixels); y += 2 {
		top, bottom := pixels[y].String(), pixels[y+1].String()

		var row strings.Builder

		for x := range len(top) {
			switch {
			case top[x] == '#' && bottom[x] == '#':
				row.WriteRune('█')
			case top[x] == '#':
				row.WriteRune('▀')
			case bottom[x] == '#':
				row.WriteRune('▄')
			default:
				row.WriteRune(' ')
			}
		}

		ret = append(ret, row.String())
	}

	return ret
}
