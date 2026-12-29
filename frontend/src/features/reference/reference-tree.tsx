import { EyeOff, Reload } from "pixelarticons/react";
import { type ReactNode, useMemo, useRef } from "react";
import { Link } from "react-router";

import {
  activateRowLink,
  isInteractiveTarget,
} from "@/components/link-activation";
import {
  compactReferenceTableActionsColumnClassName,
  compactReferenceTableFrameClassName,
  compactReferenceTableGridClassName,
  fillScrollerClassName,
  fillStateClassName,
  referenceTableFrameClassName,
  referenceTableFrameTestId,
} from "@/components/reference-table-frame";
import {
  type RowAction,
  type RowActionIndicatorSlot,
  RowActions,
} from "@/components/row-actions";
import { Tooltip } from "@/components/tooltip";
import { Button } from "@/components/ui/button";
import { Skeleton } from "@/components/ui/skeleton";
import { useTableEntryFocus } from "@/features/app-shell";
import { FqnPath } from "@/features/ledger";
import { useWidgetShortcutGroup } from "@/features/overlay-focus";
import { useRovingRows } from "@/hooks/use-roving-rows";
import { cn } from "@/lib/utils";
import type { ShortcutGroup } from "@/store";

export interface ReferenceListEntry {
  readonly identity: string;
  readonly initialResultReady: boolean;
}

/** Saved defaults change entry identity. URL edits do not. Wait for rows or an error for the requested filters. */
export const referenceListEntry = (
  config: object,
  page: {
    readonly key: string;
    readonly snapshot?: { readonly key: string };
    readonly loading: boolean;
    readonly errorMessage?: string;
  },
): ReferenceListEntry => ({
  identity: JSON.stringify(config),
  initialResultReady:
    !page.loading &&
    (page.snapshot?.key === page.key || page.errorMessage !== undefined),
});

export interface ReferenceLeaf {
  readonly fqn: string;
  readonly is_hidden: boolean;
}

export interface ReferenceGroup {
  readonly fqn: string;
  readonly is_hidden: boolean;
}

export interface ReferenceTreeRow<TLeaf extends ReferenceLeaf, TGroup> {
  readonly depth: number;
  readonly fqn: string;
  readonly group?: TGroup;
  readonly kind: "group" | "leaf";
  readonly leaf?: TLeaf;
}

export const compareFqnPath = (left: string, right: string): number => {
  const leftSegments = left.split(":");
  const rightSegments = right.split(":");
  const maxLength = Math.max(leftSegments.length, rightSegments.length);
  for (let index = 0; index < maxLength; index += 1) {
    const leftSegment = leftSegments[index];
    const rightSegment = rightSegments[index];
    if (leftSegment === undefined) {
      return -1;
    }
    if (rightSegment === undefined) {
      return 1;
    }
    const comparison = leftSegment.localeCompare(rightSegment);
    if (comparison !== 0) {
      return comparison;
    }
  }
  return 0;
};

export const referenceTreeRows = <
  TLeaf extends ReferenceLeaf,
  TGroup extends ReferenceGroup,
>(
  leaves: readonly TLeaf[],
  groups: readonly TGroup[],
): readonly ReferenceTreeRow<TLeaf, TGroup>[] => {
  const groupByFqn = new Map(groups.map((group) => [group.fqn, group]));
  const visibleLeafByFqn = new Map(leaves.map((leaf) => [leaf.fqn, leaf]));
  const visibleNodeFqns = new Set<string>();

  for (const leaf of visibleLeafByFqn.values()) {
    const segments = leaf.fqn.split(":");
    for (
      let segmentIndex = 1;
      segmentIndex <= segments.length;
      segmentIndex += 1
    ) {
      visibleNodeFqns.add(segments.slice(0, segmentIndex).join(":"));
    }
  }

  return [...visibleNodeFqns].sort(compareFqnPath).map((fqn) => {
    const leaf = visibleLeafByFqn.get(fqn);
    return {
      depth: Math.max(0, fqn.split(":").length - 1),
      fqn,
      group: leaf ? undefined : groupByFqn.get(fqn),
      kind: leaf ? "leaf" : "group",
      leaf,
    };
  });
};

const HiddenRowIndicator = ({ label }: { readonly label: string }) => (
  <Tooltip
    focusable={false}
    label={label}
    className="text-foreground inline-flex shrink-0"
  >
    <span aria-label={label} className="inline-flex">
      <EyeOff aria-hidden="true" className="size-4" />
    </span>
  </Tooltip>
);

const referenceTreeSkeletonGridClass = (
  hasBadgeColumn: boolean,
  compact: boolean,
) =>
  hasBadgeColumn
    ? "grid grid-cols-[52%_24%_24%] wide-tree:grid-cols-[minmax(0,1fr)_20%_var(--reference-tree-actions-width)]"
    : compact
      ? `grid ${compactReferenceTableGridClassName}`
      : "grid grid-cols-[76%_24%] wide-tree:grid-cols-[82%_18%]";

const referenceTreeSkeletonColumnClasses = (hasBadgeColumn: boolean) =>
  hasBadgeColumn
    ? (["px-3", "px-3", "px-3"] as const)
    : (["px-3", "px-3"] as const);

const referenceTreeClickableRowClassName =
  "cursor-pointer " +
  "hover:bg-[color-mix(in_srgb,var(--band),var(--table-header)_28%)]";

const referenceTreeActionsWidthClassName =
  "[--reference-tree-actions-width:11.25rem]";

const ReferenceTreeSkeleton = ({
  compact,
  hasBadgeColumn,
}: {
  readonly compact: boolean;
  readonly hasBadgeColumn: boolean;
}) => (
  <div
    data-testid="reference-tree-loading"
    className="bg-card @container border-2 border-[var(--border-ink)] shadow-[var(--shadow-pixel)]"
    aria-hidden="true"
  >
    <div
      className={cn(
        referenceTreeSkeletonGridClass(hasBadgeColumn, compact),
        "bg-[var(--table-header)] py-2",
      )}
    >
      {referenceTreeSkeletonColumnClasses(hasBadgeColumn).map(
        (className, index) => (
          <div key={index} className={className}>
            <Skeleton className="h-5" />
          </div>
        ),
      )}
    </div>
    {Array.from({ length: 8 }).map((_, index) => (
      <div
        key={index}
        className={cn(
          referenceTreeSkeletonGridClass(hasBadgeColumn, compact),
          "py-3",
          index % 2 === 0 ? "bg-card" : "bg-[var(--band)]",
        )}
      >
        {referenceTreeSkeletonColumnClasses(hasBadgeColumn).map(
          (className, columnIndex) => (
            <div key={columnIndex} className={className}>
              <Skeleton className="h-5" />
            </div>
          ),
        )}
      </div>
    ))}
  </div>
);

const badgeColumnWidthClass =
  "w-22 px-3 py-2 @md:w-[24%] wide-tree:@md:w-[20%]";
const nameColumnWidthClass = (hasBadgeColumn: boolean, compact: boolean) =>
  hasBadgeColumn
    ? "px-3 py-2"
    : compact
      ? "px-3 py-2"
      : "w-[76%] px-3 py-2 wide-tree:w-[82%]";

const actionsColumnWidthClass = (hasBadgeColumn: boolean, compact: boolean) =>
  hasBadgeColumn
    ? "w-[24%] px-3 py-2 text-center wide-tree:w-[var(--reference-tree-actions-width)]"
    : compact
      ? `${compactReferenceTableActionsColumnClassName} px-3 py-2 text-right`
      : "w-[24%] px-3 py-2 text-center wide-tree:w-[18%]";

interface ReferenceTreeProps<TLeaf extends ReferenceLeaf, TGroup> {
  readonly shortcutGroupTitle: string;
  readonly actionsColumnWidthClassName?: string;
  readonly badgeHeader?: string;
  readonly compact?: boolean;
  readonly emptyAction?: ReactNode;
  readonly emptyDescription: string;
  readonly emptyFilteredDescription: string;
  readonly emptySprite?: ReactNode;
  readonly emptyTitle: string;
  readonly entry: ReferenceListEntry;
  readonly errorMessage?: string;
  readonly filtered: boolean;
  readonly groups: readonly TGroup[] | undefined;
  readonly indicatorSlots?: readonly RowActionIndicatorSlot[];
  /** Names a leaf across a rename, so its row keeps its identity. */
  readonly leafId: (leaf: TLeaf) => number;
  readonly leaves: readonly TLeaf[] | undefined;
  readonly loading: boolean;
  readonly loadErrorTitle: string;
  readonly onRetry?: () => void;
  readonly rowHref?: (
    row: ReferenceTreeRow<TLeaf, TGroup>,
  ) => string | undefined;
  readonly onRowClick?: (
    row: ReferenceTreeRow<TLeaf, TGroup>,
    opener: HTMLElement,
  ) => void;
  readonly rowActivationLabel?: (
    row: ReferenceTreeRow<TLeaf, TGroup>,
  ) => string;
  readonly renderActions?: (
    row: ReferenceTreeRow<TLeaf, TGroup>,
  ) => readonly RowAction[];
  readonly renderBadge?: (row: ReferenceTreeRow<TLeaf, TGroup>) => ReactNode;
  readonly rowTestId?: string;
}

const referenceNavigation: ShortcutGroup = {
  id: "reference-tables",
  title: "Reference tables",
  order: 10,
  shortcuts: [
    { id: "reference-tables-move", keys: ["↑", "↓"], label: "Move row focus" },
    {
      id: "reference-tables-ends",
      keys: ["Home", "End"],
      label: "Focus first or last row",
    },
  ],
};

const referenceShortcuts: ShortcutGroup = {
  ...referenceNavigation,
  shortcuts: [
    ...referenceNavigation.shortcuts,
    {
      id: "reference-tables-0",
      keys: ["Enter", "Space"],
      label: "Open the row destination",
    },
  ],
};

export const ReferenceTree = <
  TLeaf extends ReferenceLeaf,
  TGroup extends ReferenceGroup,
>({
  shortcutGroupTitle,
  actionsColumnWidthClassName,
  badgeHeader,
  compact = false,
  emptyAction,
  emptyDescription,
  emptyFilteredDescription,
  emptySprite,
  emptyTitle,
  entry,
  errorMessage,
  filtered,
  groups,
  indicatorSlots,
  leafId,
  leaves,
  loading,
  loadErrorTitle,
  onRetry,
  rowHref,
  onRowClick,
  rowActivationLabel,
  renderActions,
  renderBadge,
  rowTestId = "reference-tree-row",
}: ReferenceTreeProps<TLeaf, TGroup>) => {
  const shortcuts =
    rowHref || onRowClick ? referenceShortcuts : referenceNavigation;
  const shortcutGroup = useMemo(
    () => ({ ...shortcuts, title: shortcutGroupTitle }),
    [shortcuts, shortcutGroupTitle],
  );
  useWidgetShortcutGroup(shortcutGroup);
  const hasBadgeColumn = Boolean(badgeHeader);
  const rows = useMemo(
    () => (leaves ? referenceTreeRows(leaves, groups ?? []) : []),
    [groups, leaves],
  );

  const tableBodyRef = useRef<HTMLTableSectionElement>(null);
  const entryFocus = useTableEntryFocus(entry);
  const rowProps = useRovingRows({
    containerRef: tableBodyRef,
    rowSelector: "tr[data-active]",
    entryFocus,
    onActivate: (index, opener, event) => {
      const row = rows[index];
      if (!row) return;
      if (rowHref?.(row)) activateRowLink(event);
      else onRowClick?.(row, opener);
    },
  });

  if (loading && !leaves) {
    return (
      <div
        className={cn(
          fillStateClassName,
          renderActions && "editable-tree",
          referenceTreeActionsWidthClassName,
          actionsColumnWidthClassName,
          compact && compactReferenceTableFrameClassName,
        )}
      >
        <ReferenceTreeSkeleton
          compact={compact}
          hasBadgeColumn={hasBadgeColumn}
        />
      </div>
    );
  }

  if (errorMessage) {
    return (
      <div
        className={cn(
          fillStateClassName,
          compact && compactReferenceTableFrameClassName,
        )}
      >
        <div
          className="border-destructive bg-card border-2 p-4 shadow-[var(--shadow-pixel)]"
          role="alert"
        >
          <p className="text-destructive font-semibold">{loadErrorTitle}</p>
          <details className="text-muted-foreground mt-3 text-sm">
            <summary className="text-foreground cursor-pointer">
              API error
            </summary>
            <pre className="mt-2 overflow-auto font-mono text-xs whitespace-pre-wrap">
              {errorMessage}
            </pre>
          </details>
          {onRetry ? (
            <Button
              type="button"
              variant="outline"
              className="mt-4"
              onClick={onRetry}
            >
              <Reload aria-hidden="true" />
              Retry
            </Button>
          ) : null}
        </div>
      </div>
    );
  }

  if (!leaves || rows.length === 0) {
    return (
      <div
        className={cn(
          fillStateClassName,
          compact && compactReferenceTableFrameClassName,
        )}
      >
        <div className="bg-card flex flex-col items-start gap-3 border-2 border-[var(--border-ink)] p-6 shadow-[var(--shadow-pixel)]">
          {emptySprite}
          <div className="space-y-1">
            <p className="font-heading text-base font-semibold uppercase">
              {emptyTitle}
            </p>
            <p className="font-body text-muted-foreground max-w-prose text-sm">
              {filtered ? emptyFilteredDescription : emptyDescription}
            </p>
          </div>
          {emptyAction}
        </div>
      </div>
    );
  }

  return (
    <div
      className={cn(
        referenceTableFrameClassName,
        referenceTreeActionsWidthClassName,
        actionsColumnWidthClassName,
        compact && compactReferenceTableFrameClassName,
      )}
      data-testid={referenceTableFrameTestId}
    >
      <div
        className={cn(
          fillScrollerClassName,
          "@container relative",
          renderActions && "editable-tree",
        )}
        data-testid="reference-table-scroll"
        tabIndex={-1}
      >
        <table className="reference-table w-full table-fixed border-collapse text-sm">
          <thead className="text-foreground roomy-shell:sticky roomy-shell:top-0 roomy-shell:z-10 bg-[var(--table-header)]">
            <tr className="font-heading text-left text-xs font-semibold uppercase">
              <th
                scope="col"
                className={nameColumnWidthClass(hasBadgeColumn, compact)}
              >
                Name
              </th>
              {hasBadgeColumn ? (
                <th scope="col" className={badgeColumnWidthClass}>
                  {badgeHeader}
                </th>
              ) : null}
              {renderActions && (
                <th
                  scope="col"
                  className={actionsColumnWidthClass(hasBadgeColumn, compact)}
                />
              )}
            </tr>
          </thead>
          <tbody ref={tableBodyRef}>
            {rows.map((row, index) => {
              const rowKey = row.leaf
                ? String(leafId(row.leaf))
                : `group:${row.fqn}`;
              const rowHidden =
                row.leaf?.is_hidden ?? row.group?.is_hidden ?? false;
              const href = rowHref?.(row);
              const clickable = Boolean(
                href || (onRowClick && row.kind === "leaf"),
              );
              const name = (
                <FqnPath
                  value={row.fqn}
                  focusable={false}
                  leafClassName={
                    row.kind === "leaf" ? "font-semibold" : undefined
                  }
                />
              );
              return (
                <tr
                  key={rowKey}
                  data-testid={rowTestId}
                  className={cn(
                    "group/reference-row compact-shell:scroll-mb-[calc(5.5rem+env(safe-area-inset-bottom))] align-middle focus-visible:outline-none data-[active=true]:focus-within:bg-[color-mix(in_srgb,var(--band),var(--table-header)_28%)]",
                    index % 2 === 0 ? "bg-card" : "bg-[var(--band)]",
                    clickable && referenceTreeClickableRowClassName,
                  )}
                  aria-description={
                    clickable ? "Press Enter or Space to open." : undefined
                  }
                  aria-keyshortcuts={
                    clickable
                      ? "ArrowUp ArrowDown Home End Enter Space"
                      : "ArrowUp ArrowDown Home End"
                  }
                  aria-label={
                    clickable
                      ? (rowActivationLabel?.(row) ?? `Open ${row.fqn}`)
                      : undefined
                  }
                  {...rowProps(index, rowKey)}
                  onClick={(event) => {
                    if (href) {
                      activateRowLink(event);
                      return;
                    }
                    if (
                      !onRowClick ||
                      isInteractiveTarget(event.target, event.currentTarget)
                    ) {
                      return;
                    }
                    onRowClick(row, event.currentTarget);
                  }}
                >
                  <td className="min-w-0 px-3 py-2">
                    <div
                      className="flex min-w-0 items-center gap-2"
                      style={{
                        paddingLeft: `${Math.min(row.depth, 7) * 1.25}rem`,
                      }}
                    >
                      {href ? (
                        <Link
                          data-row-link
                          to={href}
                          aria-label={row.fqn}
                          className="min-w-0"
                        >
                          {name}
                        </Link>
                      ) : (
                        name
                      )}
                      {rowHidden ? (
                        <HiddenRowIndicator
                          label={
                            row.kind === "leaf" ? "Hidden item" : "Hidden group"
                          }
                        />
                      ) : null}
                    </div>
                  </td>
                  {hasBadgeColumn ? (
                    <td className="min-w-0 px-3 py-2">{renderBadge?.(row)}</td>
                  ) : null}
                  {renderActions && (
                    <td
                      className={cn(
                        "px-3 py-2",
                        compact && !hasBadgeColumn
                          ? "text-right"
                          : "text-center",
                      )}
                    >
                      <RowActions
                        actions={renderActions(row)}
                        foldable
                        indicatorSlots={indicatorSlots}
                      />
                    </td>
                  )}
                </tr>
              );
            })}
          </tbody>
        </table>
      </div>
    </div>
  );
};
