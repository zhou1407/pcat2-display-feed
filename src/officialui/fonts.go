package officialui

// buildFontTable returns the name→font mapping the display templates address
// by their "font" field, rooted at the given assets prefix.
//
// It is a function rather than a literal inside main() so tests can build the
// same table against a local assets/ dir: a test that copied the literal would
// silently miss any font added later, and an element asking for the missing
// name renders as nothing at all rather than failing loudly.
func buildFontTable(prefix string) map[string]FontConfig {
	orbitron := func(weight string, size float64) FontConfig {
		return FontConfig{
			FontPath: prefix + "/assets/fonts/Orbitron-" + weight + ".ttf",
			FontSize: size,
		}
	}
	return map[string]FontConfig{
		"clock":     orbitron("Medium", 20),
		"clockBold": orbitron("ExtraBold", 17),
		"reg":       orbitron("ExtraBold", 18),
		"big":       orbitron("ExtraBold", 25),
		"unit":      orbitron("Medium", 15),
		"tiny":      orbitron("Regular", 12),
		"micro":     orbitron("Regular", 10),
		"thin":      orbitron("Regular", 18),
		"huge":      orbitron("ExtraBold", 34),
		"gigantic":  orbitron("ExtraBold", 48),
		// One step above gigantic, for the GPS page's speed readout. Sized so
		// three digits ("188") still fit the 172px panel now that the km/h
		// unit is gone from the layout.
		"colossal": orbitron("ExtraBold", 62),
		// Chinese font variants
		"unit_cjk": {FontPath: prefix + "/assets/fonts/NotoSansMonoCJK-VF.ttf.ttc", FontSize: 15},
	}
}
