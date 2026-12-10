package flair

// Glyphs and RenderBig expose the font for the black-box flair_test package.
func Glyphs() map[rune][glyphHeight]string { return glyphs }

func RenderBig(title string) []string { return renderBig(title) }
