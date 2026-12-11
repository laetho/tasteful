//go:build js && wasm

package main

import "log"

// renderImages is unavailable in the browser build: the offscreen PNG renderer
// needs the native gg accelerator, which the wasm backend does not provide.
// The browser build runs the interactive app instead.
func renderImages(opts renderOptions) {
	log.Print("-images is not available in the browser build; open index.html to run the showcase")
}
