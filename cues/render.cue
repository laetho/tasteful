package tasteful

// Render is the top-level structure evaluated by cmd/gendocs. It bundles
// the tokens, component registry, and docs into a single JSON document
// that the Go generator parses.
//
// Evaluate with:
//
//	cue eval -e Render ./cues --out json
Render: {
	tokens:     Tokens
	components: Components
	docs:       Docs
	guide:      Guide
}
