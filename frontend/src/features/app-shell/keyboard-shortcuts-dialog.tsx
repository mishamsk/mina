import { Close } from "pixelarticons/react";
import { Dialog } from "radix-ui";
import { useRef } from "react";

import { focusWithoutTooltip, Tooltip } from "@/components/tooltip";
import { Button } from "@/components/ui/button";
import { Kbd } from "@/components/ui/kbd";
import {
  captureOverlayOpener,
  type OverlayOpener,
  resolveShortcutWidget,
  restoreOverlayOpener,
} from "@/features/overlay-focus";
import {
  closeKeyboardShortcuts,
  type ShortcutGroup,
  shortcutGroupKey,
  useKeyboardShortcutsView,
} from "@/store";

import { globalShortcutGroup } from "./global-shortcuts";

const helpGroups = (
  groups: ReadonlyMap<string, ShortcutGroup>,
  opener: HTMLElement | undefined,
) => {
  const sorted = Array.from(groups.values()).sort(
    (a, b) => a.order - b.order || a.title.localeCompare(b.title),
  );
  const modals = sorted.filter(
    ({ owner }) => owner && "overlay" in owner && owner.overlay === "modal",
  );
  if (modals.length) return [globalShortcutGroup, ...modals];
  const { widgetId } = resolveShortcutWidget(opener);
  return [
    globalShortcutGroup,
    ...sorted.filter(({ owner }) => owner && "overlay" in owner),
    ...sorted.filter(
      ({ owner }) =>
        owner && "widgetId" in owner && owner.widgetId === widgetId,
    ),
    ...sorted.filter(({ owner }) => !owner),
  ];
};

export const KeyboardShortcutsDialog = () => {
  const catalogRef = useRef<HTMLDivElement>(null);
  const contentRef = useRef<HTMLDivElement>(null);
  const openerRef = useRef<OverlayOpener | undefined>(undefined);
  const { groups, launch, open } = useKeyboardShortcutsView();
  const orderedGroups = open ? helpGroups(groups, launch?.opener) : [];
  return (
    <Dialog.Root
      open={open}
      onOpenChange={(nextOpen) => {
        if (!nextOpen) closeKeyboardShortcuts();
      }}
    >
      <Dialog.Portal>
        <Dialog.Overlay
          data-modal-overlay
          className="fixed inset-0 z-[75] bg-[color-mix(in_srgb,var(--frame),transparent_35%)]"
        />
        <Dialog.Content
          data-testid="keyboard-shortcuts-dialog"
          key={launch?.key}
          ref={contentRef}
          aria-modal="true"
          aria-describedby={undefined}
          className="bg-card text-foreground fixed top-1/2 left-1/2 z-[76] flex max-h-[calc(100svh-2rem)] w-[min(640px,calc(100%-2rem))] -translate-x-1/2 -translate-y-1/2 flex-col border-2 border-[var(--border-ink)] shadow-[var(--shadow-pixel)]"
          onOpenAutoFocus={(event) => {
            event.preventDefault();
            openerRef.current = captureOverlayOpener(launch?.opener ?? null);
            focusWithoutTooltip(catalogRef.current, { preventScroll: true });
          }}
          onKeyDown={(event) => {
            const catalog = catalogRef.current;
            if (!catalog) return;
            let top: number;
            switch (event.key) {
              case "ArrowDown":
                top = catalog.scrollTop + 56;
                break;
              case "ArrowUp":
                top = catalog.scrollTop - 56;
                break;
              case "PageDown":
                top = catalog.scrollTop + catalog.clientHeight * 0.9;
                break;
              case "PageUp":
                top = catalog.scrollTop - catalog.clientHeight * 0.9;
                break;
              case "Home":
                top = 0;
                break;
              case "End":
                top = catalog.scrollHeight;
                break;
              default:
                return;
            }
            event.preventDefault();
            catalog.scrollTo({ top });
          }}
          onCloseAutoFocus={(event) => {
            event.preventDefault();
            restoreOverlayOpener(openerRef.current, {
              fallback: () =>
                document.querySelector<HTMLElement>(
                  "[data-transaction-entry-modal][data-state='open']",
                ),
              overlay: contentRef.current,
            });
          }}
        >
          <div className="flex shrink-0 items-center justify-between gap-4 border-b-2 border-[var(--border-ink)] p-4">
            <Dialog.Title className="font-heading text-base font-bold uppercase">
              Keyboard shortcuts
            </Dialog.Title>
            <Tooltip label="Close keyboard shortcuts · Esc" asChild hoverOnly>
              <Dialog.Close asChild>
                <Button
                  variant="outline"
                  size="icon"
                  aria-label="Close keyboard shortcuts"
                >
                  <Close aria-hidden="true" />
                </Button>
              </Dialog.Close>
            </Tooltip>
          </div>
          <div
            ref={catalogRef}
            role="region"
            aria-label="Available keyboard shortcuts"
            tabIndex={0}
            className="min-h-0 overflow-y-auto p-4 focus-visible:outline-none"
          >
            {orderedGroups.map((group) => (
              <section
                key={shortcutGroupKey(group)}
                aria-labelledby={`shortcut-group-${shortcutGroupKey(group)}`}
                className="mb-6 last:mb-0"
              >
                <h3
                  id={`shortcut-group-${shortcutGroupKey(group)}`}
                  className="font-heading text-muted-foreground mb-2 text-xs font-bold uppercase"
                >
                  {group.title}
                </h3>
                <ul className="flex flex-col">
                  {group.shortcuts.map((shortcut) => (
                    <li
                      key={shortcut.id}
                      className="odd:bg-muted/50 grid grid-cols-[minmax(0,2fr)_minmax(0,3fr)] items-start gap-4 px-2 py-3"
                    >
                      <span className="flex flex-wrap gap-1.5">
                        {shortcut.keys.map((key, index) => (
                          <Kbd key={`${key}-${index}`}>{key}</Kbd>
                        ))}
                      </span>
                      <span className="text-sm">
                        <span className="font-medium">{shortcut.label}</span>
                        {shortcut.detail ? (
                          <span className="text-muted-foreground mt-1 block text-xs">
                            {shortcut.detail}
                          </span>
                        ) : null}
                      </span>
                    </li>
                  ))}
                </ul>
              </section>
            ))}
          </div>
        </Dialog.Content>
      </Dialog.Portal>
    </Dialog.Root>
  );
};
