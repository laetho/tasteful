package tasteful

// Tokens holds the Tasteful design tokens.
//
// These values are the source of truth for the Tasteful theme. They are
// mirrored in Go by the theme package. Light/dark values follow
// the design language.
Tokens: {
	colors: {
		background: #Color & {
			name:        "background"
			light:       "#FFFFFF"
			dark:        "#121212"
			description: "Application canvas / window background."
		}
		surface: #Color & {
			name:        "surface"
			light:       "#E6E6EF"
			dark:        "#34333D"
			description: "Default card / panel surface color."
		}
		surfaceVariant: #Color & {
			name:        "surfaceVariant"
			light:       "#F4F4F8"
			dark:        "#34333D"
			description: "Subtle surface for controls and secondary panels."
		}
		surfaceHover: #Color & {
			name:        "surfaceHover"
			light:       "#ECECF4"
			dark:        "#34333D"
			description: "Hover state for rows and list items."
		}
		cardHover: #Color & {
			name:        "cardHover"
			light:       "#D9D9E5"
			dark:        "#3F3E4C"
			description: "Hover state for cards."
		}
		text: #Color & {
			name:        "text"
			light:       "#1B1B1F"
			dark:        "#E3E3E8"
			description: "Primary text / icon color on surfaces."
		}
		textSecondary: #Color & {
			name:        "textSecondary"
			light:       "#5C5C5C"
			dark:        "#B8B8B8"
			description: "Muted secondary text color."
		}
		accent: #Color & {
			name:        "accent"
			light:       "#6965DB"
			dark:        "#A8A5FF"
			description: "Primary brand color (violet)."
		}
		accentStrong: #Color & {
			name:        "accentStrong"
			light:       "#5B57D1"
			dark:        "#BEB9FF"
			description: "Darker/lighter accent for emphasis and active states."
		}
		accentText: #Color & {
			name:        "accentText"
			light:       "#FFFFFF"
			dark:        "#121212"
			description: "Foreground color rendered on top of accent."
		}
		rowSelected: #Color & {
			name:        "rowSelected"
			light:       "#D7D5FF"
			dark:        "#48467A"
			description: "Background of a selected row / tree item."
		}
		rowSelectedText: #Color & {
			name:        "rowSelectedText"
			light:       "#030064"
			dark:        "#E0DFFF"
			description: "Foreground color of a selected row."
		}
		danger: #Color & {
			name:        "danger"
			light:       "#C92A2A"
			dark:        "#FFA8A5"
			description: "Error / destructive color."
		}
		dangerBg: #Color & {
			name:        "dangerBg"
			light:       "#FFF0F0"
			dark:        "#FFA8A51F"
			description: "Tinted background for danger surfaces."
		}
		dangerBorder: #Color & {
			name:        "dangerBorder"
			light:       "#D98B84E6"
			dark:        "#FFA8A566"
			description: "Border color of danger surfaces."
		}
		inputBg: #Color & {
			name:        "inputBg"
			light:       "#0000000A"
			dark:        "#1A1A1E"
			description: "Background of text inputs."
		}
		inputBorder: #Color & {
			name:        "inputBorder"
			light:       "#0000002E"
			dark:        "#FFFFFF2E"
			description: "Border color of text inputs."
		}
		controlBg: #Color & {
			name:        "controlBg"
			light:       "#F4F4F8"
			dark:        "#34333D"
			description: "Background of interactive controls (segmented, etc.)."
		}
		modalBg: #Color & {
			name:        "modalBg"
			light:       "#FFFFFF"
			dark:        "#232329"
			description: "Background of modal dialogs."
		}
		divider: #Color & {
			name:        "divider"
			light:       "#00000021"
			dark:        "#3D3C48"
			description: "Color of thin separators."
		}
		switchOff: #Color & {
			name:        "switchOff"
			light:       "#00000052"
			dark:        "#131316"
			description: "Track color of an off switch."
		}
		switchThumb: #Color & {
			name:        "switchThumb"
			light:       "#FFFFFF"
			dark:        "#E3E3E8"
			description: "Knob color of an off switch."
		}
		chrome: #Color & {
			name:        "chrome"
			light:       "#FFFFFF"
			dark:        "#232329"
			description: "Background of application chrome: sidebars, rails and window frames."
		}
		backdrop: #Color & {
			name:        "backdrop"
			light:       "#00000059"
			dark:        "#00000080"
			description: "Scrim behind modal dialogs."
		}
		thumbnailBorder: #Color & {
			name:        "thumbnailBorder"
			light:       "#00000026"
			dark:        "#FFFFFF33"
			description: "Border around thumbnails and previews."
		}
		framePurple: #Color & {
			name:        "framePurple"
			light:       "#7048E8"
			dark:        "#9775FA"
			description: "Accent used for slide framing handles."
		}
		framePurpleSoft: #Color & {
			name:        "framePurpleSoft"
			light:       "#7048E81F"
			dark:        "#9775FA29"
			description: "Tinted background for slide frames."
		}
		syncOK: #Color & {
			name:        "syncOK"
			light:       "#2B8A3E"
			dark:        "#2F9E44"
			description: "Healthy sync status."
		}
		syncBusy: #Color & {
			name:        "syncBusy"
			light:       "#B45309"
			dark:        "#F59F00"
			description: "Busy / in-progress sync status."
		}
		syncError: #Color & {
			name:        "syncError"
			light:       "#C92A2A"
			dark:        "#E03131"
			description: "Failed sync status."
		}
	}

	radii: {
		none: #Token & {name: "none", light: "0", dark: "0", description: "Sharp corners."}
		xs:   #Token & {name: "xs", light: "4", dark: "4", description: "Chips, small controls."}
		s:    #Token & {name: "s", light: "6", dark: "6", description: "Buttons, inputs."}
		m:    #Token & {name: "m", light: "8", dark: "8", description: "Cards, list rows."}
		l:    #Token & {name: "l", light: "12", dark: "12", description: "Modals, dialogs."}
		xl:   #Token & {name: "xl", light: "16", dark: "16", description: "Sheets."}
		xxl:  #Token & {name: "xxl", light: "24", dark: "24", description: "Floating surfaces."}
		full: #Token & {name: "full", light: "9999", dark: "9999", description: "Pills, circles."}
	}

	typography: {
		fontFamily: "Assistant"
		baseSize:   13
		sizes: {
			eyebrow:    #Size & {name: "eyebrow", value: 10, description: "Uppercase section label."}
			hint:       #Size & {name: "hint", value: 11, description: "Helper and hint text."}
			secondary:  #Size & {name: "secondary", value: 12, description: "Secondary body text."}
			panelTitle: #Size & {name: "panelTitle", value: 16, description: "Side-panel and dialog titles."}
			heading:    #Size & {name: "heading", value: 20, description: "Page-level headings."}
		}
		eyebrowTracking: 0.4
		disabledOpacity: 0.4
	}

	motion: {
		fast:   #Duration & {name: "fast", value: "120ms", description: "Colour, opacity and border transitions; sliding switch knob."}
		medium: #Duration & {name: "medium", value: "150ms", description: "Rotation and reveal transitions, such as a chevron."}
	}

	spacing: {
		xxs: #Token & {name: "xxs", light: "2", dark: "2"}
		xs:  #Token & {name: "xs", light: "4", dark: "4"}
		s:   #Token & {name: "s", light: "8", dark: "8"}
		m:   #Token & {name: "m", light: "16", dark: "16"}
		l:   #Token & {name: "l", light: "24", dark: "24"}
		xl:  #Token & {name: "xl", light: "32", dark: "32"}
		xxl: #Token & {name: "xxl", light: "48", dark: "48"}
		xxxl: #Token & {name: "xxxl", light: "64", dark: "64"}
	}
}
