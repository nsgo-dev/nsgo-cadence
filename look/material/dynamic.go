package material

import "github.com/nsgo-dev/nsgo/core"

// themeIn is the look's theme in the device's dynamic colors, Material
// You's, when it has them, and in Material 3's baseline scheme
// otherwise. Habits keep their own colors, which a user chose.
func themeIn(d core.DynamicColors, ok bool) *core.Theme {
	if !ok {
		return theme()
	}
	t := theme().Clone()
	schemed(&t.Light, d.Light, d.Dark.Primary)
	schemed(&t.Dark, d.Dark, d.Dark.PrimaryContainer)
	return t
}

// schemed sets p's roles from s, one appearance's scheme, and the quiet
// columns of a chart to muted, a tone of the primary the scheme lacks.
func schemed(p *core.Palette, s core.ColorScheme, muted core.Color) {
	pressed := s.OnPrimary.Faded(0.12).Over(s.Primary)
	p.Background, p.Surface = s.Surface, s.SurfaceContainer
	p.SurfaceHover, p.SurfacePressed = s.SurfaceContainerHigh, s.SurfaceContainerHighest
	p.Border, p.Text, p.TextMuted = s.OutlineVariant, s.OnSurface, s.OnSurfaceVariant
	p.Accent, p.AccentHover, p.AccentPressed, p.AccentText = s.Primary, s.Primary, pressed, s.OnPrimary
	p.Focus, p.Selection = s.Primary, s.Primary.Faded(0.3)
	for name, c := range map[string]core.Color{
		"primary": s.Primary, "onPrimary": s.OnPrimary, "primaryContainer": s.PrimaryContainer, "onPrimaryContainer": s.OnPrimaryContainer,
		"secondary": s.Secondary, "secondaryContainer": s.SecondaryContainer, "onSecondaryContainer": s.OnSecondaryContainer,
		"tertiaryContainer": s.TertiaryContainer, "onTertiaryContainer": s.OnTertiaryContainer,
		"onSurface": s.OnSurface, "onSurfaceVariant": s.OnSurfaceVariant, "outline": s.Outline, "outlineVariant": s.OutlineVariant,
		"surfaceContainerLowest": s.SurfaceContainerLowest, "surfaceContainerLow": s.SurfaceContainerLow, "surfaceContainer": s.SurfaceContainer,
		"surfaceContainerHigh": s.SurfaceContainerHigh, "surfaceContainerHighest": s.SurfaceContainerHighest,
		"chartMuted":       muted,
		"tabBarBackground": s.SurfaceContainer, "tabBarIdle": s.OnSurfaceVariant, "tabBarSelected": s.OnSecondaryContainer, "tabBarIndicator": s.SecondaryContainer,
		"switchTrackOff": s.SurfaceContainerHighest, "switchThumbOff": s.Outline,
	} {
		p.SetColor(name, c)
	}
}
