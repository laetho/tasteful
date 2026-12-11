# Scroll Area

A scroll region for sidebars, pages, panels and transcripts, scrolling vertically or horizontally.

**Painter:** `tasteful.ScrollViewPainter`

**Package:** `github.com/laetho/tasteful/component`

## Props

| Prop | Type | Optional | Description |
| --- | --- | --- | --- |
| `content` | `any` | yes | Scrollable content widget. |
| `gutter` | `boolean` | yes | Reserves the scrollbar gutter (default true). |
| `horizontal` | `boolean` | yes | Scrolls along X: offset signal holds the horizontal offset, gutter at the bottom, Left/Right/Home/End keys. |
| `offset` | `any` | yes | Signal holding the vertical offset, kept across tree rebuilds. |
| `scrollStep` | `number` | yes | Pixels scrolled per arrow key (default 40). |
| `stickToEnd` | `any` | yes | Predicate; while true the view follows the end of the content. |

## Usage

It reserves a gutter so the scrollbar never covers row actions, clamps a stale offset when content shrinks, and can follow the end of growing content. Bind the offset to a signal kept outside the widget tree so it survives rebuilds. Add horizontal to scroll along X: the offset signal holds the horizontal offset, the gutter moves to the bottom, and Left/Right/Home/End scroll when focused.

