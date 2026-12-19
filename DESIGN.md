# Design System

This document defines the visual design language for routatic-proxy's macOS GUI.

## Target Users

Software developers who manage proxy configurations and need quick diagnostic information.

## Design Principles

1. **Information density over decoration** — Every pixel should earn its place
2. **Diagnostic at a glance** — Status should be assessable in 3 seconds
3. **Power-user friendly** — Keyboard shortcuts, search, quick actions
4. **Native feel** — Follow Apple Human Interface Guidelines

## Color System

Uses CSS variables for light/dark mode support:

```css
/* Light Mode */
--bg:           #f5f5f7;  /* Background */
--surface:      #ffffff;  /* Card backgrounds */
--surface2:     #f0f0f2;  /* Secondary surfaces */
--border:       #d8d8dc;  /* Borders */
--text:         #1d1d1f;  /* Primary text */
--text-muted:   #6e6e73;  /* Secondary text */
--accent:       #0071e3;  /* Primary action color */
--success:      #28a745;  /* Success states */
--error:        #dc3545;  /* Error states */
--warning:      #fd7e14;  /* Warning states */
```

## Spacing Scale

4px base unit:

| Token | Value | Usage |
|-------|-------|-------|
| `--space-1` | 4px | Tight gaps |
| `--space-2` | 8px | Standard gaps |
| `--space-3` | 12px | Section padding |
| `--space-4` | 16px | Card padding |
| `--space-5` | 24px | Major sections |
| `--space-6` | 32px | Page margins |

## Typography Scale

System font stack (`-apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif`):

| Token | Size | Usage |
|-------|------|-------|
| `--text-xs` | 11px | Labels, hints |
| `--text-sm` | 12px | Secondary text |
| `--text-base` | 13px | Body text |
| `--text-md` | 14px | Section headers |
| `--text-lg` | 16px | Card titles |
| `--text-xl` | 26px | Metric values |

## Border Radius Hierarchy

| Token | Value | Usage |
|-------|-------|-------|
| `--radius-sm` | 4px | Buttons, inputs |
| `--radius-md` | 6px | Fieldsets, smaller cards |
| `--radius-lg` | 10px | Cards, modals |

## Accessibility

- **Touch targets**: 44px minimum (toggle switches, buttons)
- **Focus indicators**: Custom ring style with `--shadow-focus`
- **Color contrast**: WCAG AA compliant (4.5:1 for body text)
- **ARIA labels**: On all interactive elements
- **Keyboard navigation**: Full support with visible focus

## Keyboard Shortcuts

| Shortcut | Action |
|----------|--------|
| ⌘K | Open command palette |
| ⌘R | Refresh all data |
| ⌘F | Focus history search (when on History tab) |
| ⌘1 | Go to Overview tab |
| ⌘2 | Go to History tab |
| ⌘3 | Go to Settings tab |
| Escape | Close modal/command palette |

## Components

### Status Badge
- Animated dot (green for running, red for stopped)
- Text status: Running / Stopped / Connected
- Role: `status` with `aria-live="polite"`

### Metric Cards
- 4-column grid on Overview
- Value in `--text-xl` (26px bold)
- Label in `--text-xs` (11px muted)
- No decorative shadows (functional only)

### Toggle Switches
- 44px touch target (accessibility compliant)
- iOS-style slider animation
- Clear on/off visual states

### History Table
- Sortable columns (click header to sort)
- Search bar with ⌘F shortcut
- Click row for detail modal
- Pagination handled by scroll

### Settings Accordion
- Collapsed by default (progressive disclosure)
- One section expanded at a time
- Smooth expand/collapse animation
- Chevron icon indicates state

## NOT in Scope

- Responsive breakpoints (fixed 375px width for native webview)
- Mobile/tablet layouts
- Custom typography (uses system fonts)
- Animation-heavy interactions

---

## Console 2.0 (dashboard redesign, 2026-12-19)

The dashboard shell and surfaces were reworked on top of the original system. All
original ids, `data-i18n` keys and accessibility contracts stay intact; the
changes below are the visual language that now lives in the appended
"Console 2.0" section of `internal/gui/assets/style.css`.

- **Tokens**: `:root` keeps the dark palette (deepened: `--ui-bg #0d1320`,
  `--ui-surface #151e2e`, `--ui-muted #b3c0d3` for WCAG AA contrast) and adds
  layered radii/elevation tokens (`--ui-radius-sm/md/lg`, `--ui-elev-1/2`) and
  tint tokens derived with `color-mix` so both themes share one source.
- **Shell**: 236px sidebar with a left accent rail on the active tab, 60px
  blurred header with a persistent command search field (`⌘K` remains the
  shortcut; the compact ⌘K button returns below 960px), status pill.
- **KPI cards**: 2px semantic top border per metric, 27px tabular figure with
  the average beside it, and a period-over-period delta (`vs previous +34.2%`,
  success rate in `pt`) fed by the new `previous` window in
  `/api/analytics/summary?compare=1` (when the baseline is missing or empty the
  delta is omitted).
- **Tables**: sticky header cells (achieved by leaving the table wrapper out of
  the scroll-container business so `position: sticky; top: 0` resolves against
  the tab scroller), zebra-free hover tint, uppercase 11px column labels,
  keyboard focus ring on rows.
- **Charts/cards**: section headings carry a 3px indigo bar; daily cost bars use
  a vertical gradient and hover lift; health rows use rounded pill tracks.
- **Interaction**: KPI figures flash once when their value changes between
  polls; `⌘1..⌘8` map to Overview..Fingerprint (⌘8 = Fingerprint); the command
  palette includes "Go to Fingerprint" and has a blurred backdrop.
- **Responsive**: under 960px the sidebar becomes a horizontal tab strip and the
  header collapses the search field to the ⌘K button; under 640px KPI grids go
  two-up, summary tiles two-up, and the history filter band stacks.
- **Motion**: all new transitions respect `prefers-reduced-motion`.

### Boot request contract (2026-12-19)

A page load makes one request per thing the opened tab needs, and nothing is
aborted before it answers. `startPolling()` no longer calls `refreshAll()`
synchronously at script evaluation; the boot microtask seeds the active site
(one `/api/sites`, reused by `applySelectableSites` and `applyActiveSite`),
applies the view state and then activates the tab from the hash, which loads
that tab's own data. `/api/proxy/config` is read once (the fallback editor
waits for the settings form's read on a `#fallback` deep link). Fingerprint
status/models, fallback chains and the ClinePass channel catalog load on their
tab's first activation instead of on every page. Guards:
`internal/gui/boot_request_behavior_test.go`.
