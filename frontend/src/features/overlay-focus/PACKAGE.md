# frontend/src/features/overlay-focus

## Purpose

- Records where an overlay was opened from and returns focus there when it closes, per the [overlay focus rules](../../../../docs/frontend-architecture.md#overlays-and-focus).

## Implicit Contracts

- Editors register their root element while open, with a guard id and a prompt label; a widget-local panel omits the id and takes `widget:<id>` from `WidgetIdContext`, as its list's launches do. A draft makes an editor dirty against its opening values, or against the baseline its caller moves on save, and widget-local panels remount per draft. The registered focus takes the first enabled input, else the editor itself.
- Capture runs while the opener is still mounted, at launch or when the overlay mounts. The record is the page instance, the `data-widget-id` widget or the `data-widget-slot-for` table row or button, the `data-focus-row` row and the control's `aria-label`, or the open overlay around a control outside every widget. Controls inside a `data-focus-row-source` panel belong to that panel's row. A row's name is a selector: by its `data-focus-row` key for an overlay opened from it, or by `data-transaction-id` for a detail no row opened, which stands on every row of its transaction. Capture, restore and Escape find rows by that name through one lookup.
- An overlay without a control passes none: it belongs to the page's primary widget, or, for a detail the address names, to that detail's widget and the row carrying its `data-transaction-id`.
- The palette hands its opener on when a result stays on the page instance: the next capture without a control takes it, and any other capture or restore drops it.
- Restore tries the opener, then that row's same-labelled control, the row, the row now at the captured index (or the last row), the widget's first visible `data-widget-restore-target`, a row, a button carrying the widget's `data-widget-slot-for`, and `main h1[tabindex='-1']`. Every target but the heading is scrolled into view; the heading takes focus where the page already is. A gone opener outside every widget returns to the overlay recorded around it while that stays open, and otherwise continues in the primary widget, as does an opener from another page instance.
- Restore leaves focus alone when it sits on another interactive control outside the closing overlay or anywhere in another open overlay.
- `useOverlayOpener` pairs capture and restore with a mounted overlay's lifetime, and returns nothing when the overlay leaves together with its page.
- A page help note, an edit panel, a move dialog and transaction detail each ask `escapeBelongsToAnotherOverlay` before they act on Escape. Escape belongs to the dialog, sheet, popover or select around its target, to the open type-ahead picker whose field is its target, or to the overlay whose `data-focus-row-source` names the target's row in its own widget, since a register keeps focus on the row while its detail is open. With focus in none of them, the [Escape order](../../../../docs/webui-design.md#keyboard) follows from where each listens: the note on the window's capture phase, edit panels and move dialogs on the document's, detail on its bubble phase. The recurring-definition editor has its own stricter rule.
- Until the next keydown or pointerdown, or the next capture, a restore watches its widget while no refresh is marked by `aria-busy` or `data-transaction-refresh-pending`. It resolves again when the restored element disappears or when it landed on something other than the opener or a row, and it stops once it reaches the opener or a row after a refresh settles.

## Boundaries

- Owns opener records, the restore order, which overlay an Escape belongs to, the post-refresh watch and widget identity for shortcuts. Help registration follows React context through portals. Shortcut resolution uses DOM markers alone.
- Does not own: when an overlay opens or closes (its owner), the DOM markers (widget host, table rows, header buttons and row owners) or inline-edit focus within Edit mode (ledger).
