package component

import (
	"github.com/gogpu/ui/core/stripe"

	"github.com/laetho/tasteful/theme"
)

// Stripe creates a stripe toolbar styled with the Tasteful design language.
//
// theme may be nil to use the default (light) Tasteful palette. The
// Tasteful StripePainter is installed as the default; a PainterOpt in
// opts overrides it.
func Stripe(theme *tasteful.Theme, opts ...stripe.Option) *stripe.Widget {
	painter := tasteful.StripePainter{Theme: theme}
	opts = append([]stripe.Option{stripe.PainterOpt(painter)}, opts...)
	return stripe.New(opts...)
}
