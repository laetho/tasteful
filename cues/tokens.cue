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
			light:       "#FBFBF9"
			dark:        "#0B0E12"
			description: "Application canvas / window background."
		}
		surface: #Color & {
			name:        "surface"
			light:       "#EEEEEE"
			dark:        "#1F2124"
			description: "Default card / panel surface color. Oxide neutral-1100 / neutral-200."
		}
		surfaceVariant: #Color & {
			name:        "surfaceVariant"
			light:       "#F7F7F7"
			dark:        "#1F2124"
			description: "Subtle surface for controls and secondary panels. Oxide neutral-1200 / neutral-200."
		}
		surfaceHover: #Color & {
			name:        "surfaceHover"
			light:       "#EEEEEE"
			dark:        "#303235"
			description: "Hover state for rows and list items. Oxide neutral-1100 / neutral-300."
		}
		cardHover: #Color & {
			name:        "cardHover"
			light:       "#E6E6E6"
			dark:        "#303235"
			description: "Hover state for cards. Oxide neutral-1000 / neutral-300."
		}
		text: #Color & {
			name:        "text"
			light:       "#1B1B19"
			dark:        "#DEDEDE"
			description: "Primary text / icon color on surfaces."
		}
		textSecondary: #Color & {
			name:        "textSecondary"
			light:       "#6A6A63"
			dark:        "#A3A4A5"
			description: "Muted secondary text color. Oxide neutral-700."
		}
		accent: #Color & {
			name:        "accent"
			light:       "#1F5F4A"
			dark:        "#8FD3B8"
			description: "Primary brand color (Dramasearch green)."
		}
		accentStrong: #Color & {
			name:        "accentStrong"
			light:       "#174A3A"
			dark:        "#A3EFCB"
			description: "Darker/lighter accent for emphasis and active states. Oxide green-1100 in dark."
		}
		accentText: #Color & {
			name:        "accentText"
			light:       "#FFFFFF"
			dark:        "#0B0E12"
			description: "Foreground color rendered on top of accent."
		}
		rowSelected: #Color & {
			name:        "rowSelected"
			light:       "#EAF2EE"
			dark:        "#1C2621"
			description: "Background of a selected row / tree item."
		}
		rowSelectedText: #Color & {
			name:        "rowSelectedText"
			light:       "#123B2E"
			dark:        "#DEF5E9"
			description: "Foreground color of a selected row. Oxide green-1300 in dark."
		}
		danger: #Color & {
			name:        "danger"
			light:       "#97373B"
			dark:        "#FF6785"
			description: "Error / destructive color. Oxide red-500 / red-800."
		}
		dangerBg: #Color & {
			name:        "dangerBg"
			light:       "#FFE8EA"
			dark:        "#FF67851F"
			description: "Tinted background for danger surfaces. Oxide red-1300, or red-800 at 0.12 in dark."
		}
		dangerBorder: #Color & {
			name:        "dangerBorder"
			light:       "#BC495399"
			dark:        "#FF678566"
			description: "Border color of danger surfaces. Oxide red-600 at 0.6, or red-800 at 0.4 in dark."
		}
		inputBg: #Color & {
			name:        "inputBg"
			light:       "#00000008"
			dark:        "#181A1D"
			description: "Background of text inputs. Oxide neutral-100 in dark."
		}
		inputBorder: #Color & {
			name:        "inputBorder"
			light:       "#00000080"
			dark:        "#818284"
			description: "Border color of text inputs. Tuned to ≥3:1 against the input surface (WCAG 1.4.11). Oxide neutral-600 in dark."
		}
		controlBg: #Color & {
			name:        "controlBg"
			light:       "#F7F7F7"
			dark:        "#1F2124"
			description: "Background of interactive controls (segmented, etc.)."
		}
		modalBg: #Color & {
			name:        "modalBg"
			light:       "#FDFDFD"
			dark:        "#131519"
			description: "Background of modal dialogs. Oxide neutral-1300 / neutral-50."
		}
		divider: #Color & {
			name:        "divider"
			light:       "#E4E3DC"
			dark:        "#303235"
			description: "Color of thin separators. Oxide neutral-300 in dark."
		}
		switchOff: #Color & {
			name:        "switchOff"
			light:       "#00000052"
			dark:        "#131519"
			description: "Track color of an off switch. Oxide neutral-50 in dark."
		}
		switchThumb: #Color & {
			name:        "switchThumb"
			light:       "#FFFFFF"
			dark:        "#E3E3E8"
			description: "Knob color of an off switch."
		}
		chrome: #Color & {
			name:        "chrome"
			light:       "#FBFBF9"
			dark:        "#131519"
			description: "Background of application chrome: sidebars, rails and window frames. Oxide neutral-50 in dark."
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
			light:       "#8F5CAD"
			dark:        "#C58AFF"
			description: "Accent used for slide framing handles. Oxide purple-600 / purple-800."
		}
		framePurpleSoft: #Color & {
			name:        "framePurpleSoft"
			light:       "#8F5CAD1F"
			dark:        "#C58AFF29"
			description: "Tinted background for slide frames. Oxide purple at 0.12 light / 0.16 dark."
		}
		syncOK: #Color & {
			name:        "syncOK"
			light:       "#007455"
			dark:        "#00D892"
			description: "Healthy sync status. Oxide green-500 / green-800."
		}
		syncBusy: #Color & {
			name:        "syncBusy"
			light:       "#9A6C00"
			dark:        "#FEBB55"
			description: "Busy / in-progress sync status. Oxide yellow-600 / yellow-800."
		}
		syncError: #Color & {
			name:        "syncError"
			light:       "#97373B"
			dark:        "#FF6785"
			description: "Failed sync status. Oxide red-500 / red-800."
		}
	}

	radii: {
		none: #Token & {name: "none", light: "0", dark: "0", description: "Sharp corners."}
		xs:   #Token & {name: "xs", light: "4", dark: "4", description: "Small controls, close buttons."}
		s:    #Token & {name: "s", light: "6", dark: "6", description: "Buttons, inputs."}
		m:    #Token & {name: "m", light: "8", dark: "8", description: "Cards, list rows."}
		l:    #Token & {name: "l", light: "12", dark: "12", description: "Modals, dialogs."}
		xl:   #Token & {name: "xl", light: "16", dark: "16", description: "Sheets."}
		xxl:  #Token & {name: "xxl", light: "24", dark: "24", description: "Floating surfaces."}
		full: #Token & {name: "full", light: "9999", dark: "9999", description: "Pills, circles; chips, tags and badges."}
	}

	typography: {
		fontFamily: "Assistant"
		baseSize:   13
		sizes: {
			eyebrow:    #Size & {name: "eyebrow", value: 10, description: "Uppercase section label."}
			hint:       #Size & {name: "hint", value: 11, description: "Helper and hint text."}
			secondary:  #Size & {name: "secondary", value: 12, description: "Secondary body text."}
			body:       #Size & {name: "body", value: 13, description: "Base body text."}
			title:      #Size & {name: "title", value: 14, description: "Card and section titles."}
			panelTitle: #Size & {name: "panelTitle", value: 16, description: "Side-panel titles (and the button large step)."}
			dialogTitle: #Size & {name: "dialogTitle", value: 18, description: "Modal dialogue titles."}
			heading:    #Size & {name: "heading", value: 20, description: "Page-level headings."}
			pageTitle:  #Size & {name: "pageTitle", value: 24, description: "Page-header titles, one step above heading so a title balances the header actions; pair with a compact action button."}
		}
		eyebrowTracking: 0.4
		disabledOpacity: 0.4
	}

	motion: {
		fast:   #Duration & {name: "fast", value: "120ms", description: "Colour, opacity and border transitions; sliding switch knob."}
		medium: #Duration & {name: "medium", value: "150ms", description: "Rotation, reveal and panel-size transitions, such as a chevron or a collapsing sidebar."}
		loop:   #Duration & {name: "loop", value: "900ms", description: "Period of continuous, repeating indicators: a spinner's dot cycle and a busy status dot's pulse."}
	}

	spacing: {
		xxs: #Token & {name: "xxs", light: "2", dark: "2"}
		xs:  #Token & {name: "xs", light: "4", dark: "4"}
		xsm: #Token & {name: "xsm", light: "6", dark: "6", description: "Between xs and s, as sm sits between s and m."}
		s:   #Token & {name: "s", light: "8", dark: "8"}
		sm:  #Token & {name: "sm", light: "12", dark: "12"}
		m:   #Token & {name: "m", light: "16", dark: "16"}
		l:   #Token & {name: "l", light: "24", dark: "24"}
		xl:  #Token & {name: "xl", light: "32", dark: "32"}
		xxl: #Token & {name: "xxl", light: "48", dark: "48"}
		xxxl: #Token & {name: "xxxl", light: "64", dark: "64"}
	}

	control: {
		height: #Token & {
			name:        "height"
			light:       "32"
			dark:        "32"
			description: "Standard control height: buttons and inputs."
		}
	}

	// Focus-ring tokens shared by every interactive control. Painters draw
	// their keyboard ring with the same width and outward offset, so it reads
	// consistently across components.
	focus: {
		ringWidth:  2
		ringOffset: 2
	}

	// Interaction-state opacity tokens, applied on top of a base color with
	// widget.Color.WithAlpha. Every component shares one set of state layers.
	opacity: {
		hover:       0.08
		selected:    0.12
		pressed:     0.16
		disabledBg:  0.12
		disabledFg:  0.38
		focusRing:   0.70
		rowHover:    0.04
		subtle:      0.06
		divider:     0.12
	}

	// Elevation drop-shadow specs for floating surfaces. The app-wide shadow
	// stack lives in the theme (theme.DefaultShadowsLight/Dark); overlay is the
	// shadow that popovers and menus draw directly.
	elevation: {
		overlay: {
			offsetX: 1
			offsetY: 2
			blur:    4
		}
	}
}
