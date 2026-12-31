package theme

import "image/color"

// https://catppuccin.com/palette/

type catppuccinTheme struct {
	Rosewater color.RGBA
	Flamingo  color.RGBA
	Pink      color.RGBA
	Mauve     color.RGBA
	Red       color.RGBA
	Maroon    color.RGBA
	Peach     color.RGBA
	Yellow    color.RGBA
	Green     color.RGBA
	Teal      color.RGBA
	Sky       color.RGBA
	Sapphire  color.RGBA
	Blue      color.RGBA
	Lavender  color.RGBA
	Text      color.RGBA
	Subtext1  color.RGBA
	Subtext0  color.RGBA
	Overlay2  color.RGBA
	Overlay1  color.RGBA
	Overlay0  color.RGBA
	Surface2  color.RGBA
	Surface1  color.RGBA
	Surface0  color.RGBA
	Base      color.RGBA
	Mantle    color.RGBA
	Crust     color.RGBA
}

func NewMochaCatppuccinTheme() catppuccinTheme {
	return catppuccinTheme{
		Rosewater: color.RGBA{R: 245, G: 224, B: 220, A: 255},
		Flamingo:  color.RGBA{R: 242, G: 205, B: 205, A: 255},
		Pink:      color.RGBA{R: 245, G: 194, B: 231, A: 255},
		Mauve:     color.RGBA{R: 203, G: 166, B: 247, A: 255},
		Red:       color.RGBA{R: 243, G: 139, B: 168, A: 255},
		Maroon:    color.RGBA{R: 235, G: 160, B: 172, A: 255},
		Peach:     color.RGBA{R: 250, G: 179, B: 135, A: 255},
		Yellow:    color.RGBA{R: 249, G: 226, B: 175, A: 255},
		Green:     color.RGBA{R: 166, G: 227, B: 161, A: 255},
		Teal:      color.RGBA{R: 148, G: 226, B: 213, A: 255},
		Sky:       color.RGBA{R: 137, G: 220, B: 235, A: 255},
		Sapphire:  color.RGBA{R: 116, G: 199, B: 236, A: 255},
		Blue:      color.RGBA{R: 137, G: 180, B: 250, A: 255},
		Lavender:  color.RGBA{R: 180, G: 190, B: 254, A: 255},
		Text:      color.RGBA{R: 205, G: 214, B: 244, A: 255},
		Subtext1:  color.RGBA{R: 186, G: 194, B: 222, A: 255},
		Subtext0:  color.RGBA{R: 166, G: 173, B: 200, A: 255},
		Overlay2:  color.RGBA{R: 147, G: 153, B: 178, A: 255},
		Overlay1:  color.RGBA{R: 127, G: 132, B: 156, A: 255},
		Overlay0:  color.RGBA{R: 108, G: 112, B: 134, A: 255},
		Surface2:  color.RGBA{R: 88, G: 91, B: 112, A: 255},
		Surface1:  color.RGBA{R: 69, G: 71, B: 90, A: 255},
		Surface0:  color.RGBA{R: 49, G: 50, B: 68, A: 255},
		Base:      color.RGBA{R: 30, G: 30, B: 46, A: 255},
		Mantle:    color.RGBA{R: 24, G: 24, B: 37, A: 255},
		Crust:     color.RGBA{R: 17, G: 17, B: 27, A: 255},
	}
}

func NewLatteCatppuccinTheme() catppuccinTheme {
	return catppuccinTheme{
		Rosewater: color.RGBA{R: 220, G: 138, B: 120, A: 255},
		Flamingo:  color.RGBA{R: 221, G: 120, B: 120, A: 255},
		Pink:      color.RGBA{R: 234, G: 118, B: 203, A: 255},
		Mauve:     color.RGBA{R: 136, G: 57, B: 239, A: 255},
		Red:       color.RGBA{R: 210, G: 15, B: 57, A: 255},
		Maroon:    color.RGBA{R: 230, G: 69, B: 83, A: 255},
		Peach:     color.RGBA{R: 254, G: 100, B: 11, A: 255},
		Yellow:    color.RGBA{R: 223, G: 142, B: 29, A: 255},
		Green:     color.RGBA{R: 64, G: 160, B: 43, A: 255},
		Teal:      color.RGBA{R: 23, G: 146, B: 153, A: 255},
		Sky:       color.RGBA{R: 4, G: 165, B: 229, A: 255},
		Sapphire:  color.RGBA{R: 32, G: 159, B: 181, A: 255},
		Blue:      color.RGBA{R: 30, G: 102, B: 245, A: 255},
		Lavender:  color.RGBA{R: 114, G: 135, B: 253, A: 255},
		Text:      color.RGBA{R: 76, G: 79, B: 105, A: 255},
		Subtext1:  color.RGBA{R: 92, G: 95, B: 119, A: 255},
		Subtext0:  color.RGBA{R: 108, G: 111, B: 133, A: 255},
		Overlay2:  color.RGBA{R: 124, G: 127, B: 147, A: 255},
		Overlay1:  color.RGBA{R: 140, G: 143, B: 161, A: 255},
		Overlay0:  color.RGBA{R: 156, G: 160, B: 176, A: 255},
		Surface2:  color.RGBA{R: 172, G: 176, B: 190, A: 255},
		Surface1:  color.RGBA{R: 188, G: 192, B: 204, A: 255},
		Surface0:  color.RGBA{R: 204, G: 208, B: 218, A: 255},
		Base:      color.RGBA{R: 239, G: 241, B: 245, A: 255},
		Mantle:    color.RGBA{R: 230, G: 233, B: 239, A: 255},
		Crust:     color.RGBA{R: 220, G: 224, B: 232, A: 255},
	}
}
