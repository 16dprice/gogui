package theme

import "image/color"

var globalTheme theme

func GetGlobalTheme() theme {
	return globalTheme
}

func SetGlobalTheme(t theme) {
	globalTheme = t
}

// design styles referenced from https://github.com/catppuccin/catppuccin/blob/main/docs/style-guide.md
type theme struct {
	// Background Colors
	BackgroundPane color.RGBA
	SecondaryPane0 color.RGBA
	SecondaryPane1 color.RGBA
	Surface0       color.RGBA
	Surface1       color.RGBA
	Surface2       color.RGBA
	Overlay0       color.RGBA
	Overlay1       color.RGBA
	Overlay2       color.RGBA

	// Typography
	BodyCopy            color.RGBA
	MainHeadline        color.RGBA
	Subtext0            color.RGBA
	Subtext1            color.RGBA
	Subtle              color.RGBA
	OnAccent            color.RGBA
	Link                color.RGBA
	Success             color.RGBA
	Warning             color.RGBA
	Error               color.RGBA
	Tag                 color.RGBA
	SelectionBackground color.RGBA
	Cursor              color.RGBA

	// Code Editor Language Defaults
	Keyword             color.RGBA
	Strings             color.RGBA
	Symbols             color.RGBA
	EscapeSequences     color.RGBA
	Comments            color.RGBA
	Constants           color.RGBA
	Operators           color.RGBA
	BracesAndDelimiters color.RGBA
	MethodsAndFunctions color.RGBA
	Parameters          color.RGBA
	Builtins            color.RGBA
	Classes             color.RGBA
	EnumVariants        color.RGBA
	Property            color.RGBA
	Attributes          color.RGBA
	Macros              color.RGBA

	// Code Editors General
	CursorLine       color.RGBA
	LineNumber       color.RGBA
	ActiveLineNumber color.RGBA
	NormalLink       color.RGBA
	FollowedLink     color.RGBA
	OnHoverLink      color.RGBA
	SearchFG         color.RGBA
	SearchBG         color.RGBA
	ActiveSearchFG   color.RGBA
	ActiveSearchBG   color.RGBA
	Information      color.RGBA

	// Rainbow Highlights
	RainbowHighlight1 color.RGBA
	RainbowHighlight2 color.RGBA
	RainbowHighlight3 color.RGBA
	RainbowHighlight4 color.RGBA
	RainbowHighlight5 color.RGBA
	RainbowHighlight6 color.RGBA

	// Diffing and Merging
	DiffHeader      color.RGBA
	IndexMetadata   color.RGBA
	FilePathMarkers color.RGBA
	HunkHeader      color.RGBA
	ChangedTextBG   color.RGBA
	ChangedLineBG   color.RGBA
	InsertedTextBG  color.RGBA
	InsertedLineBG  color.RGBA
	RemovedTextBG   color.RGBA
	RemovedLineBG   color.RGBA

	// Debugging
	BreakpointIcon                color.RGBA
	BreakpointLine                color.RGBA
	BreakpointLineDuringExecution color.RGBA
}

func withOpacity(col color.RGBA, opac float32) color.RGBA {
	return color.RGBA{
		R: col.R,
		G: col.G,
		B: col.B,
		A: uint8(opac * 255),
	}
}

func FromCatppuccinTheme(ct CatppuccinTheme) theme {
	return theme{
		BackgroundPane: ct.Mantle(),
		SecondaryPane0: ct.Crust(),
		SecondaryPane1: ct.Mantle(),
		Surface0:       ct.Surface0(),
		Surface1:       ct.Surface1(),
		Surface2:       ct.Surface2(),
		Overlay0:       ct.Overlay0(),
		Overlay1:       ct.Overlay1(),
		Overlay2:       ct.Overlay2(),

		BodyCopy:            ct.Text(),
		MainHeadline:        ct.Text(),
		Subtext0:            ct.Subtext0(),
		Subtext1:            ct.Subtext1(),
		Subtle:              ct.Overlay1(),
		OnAccent:            ct.Base(),
		Link:                ct.Blue(),
		Success:             ct.Green(),
		Warning:             ct.Yellow(),
		Error:               ct.Red(),
		Tag:                 ct.Blue(),
		SelectionBackground: withOpacity(ct.Overlay2(), 0.25),
		Cursor:              ct.Rosewater(),

		Keyword:             ct.Mauve(),
		Strings:             ct.Green(),
		Symbols:             ct.Red(),
		EscapeSequences:     ct.Pink(),
		Comments:            ct.Overlay2(),
		Constants:           ct.Peach(),
		Operators:           ct.Sky(),
		BracesAndDelimiters: ct.Overlay2(),
		MethodsAndFunctions: ct.Blue(),
		Parameters:          ct.Maroon(),
		Builtins:            ct.Red(),
		Classes:             ct.Yellow(),
		EnumVariants:        ct.Teal(),
		Property:            ct.Blue(),
		Attributes:          ct.Yellow(),
		Macros:              ct.Rosewater(),

		CursorLine:       withOpacity(ct.Text(), 0.10),
		LineNumber:       ct.Overlay1(),
		ActiveLineNumber: ct.Lavender(),
		NormalLink:       ct.Blue(),
		FollowedLink:     ct.Lavender(),
		OnHoverLink:      ct.Sky(),
		SearchFG:         ct.Text(),
		SearchBG:         ct.Teal(),
		ActiveSearchFG:   ct.Text(),
		ActiveSearchBG:   ct.Red(),
		Information:      ct.Teal(),

		RainbowHighlight1: ct.Red(),
		RainbowHighlight2: ct.Peach(),
		RainbowHighlight3: ct.Yellow(),
		RainbowHighlight4: ct.Green(),
		RainbowHighlight5: ct.Sapphire(),
		RainbowHighlight6: ct.Lavender(),

		DiffHeader:      ct.Blue(),
		IndexMetadata:   ct.Overlay2(),
		FilePathMarkers: ct.Pink(),
		HunkHeader:      ct.Peach(),
		ChangedTextBG:   withOpacity(ct.Blue(), 0.15),
		ChangedLineBG:   withOpacity(ct.Blue(), 0.20),
		InsertedTextBG:  withOpacity(ct.Green(), 0.15),
		InsertedLineBG:  withOpacity(ct.Green(), 0.20),
		RemovedTextBG:   withOpacity(ct.Red(), 0.15),
		RemovedLineBG:   withOpacity(ct.Red(), 0.20),

		BreakpointIcon:                ct.Red(),
		BreakpointLine:                color.RGBA{R: 0, G: 0, B: 0, A: 0},
		BreakpointLineDuringExecution: withOpacity(ct.Yellow(), 0.15),
	}
}
