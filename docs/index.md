# Tasteful Component Design System for `gogpu/ui`

A component design system for `gogpu/ui`: a violet accent, soft purple surfaces, and a compact Assistant type scale.

Start with the [getting-started guide](getting-started.md).

## Components

| Component | Painter | Package |
| --- | --- | --- |
| [alert](components/alert.md) | `component.Alert (composition)` | `core/alert` |
| [avatar](components/avatar.md) | `component.Avatar (composition)` | `core/avatar` |
| [badge](components/badge.md) | `tasteful.BadgePainter` | `core/badge` |
| [breadcrumbs](components/breadcrumbs.md) | `component.Breadcrumbs (composition)` | `core/breadcrumbs` |
| [button](components/button.md) | `tasteful.ButtonPainter` | `core/button` |
| [card](components/card.md) | `component.Card (composition)` | `core/card` |
| [checkbox](components/checkbox.md) | `tasteful.CheckboxPainter` | `core/checkbox` |
| [chip](components/chip.md) | `tasteful.ChipPainter` | `core/chip` |
| [collapsible](components/collapsible.md) | `tasteful.CollapsiblePainter` | `core/collapsible` |
| [datatable](components/datatable.md) | `tasteful.DataTablePainter` | `core/datatable` |
| [dialog](components/dialog.md) | `tasteful.DialogPainter` | `core/dialog` |
| [divider](components/divider.md) | `component.Divider (composition)` | `core/divider` |
| [docking](components/docking.md) | `tasteful.DockingPainter` | `core/docking` |
| [dropdown](components/dropdown.md) | `tasteful.DropdownPainter` | `core/dropdown` |
| [eyebrow](components/eyebrow.md) | `component.Eyebrow (composition)` | `core/eyebrow` |
| [field](components/field.md) | `component.Field (composition)` | `core/field` |
| [gridview](components/gridview.md) | `tasteful.GridViewPainter` | `core/gridview` |
| [icon](components/icon.md) | `component.Icon (composition)` | `core/icon` |
| [linechart](components/linechart.md) | `tasteful.LineChartPainter` | `core/linechart` |
| [link](components/link.md) | `component.Link (composition)` | `core/link` |
| [listview](components/listview.md) | `tasteful.ListViewPainter` | `core/listview` |
| [menubar](components/menubar.md) | `tasteful.MenuPainter` | `core/menu` |
| [pagination](components/pagination.md) | `component.Pagination (composition)` | `core/pagination` |
| [popover](components/popover.md) | `tasteful.PopoverPainter` | `core/popover` |
| [progress](components/progress.md) | `tasteful.ProgressPainter` | `core/progress` |
| [progressbar](components/progressbar.md) | `tasteful.ProgressBarPainter` | `core/progressbar` |
| [radio](components/radio.md) | `tasteful.RadioPainter` | `core/radio` |
| [scrollview](components/scrollview.md) | `tasteful.ScrollViewPainter` | `core/scrollview` |
| [segmented](components/segmented.md) | `component.Segmented (composition)` | `core/segmented` |
| [skeleton](components/skeleton.md) | `component.Skeleton (composition)` | `core/skeleton` |
| [slider](components/slider.md) | `tasteful.SliderPainter` | `core/slider` |
| [spinner](components/spinner.md) | `component.Spinner (composition)` | `core/spinner` |
| [splitview](components/splitview.md) | `tasteful.SplitViewPainter` | `core/splitview` |
| [statusdot](components/statusdot.md) | `component.StatusDot (composition)` | `core/statusdot` |
| [steps](components/steps.md) | `component.Steps (composition)` | `core/steps` |
| [stripe](components/stripe.md) | `tasteful.StripePainter` | `core/stripe` |
| [switch](components/switch.md) | `component.Switch (composition)` | `core/switch` |
| [tabview](components/tabview.md) | `tasteful.TabViewPainter` | `core/tabview` |
| [tag](components/tag.md) | `component.Tag (composition)` | `core/tag` |
| [textfield](components/textfield.md) | `tasteful.TextFieldPainter` | `core/textfield` |
| [titlebar](components/titlebar.md) | `tasteful.TitleBarPainter` | `core/titlebar` |
| [toolbar](components/toolbar.md) | `tasteful.ToolbarPainter` | `core/toolbar` |
| [tooltip](components/tooltip.md) | `tasteful.PopoverPainter` | `core/popover` |
| [treeview](components/treeview.md) | `tasteful.TreeViewPainter` | `core/treeview` |

## Color Tokens

| Token | Light | Dark | Description |
| --- | --- | --- | --- |
| `accent` | `#6965DB` | `#A8A5FF` | Primary brand color (violet). |
| `accentStrong` | `#5B57D1` | `#BEB9FF` | Darker/lighter accent for emphasis and active states. |
| `accentText` | `#FFFFFF` | `#121212` | Foreground color rendered on top of accent. |
| `backdrop` | `#00000059` | `#00000080` | Scrim behind modal dialogs. |
| `background` | `#FFFFFF` | `#121212` | Application canvas / window background. |
| `cardHover` | `#D9D9E5` | `#3F3E4C` | Hover state for cards. |
| `chrome` | `#FFFFFF` | `#232329` | Background of application chrome: sidebars, rails and window frames. |
| `controlBg` | `#F4F4F8` | `#34333D` | Background of interactive controls (segmented, etc.). |
| `danger` | `#C92A2A` | `#FFA8A5` | Error / destructive color. |
| `dangerBg` | `#FFF0F0` | `#FFA8A51F` | Tinted background for danger surfaces. |
| `dangerBorder` | `#D98B84E6` | `#FFA8A566` | Border color of danger surfaces. |
| `divider` | `#00000021` | `#3D3C48` | Color of thin separators. |
| `framePurple` | `#7048E8` | `#9775FA` | Accent used for slide framing handles. |
| `framePurpleSoft` | `#7048E81F` | `#9775FA29` | Tinted background for slide frames. |
| `inputBg` | `#0000000A` | `#1A1A1E` | Background of text inputs. |
| `inputBorder` | `#0000002E` | `#FFFFFF2E` | Border color of text inputs. |
| `modalBg` | `#FFFFFF` | `#232329` | Background of modal dialogs. |
| `rowSelected` | `#D7D5FF` | `#48467A` | Background of a selected row / tree item. |
| `rowSelectedText` | `#030064` | `#E0DFFF` | Foreground color of a selected row. |
| `surface` | `#E6E6EF` | `#34333D` | Default card / panel surface color. |
| `surfaceHover` | `#ECECF4` | `#34333D` | Hover state for rows and list items. |
| `surfaceVariant` | `#F4F4F8` | `#34333D` | Subtle surface for controls and secondary panels. |
| `switchOff` | `#00000052` | `#131316` | Track color of an off switch. |
| `switchThumb` | `#FFFFFF` | `#E3E3E8` | Knob color of an off switch. |
| `syncBusy` | `#B45309` | `#F59F00` | Busy / in-progress sync status. |
| `syncError` | `#C92A2A` | `#E03131` | Failed sync status. |
| `syncOK` | `#2B8A3E` | `#2F9E44` | Healthy sync status. |
| `text` | `#1B1B1F` | `#E3E3E8` | Primary text / icon color on surfaces. |
| `textSecondary` | `#5C5C5C` | `#B8B8B8` | Muted secondary text color. |
| `thumbnailBorder` | `#00000026` | `#FFFFFF33` | Border around thumbnails and previews. |

## Typography

Font family `Assistant`, base size 13px.

| Size | Value | Description |
| --- | --- | --- |
| `eyebrow` | 10px | Uppercase section label. |
| `heading` | 20px | Page-level headings. |
| `hint` | 11px | Helper and hint text. |
| `panelTitle` | 16px | Side-panel and dialog titles. |
| `secondary` | 12px | Secondary body text. |

Eyebrow labels track 0.4px. Disabled controls render at 0.4 opacity.

## Motion

| Token | Duration | Description |
| --- | --- | --- |
| `fast` | `120ms` | Colour, opacity and border transitions; sliding switch knob. |
| `medium` | `150ms` | Rotation and reveal transitions, such as a chevron. |

## Radii

| Token | Value | Description |
| --- | --- | --- |
| `full` | `9999` | Pills, circles. |
| `l` | `12` | Modals, dialogs. |
| `m` | `8` | Cards, list rows. |
| `none` | `0` | Sharp corners. |
| `s` | `6` | Buttons, inputs. |
| `xl` | `16` | Sheets. |
| `xs` | `4` | Chips, small controls. |
| `xxl` | `24` | Floating surfaces. |

