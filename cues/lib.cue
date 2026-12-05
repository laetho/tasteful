// Package tasteful defines the schema for the Tasteful design system metadata.
//
// This schema is the source of truth for design tokens and component
// documentation. Tokens and component metadata are declared in CUE, then
// rendered to documentation and an agent skill by cmd/gendocs.
package tasteful

// #Color is a single named color with light and dark hex values.
#Color: {
	// name is the semantic role (e.g. "accent", "surface").
	name: string
	// light is the hex value used in light mode (0xRRGGBB).
	light: string
	// dark is the hex value used in dark mode (0xRRGGBB).
	dark: string
	// description explains the role.
	description?: string
}

// #Token is a generic design token (color, radius, spacing, etc.).
#Token: {
	name: string
	light: string
	dark: string
	description?: string
}

// #Size is a font size token, in logical pixels.
#Size: {
	name: string
	// value is the size in logical pixels (sp).
	value: number
	// description explains where the size is used.
	description?: string
}

// #Duration is a motion timing token.
#Duration: {
	name: string
	// value is the duration, e.g. "120ms".
	value: string
	// description explains what the timing applies to.
	description?: string
}

// #PropValue is a valid value for an enum prop.
#PropValue: string | bool | number

// #Prop describes a single component property.
#Prop: {
	// type is the prop value type.
	type: "string" | "number" | "boolean" | "enum" | "any"
	// optional indicates whether the prop may be omitted.
	optional: bool
	// values lists the allowed values for enum props.
	values?: [...#PropValue]
	// description explains the prop.
	description?: string
}

// #Component describes a Tasteful component.
#Component: {
	// name is the component identifier (e.g. "button").
	name: string
	// tag is the widget package tag (e.g. "button").
	tag: string
	// painter is the Go painter type that styles the component.
	painter: string
	// package is the import path of the widget package.
	package?: string
	// props describes the component's configurable properties.
	props: [string]: #Prop
}

// #DocSection is a titled block of documentation.
#DocSection: {
	heading: string
	body: string
}

// #DocBlock is the documentation for a single component.
#DocBlock: {
	title: string
	summary?: string
	sections?: [...#DocSection]
}
