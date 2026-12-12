# Tasteful UX plan

Planned work on the Tasteful component library, from a design pass on
2026-12-11: a visual review of the showcase (`cmd/demo`, light and dark, at
660px and 420px wide), a code read of the painters and components, and the
layout bugs found while reviewing Dramallama, the main consumer.

Status: `[x]` done, `[ ]` planned. "Verify" items were seen in renders but
the cause is not confirmed yet; reproduce before fixing.

## Done in this pass

- [x] **ScrollArea** (`component/scrollarea.go`): vertical scroll region for
      sidebars, pages, panels and transcripts. Reserves a stable scrollbar
      gutter (the core scroll view draws its bar *inside* the viewport, over
      content, and takes clicks first), keeps the offset in an external signal
      so it survives tree rebuilds, clamps a stale offset after content
      shrinks, and can follow the end of growing content.
- [x] **PanelSplit** (`component/panelsplit.go`): sidebar/inspector split
      that keeps one pane at a pixel size across window resizes, enforces
      both minimum sizes at layout time (the core split view only enforces
      them while dragging) and writes divider drags back to a size signal.
- [x] **Flow** (`component/flow.go`): wrapping row layout; `primitives` has
      no wrap. Used for chip rows, filter bars and toolbars that were clipped
      at narrow widths.
- [x] **ChipGroup** (`component/chipgroup.go`): wrapping single-choice chips
      for filters and section lists too long for `Segmented`; radio-group a11y.
- [x] **SplitViewPainter**: a 1px hairline at rest; tinted band and grip only
      on hover/drag. The grip was always drawn in accent at the vertical
      centre of the full split, so it moved between screens and read as a
      floating ellipse.
- [x] `tasteful.ScrollbarGutter` for aligning fixed content with a scroll
      area, and Go spacing constants (`SpaceXXS` … `SpaceXXXL`) mirroring the
      spacing tokens that existed only in `cues/tokens.cue`.
- [x] CUE metadata, generated docs, smoke tests, unit tests (layout, drag,
      rebuild persistence, wrapping, a11y) and demo cards for all four.
- [x] **PopupMenu** (`component/popupmenu.go`): a Tasteful-owned overlay menu
      for the project-actions pattern (actions with icons/checks and shortcuts,
      section headers, separators). `tasteful.Dropdown` still wraps the gogpu/ui
      core dropdown — whose menuWidget discards `MouseLeave` (a hover highlight
      sticks after the pointer leaves) and highlights disabled items — so
      `PopupMenu` is the fixed menu: hover only highlights enabled actions and
      clears on leave, disabled items and headers never highlight, and
      Up/Down skip non-actions (with wrap). Open/highlight state is owned by
      the overlay, so it survives widget-tree rebuilds.
- [x] **Select** (`component/select.go`): a single-choice picker whose trigger
      matches TextField/Dropdown (height, border, radius, padding, label font,
      trailing chevron) and whose menu is a Tasteful `PopupMenu` — the selected
      option is checked, highlighted and scrolled into view, the menu closes on
      select/Escape/outside click and returns focus to the trigger. Selection is
      app-owned via `SelectSelected` (survives rebuilds); the open menu lives on
      the overlay. It is the **recommended replacement for `tasteful.Dropdown`**,
      which still wraps the gogpu/ui core dropdown. Trigger keyboard:
      Enter/Space/ArrowDown/ArrowUp open the menu (WAI-ARIA select-only
      combobox); the value changes only by choosing in the open menu.
      `PopupMenu` has no type-ahead, so Select does not either.

## Tokens

- [x] **Spacing scale** — add `sm: 12` (`SpaceSM`) so 6px insets map to `S`
      (8, ±2px, visually safe) and 12px doesn't fall through to `M` (16).
      Root painters' padding/gap/inset literals now reference `Space*` steps;
      `TestNoSpacingLiteralConstants` fails on new spacing literals.
- [x] **Focus ring** — shared `FocusRingWidth`/`FocusRingOffset` (both 2;
      every painter already agreed on these values). Root painters use the
      tokens instead of per-file `focusRingOffset`/`focusRingStrokeWidth`;
      `TestNoFocusRingLiteralConstants` guards it.
- [x] **Interaction-state opacity** — `Opacity*` tokens in `state.go`
      (`hover 0.08`, `selected/disabledBg 0.12`, `disabledFg 0.38`,
      `focusRing 0.7`, `rowHover 0.04`, `pressed 0.16`, …). Root painters pass
      them to `WithAlpha` (values unchanged);
      `TestNoStateOpacityLiterals` fails on literal alpha calls.
- [x] **Elevation** — `ShadowSpec{OffsetX,OffsetY,Blur}` + shared
      `ElevationOverlay` token (`{1,2,4}`) in `elevation.go` + CUE, used by the
      popover and menu painters (both floating overlays). The app-wide shadow
      stack stays in `theme.go` (`DefaultShadowsLight`/`Dark`); popover/menu
      shadow *colours* remain theme colours. Menu's offset moved from `(2,2)`
      to `(1,2)` (popover's), its only visible change; blur stays nominal (the
      renderer draws a hard offset rect). `TestNoShadowOffsetLiteralConstants`
      guards it.


## Follow-up fixes (visual review)

Items from the 420px light / 660px dark review, all fixed in the working tree:

- [x] Segmented truncation: a shortened label always keeps its ellipsis (the
      "Week"→"We" bare-prefix case). Regression test
      `TestSegmentedTruncatedLabelsAlwaysIndicate`.
- [x] Eyebrow letter-spacing: glyphs are drawn at a uniform per-glyph advance
      (kerning ignored), so "SYNC STATE" no longer reads as "SYNC ST ATE".
      New `component/eyebrow_test.go` (monotonic x, constant spacing).
- [x] EmptyState action: clamped to the available width; a wrapping action
      grows in height instead of clipping
      (`TestEmptyStateActionFitsAvailableWidth`,
      `TestEmptyStateActionWrapsAtNarrowWidth`).
- [x] Surface: children now get the full content width (`CrossAxisStretch`),
      so wrapping body text breaks at the surface edge.
- [x] SideNav: verified not a bug — the collapsed icon rail and its badge sit
      inside the card, and the expanded nav has no stray icon-only pill.
- [x] Disabled TextField/Dropdown outline: uses the normal `InputBorder` when
      disabled instead of the near-invisible `DisabledFg` on dark.
- [x] Demo: long body text uses `Paragraph` (Dialog, Popover/Tooltip static
      bodies, Surface bodies, Field hint/error); Toolbar uses `Flow`; Docking
      side panels drop the close button so titles fit at 420px; ListView,
      Radio·states and Tabs·states cards render fully.

## P0 — Rendering bugs

- [x] **LineChart is near-black in both themes** — confirmed: the core chart
      pre-fills `background`/`gridColor` with dark defaults, so the painter's
      theme fallback never ran. `component.LineChart` now seeds the theme's
      surface and divider colours (caller options still win). Test added:
      `TestLineChartBackgroundFromTheme` / `TestLineChartBackgroundOverride`.
- [x] ~~Divider card shows a tiny red mark~~ — verified not a layout bug:
      dividers fill the full width. The default rule is invisible on dark
      cards because dark `Divider` (#3D3C48) ≈ dark `Surface` (#34333D); fixed
      by the dark-contrast item in P1.
- [x] **RichText bugs** (found in code): word tokens dropped the run's
      `Color`/`HasColor`, `\n` was treated as a space, and a nil theme
      panicked. Fixed in `richtext.go` (tokens copy the run, newline is a hard
      break, nil theme falls back to `Light()`); tests added:
      `TestRichTextTokensKeepColorAfterWrap`, `TestRichTextNewlineBreaksKeepBlankLines`,
      `TestRichTextLongWordSplits`, `TestRichTextNilThemeDoesNotPanic`.
- [x] **No wrapped-text component**: `primitives.Text` never wraps, so Alert
      and Card body text clip at narrow widths and every consumer hand-rolls
      wrapping (Dramallama's `WrapText` also draws everything bold). Added
      `component.Paragraph` on top of `RichText` and used it in Alert/Card.
- [x] **Alert text** reads "You r changes…" in the error variant (verify:
      glyph/kerning or icon overlap). Alert body uses `primitives.Text`, so
      long messages also clip instead of wrapping; switched to wrapped text.
      The "You r" split did not reproduce at 120–300px with RichText — words
      wrap at word boundaries; "Your" only splits below its own glyph width
      (~30px), not a real card width. Closing/clipping was the real bug.
- [x] **Tag row clips at 420px** in the showcase: the tag card now lays its tags
      out with `component.Flow` so they wrap at narrow widths instead of
      clipping at the card edge.
- [x] **Narrow-width clipping** (verify): at 420px the Segmented card cuts its
      last label ("Previe…") at the card edge, and the flat Card variant's
      subtitle runs past the card instead of wrapping. Segmented now tightens
      padding to `SpaceXS`, then splits width equally and truncates labels with
      an ellipsis when it cannot fit; card body text wraps via `Paragraph`. Hit
      testing (`indexAt`) uses the drawn widths.
- [x] **Dialog, Toolbar and Docking cards render empty** in the static render;
      Popover and Tooltip show only their triggers. Root causes and fixes:
      Dialog draws on the overlay stack (surface only exists after `Show(ctx)`,
      and the offscreen renderer has no `OverlayManager`), so it renders a
      static open dialog surface instead. Toolbar button items had no `Icon`
      and `ShowLabel` was off, so the painter drew nothing; the demo now uses
      `toolbar.TextIconButton` with icons and labels. Docking only had centre
      content (a host with empty edge zones draws just the centre widget); the
      demo docks panels into the left/right/bottom zones so tab bars render.
      Popover/Tooltip content is also overlay-hosted, so a clearly-labelled
      static content box is drawn next to the trigger.

## P1 — Design-language consistency

- [x] ~~One accent treatment in dark mode~~ — verified not a bug: every
      painter uses `c.Accent`/`c.AccentText`, and pixel sampling of the dark
      render finds only the dark accent (#A8A5FF). The review mistook size
      differences for different hues.
- [x] **Dark-mode borders and dividers are too faint**: card borders,
      `Divider`, `TextField` outline, and the new split-view hairline. Raise `Divider`/`InputBorder` contrast in
      `Dark()` (and `cues/tokens.cue`) to at least 3:1 against `Surface` for
      input boundaries (WCAG 1.4.11). `InputBorder` is now 50% (black light,
      white dark) → ≥3:1 on Surface/Background both; `Divider` dark raised
      to `#55545F` → ≥1.5:1 on Surface. Covered by `contrast_test.go`.
- [x] **Radii from tokens only.** Painters hard-code radii (`chipRadius 16`,
      button `defaultRadius 6`, `scrollViewRadius 4`) instead of `Radii()`.
      Chips are full pills while buttons and inputs are 6px; the radii token
      comment says chips use `XS`. Decide the chip shape, then reference
      `Radii()` everywhere and add a test that fails on new radius literals.
      Every root painter now uses `Radii()` steps (button/input `S`, cards
      `M`, dialogs `L`, chips/badges/tags `Full` pill); geometric circle/dot
      radii are named `…R` so `TestNoRadiusLiteralConstants` (no allowlist)
      flags only corner-radius literals. Composition widgets do the same
      (`navItemRadius 6 → Radii().S`, `sectionRowRadius 8 → Radii().M`,
      `stepsRadius 11` renamed `stepsR`, a geometric circle radius), and the
      guard scans `component/` too.
- [x] **TabView double emphasis**: the selected tab gets both a filled
      background and the accent underline. Keep one (underline). Verified the
      painter signals the selected tab only by the accent underline + accent
      text (transparent background), unchanged from an unselected tab.
- [x] **Control heights**: button, text field and dropdown share one height;
      chip, tag and badge are shorter. Define `ControlHeight` (and a compact
      variant) as tokens and use them in painters. Added `ControlHeight` (32,
      `sizes.go` + `cues/tokens.cue`); the button small size uses
      `ControlHeight` (no visual change). `ControlHeightCompact` (24) was
      dropped: no compact control actually sits at 24 — Segmented is 28,
      SectionList rows 32, NavItem 34, switch track 20, badge 18, and
      chips/tags are content-sized — so wiring it would have changed heights.
- [x] **Type scale in use**: the scale exists (`SizeHint` … `SizeHeading`)
      but painters and compositions still pass literals (e.g. `FontSize(12)`,
      `FontSize(13)`, `FontSize(14)` in components and the demo). Add
      `SizeBody`/`SizeTitle` where missing and migrate. Added
      `SizeBody` (13) and `SizeTitle` (14) to `typography.go` + CUE; migrated
      the editable component literals (`breadcrumbs.go` uses `SizeBody`).
      Every root-package `FontSize` constant now maps to the scale
      (`chipFontSize 14 → SizeTitle`, `button 12/14/16 → SizeSecondary /
      SizeBody / SizePanelTitle`, dialog title `18 → SizeDialogTitle`, added
      to `typography.go` + CUE). A `TestNoFontSizeLiteralConstants` guard
      fails on new literal font sizes.
- [ ] **Chip label width** is estimated from the byte length of the label
      (`len(text) * fontSize * ratio` in the core chip), so non-ASCII labels
      get oversized chips and wide glyphs can clip. Measure text in the
      Tasteful chip painter, or upstream a fix. **Upstreamed:** PR
      [gogpu/ui#284](https://github.com/gogpu/ui/pull/284) counts runes in
      chip/button/checkbox/radio/toolbar (badge for consistency); issue
      [gogpu/ui#283](https://github.com/gogpu/ui/issues/283) proposes
      layout-time text measurement. Bump gogpu/ui once they land.

- [x] **PageHeader title is too small for its actions.** The title is
      `SizePageTitle` (24, bold) and the subtitle `SizeBody` (13), and header
      actions are small buttons (32px, `ControlHeight`), so the title now
      balances the actions. Added `SizePageTitle` to typography.go +
      cues/tokens.cue, scaled through `Theme.FontSize`; dramallama's page-header
      action buttons (pages.go, harnesspages.go, terminal.go) and the demo card
      use `button.SizeOpt(button.Small)`. Title and actions stay vertically
      centred on one row; narrow demo render still wraps below the title.

## P2 — Layout primitives for app shells

- [x] **Page header** composition: title, subtitle, trailing actions,
      optional tabs/chip group underneath, one baseline — consumers currently
      hand-roll four variants. (`component/pageheader.go` + `pageheader_test.go`)
- [x] **Panel header** composition for side panels and inspectors, matching
      the page header baseline. (`component/panelheader.go` + `pageheader_test.go`)
- [x] **Surface/Section** container: one card-like surface with variants
      (`plain`, `raised`, `inset`) to replace per-app `card`/`fieldGroup`
      helpers with drifting padding and radii. (`component/surface.go` + `surface_test.go`)
- [x] **Empty, loading and error states**: `EmptyState(title, hint, action)`,
      `LoadingRow(label)`, `ErrorRow(message, retry)` so every page and panel
      handles the three states the same way. (`component/states.go` + `states_test.go`)
- [x] **Sidebar nav**: nav item with icon, label, badge and selected state;
      primary/secondary groups; collapsible to icons (`PanelSplit` collapse
      state held in a signal, replacing the core split view's double-click
      collapse, whose state is lost on rebuild). (`component/sidenav.go` +
      `sidenav_test.go`; `PanelSplitCollapsed` in `panelsplit.go`)
- [x] **Vertical section list** for settings-style screens with many
      sections (alternative to `ChipGroup` beyond ~7 items).
      (`component/sectionlist.go` + `sidenav_test.go`)
- [x] ScrollArea keyboard scrolling **when focused** and **PanelSplit**
      keyboard resizing (arrow keys on a focused divider) with a11y
      role/value for the divider. (`scrollarea.go`, `panelsplit.go`,
      `layout_test.go`)
- [x] **ScrollArea horizontal mode**: `ScrollAreaHorizontal()` scrolls along X —
      the offset signal holds the horizontal offset, the scrollbar gutter moves
      to the bottom, clamp/seek work along X, the focused area scrolls with
      Left/Right/Home/End, and the core scroll view handles wheel delta-x
      (shift+wheel). Existing vertical API unchanged. (`scrollarea.go`,
      `layout_test.go`, CUE `horizontal` prop, demo card)
- [x] **NavGroup group role**: the nav-item cluster reports `RoleGroup` with its
      heading as the label (fallback "Navigation group"). **SectionList hover**:
      pointer enter/leave sets a row hover using `SurfaceHover` (invalidate on
      change), covered by `sidenav_test.go`.

## P3 — Showcase and verification

- [x] Show states in the showcase. The static render shows disabled
      (Button, TextField, Dropdown, Radio group, Checkbox, Tab), selected
      (Dropdown value, ListView, GridView, Radio, TabView), checked/unchecked
      (Checkbox), filled vs placeholder (TextField), and error (TextField
      validation border + `Field` error text). Hover and focus cannot be shown
      statically — the core widgets expose no forced state — so they are left
      for the interactive windowed app. The core radio group has no per-item
      disabled, so the disabled radio state is shown at the group level.
- [x] Cards size to content instead of a fixed `cardHeight`, removing the
      large empty areas and the overflow at 420px. Rows now use an equal-height
      row (`cmd/demo/row.go`) that stretches both cards to the taller one, so
      the bottom edges line up while each card keeps its natural height. The
      trailing `Expanded` filler was removed. Viewport-like cards (Stripe,
      TabView, List/Grid that would otherwise expand to fill) are given bounded
      content heights.
- [x] Icons card: consistent grid spacing and a legible caption (icon-size
      rows with a uniform gap and a captioned set label).
- [x] `task demo:images` renders the full scrolling grid (not only the first
      viewport) and a narrow 420px variant, in light and dark:
      `{light,dark}.png` (window 900x600, first viewport),
      `{light,dark}-full.png` (full grid at natural height), and
      `{light,dark}-narrow.png` (full grid at 420px content width).
- [x] Contrast test: `contrast_test.go` asserts WCAG AA for text pairs
      (4.5:1) and input boundaries (3:1) in light and dark, compositing
      alpha colours over their background.
- [x] Interaction tests through the app event pipeline for the new
      compositions (Flow, ChipGroup, ScrollArea, PanelSplit, SideNav,
      SectionList, Breadcrumbs wrapping). Older custom widgets (Segmented,
      Switch, Pagination) keep their direct-event unit tests.

## Motion

Motion pass: consolidate durations into tokens, honour a reduced-motion theme
setting, and fade hover/selection for Tasteful-owned widgets.

- [x] **Motion tokens** (`motion.go` + `cues/tokens.cue`): a `Motion` value on the
      theme (`Theme.Motion`) holding `Fast` (120ms), `Medium` (150ms), `Loop`
      (900ms) and the easing curves, with `DefaultMotion()` as the zero value.
      The switch knob and colour fades use `Fast` + the standard curve; the
      spinner and busy status dot use `Loop`; the panel split uses `Medium`.
      A guard test (`TestNoMotionDurationLiterals`) fails on any literal
      `time.Duration` in `component/`.
- [x] **Reduced motion** (`Motion.Reduced`, reported by `Theme.Reduced()`, nil =
      false): every animated component jumps to its end state (colour fades,
      switch/segmented slide, panel collapse) and the continuous loops (spinner,
      busy status dot) render a static, still-meaningful frame and stop
      scheduling frames. Per-component tests in `component/motion_test.go`.
- [x] **SideNav NavItem** hover + selected background fades over `Motion.Fast`
      with `SmoothStep`; a freshly built selected item renders settled (never
      animates from zero), and the fade only runs on a state change within the
      widget's lifetime.
- [x] **SectionList** row hover + selection fade over `Motion.Fast` with
      `SmoothStep`, same settle-on-rebuild rule.
- [x] **PanelSplit** collapse/expand animates the sized pane between widths over
      `Motion.Medium`; the size signal still ends at the right value and divider
      drags snap (they do not animate).
- [x] **Rebuild-surviving transitions** (`component/motion_state.go`): an
      app-owned `component.MotionState` holds in-flight fades and panel-collapse
      ratios keyed by a stable id (`SideNavMotion`, `SectionListMotion`,
      `PanelSplitMotion`/`PanelSplitKey`). Widgets built with a state that
      already has an entry continue that transition instead of starting settled,
      so a full widget-tree rebuild on every state change (as Dramallama does)
      no longer cancels the nav/section/panel-collapse animations. Entry
      lifetime is tied to tree membership: keys are marked when a widget is
      built (BeginBuild marks the newest build), and the app prunes only right
      after a rebuild, so a retained renderer that skips redrawing an unchanged
      widget never prunes a live fade. Frames are scheduled only while something
      is animating. Without a state, behaviour is unchanged.
- [ ] **ChipGroup** selection change is skipped: the core chip gives its painter
      only a `Selected` bool with no animation progress, so Tasteful cannot fade
      it without hacking the core chip. Tracked as the upstream proposal below.
- [x] **Upstream draft** written to
      `/tmp/opencode/gogpu-ui-drafts/state-transitions-issue.md` (not published):
      propose an animation-progress value (or per-state transition helper) in
      `PaintState`, referencing the existing `widget.AnimationScheduler`.

## Omarchy theme integration

Make the theme own its radii and type scale so a desktop can supply them, and
turn the existing palette reader into a full desktop theme.

- [x] **Theme-owned radii** (`theme.go`, `radii.go`): `Theme.Radii()` returns the
      token scale (falling back to `Radii()`), a theme can override it with
      `Theme.WithRadii(scale)`, and `RadiiFromRounding(base)` maps a single
      desktop rounding to the full scale (small elements cap at `min(4, base)`,
      everything else uses base, pills stay `Full`). Root painters and
      components resolve corners from the theme via `radiiOf(theme)` /
      `cardRadius(theme)` / `pillRadius(theme)` instead of the global `Radii()`.
- [x] **Theme-owned type scale** (`theme.go`, `typography.go`):
      `Theme.TextScale` scales every font size (`Theme.FontSize(s)`); a nil
      theme or a scale <= 0 is treated as 1. Constructors default to 1 and
      `AsTheme()` calls `Typography().Scale(textScale)` so the generic theme
      agrees with the painters.
- [x] **Desktop theme + watch** (`omarchy/system.go`, `omarchy/options.go`):
      `ThemeFromSystem(opts...)` builds a theme from the Omarchy palette plus
      Hyprland `decoration:rounding`, the shell `[font] base-size` (TextScale =
      base/12), the fontconfig monospace family and `animations:enabled`
      (reduced motion). `Watch(ctx, onChange, opts...)` reads the same signals
      and reports a rebuilt theme on start and then on any change (inotify on
      the theme/config dirs + the Hyprland event socket, debounced). Each signal
      has a `Without*` opt-out and silently keeps its default when absent; the
      wasm build is a no-op stub. Tests in `omarchy/system_test.go`.

## Upstream (gogpu/ui) candidates

Worked around in Tasteful; worth reporting upstream:

- **Fixed upstream, not yet released:** the core dialog ignored its content
  height and never laid out its content (v0.1.55). Fixed on main by `2ee4e65`
  (gogpu/ui#241); no tag contains it yet (latest v0.1.55). Tasteful's
  `component.Dialog` draws its own content-sized surface meanwhile. When a
  release includes #241, consider wrapping the core dialog again.

- `gogpu/gg` v0.52.6 CPU text: translation-only text goes through
  `drawStringBitmap` (`text.go:644`), which calls `text.Draw` on the pixmap and
  ignores the clip stack, so clipped text leaks without a GPU accelerator
  (offscreen renders). This is **not** worked around in Tasteful (offscreen
  only): `gg`'s `TextModeVector` paints a solid filled block for every text run
  on the CPU path instead of glyph outlines, so it cannot be used as a
  workaround. The leak is accepted for offscreen/CPU renders; GPU renders clip
  text correctly via the scissor rect.

- `scrollview` draws the scrollbar inside the viewport without reserving
  space, and handles scrollbar hits before content.
- `textfield` scrolls its content horizontally via an internal `scrollOffsetX`
  whenever the value overflows the visible width (`ensureCursorVisible`), even
  when the field is not focused. So in a snapshot/static render a long value
  (e.g. a description) starts further left than a short one (e.g. a name), and
  the leading characters can be clipped. Tasteful's padding is constant
  (`SpaceSM`), so the offset is purely core behaviour worth reporting upstream:
  an unfocused field should keep `scrollOffsetX` at 0 and only scroll after the
  user focuses and moves the caret.
- `splitview` enforces `MinFirst`/`MinSecond` only while dragging, and its
  collapsed state is widget-local.
- `chip` estimates label width from byte length. Tasteful's `ChipPainter`
  cannot override this: the core chip computes its size inside `chip.Widget.Layout`
  from `len(text) * fontSize * ratio`, and `chip.LayoutMetrics` exposes only
  `ChipFontSize`/`ChipMinWidth`/`ChipPadding`/`ChipRadius` — no text-measure
  hook. Skipped here; would need an upstream `MeasureLabel` metric (or a
  `TextMeasurer`) to fix, then `ChipPainter` could use the shared
  `withMetrics` canvas.
- `popover.Tooltip` lays out and draws its trigger but never calls `SetBounds`
  on it (v0.1.55): `Tooltip.Layout` returns `LayoutChild(trigger, …)` and
  `Tooltip.Draw` calls `trigger.Draw`, but neither sets the trigger's bounds, so
  a Tooltip-wrapped trigger renders with a zero/stale bounds rect and silently
  disappears (the header "+" / New-chat button). Tasteful's `component.Tooltip`
  now returns a `TooltipWidget` wrapper that measures through the core tooltip
  and positions the trigger at its own bounds in `SetBounds`, keeping hover,
  overlay anchoring, a11y and events working. Upstream, `Tooltip.Layout` should
  set the trigger's (and its own) bounds.
