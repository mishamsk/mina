# frontend/src/features/overlay-focus

## Purpose

- Records where an overlay was opened from and returns focus there when it closes, per the [overlay focus rules](../../../../docs/frontend-architecture.md#overlays-and-focus).

## Implicit Contracts

- Editors register their root element while open, with a guard id and a prompt label; a widget-local panel omits the id and takes `widget:<id>` from `WidgetIdContext`, as its list's launches do. A draft makes an editor dirty against its opening values, or against the baseline its caller moves on save, and widget-local panels remount per draft. The registered focus takes a remembered control while it is still inside the editor, else the first enabled input or the editor itself.
- Capture runs while the opener is still mounted, at launch or when the overlay mounts. The record is the page instance, the `data-widget-id` widget or the `data-widget-slot-for` table row or header button, the `data-focus-row` row and the control's `aria-label`. Controls inside a `data-focus-row-source` panel belong to that panel's row.
- Restore tries the opener, then that row's same-labelled control, the row, the row now at the captured index (or the last row), the widget's first visible `data-widget-restore-target` or row, the caller's fallback, and `main h1[tabindex='-1']`. Every target but the heading is scrolled into view; the heading takes focus where the page already is. Another page instance skips straight to the fallback.
- Restore leaves focus alone when it sits on another interactive control outside the closing overlay.
- Until the next keydown or pointerdown, or the next capture, a restore watches its widget while no refresh is marked by `aria-busy` or `data-transaction-refresh-pending`. It resolves again when the restored element disappears or when it landed on something other than the opener or a row, and it stops once it reaches the opener or a row after a refresh settles.

## Boundaries

- Owns opener records, the restore order, the post-refresh watch and widget identity for shortcuts. Help registration follows React context through portals. Shortcut resolution uses DOM markers alone.
- Does not own: when an overlay opens or closes (its owner), the DOM markers (widget host, table rows, header buttons and row owners) or inline-edit focus within Edit mode (ledger).
