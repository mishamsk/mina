import {
  ArrowsHorizontal,
  Pencil,
  Play,
  Plus,
  Repeat,
  Trash,
} from "pixelarticons/react";
import { useRef, useState } from "react";

import type { TransactionTemplate } from "@/api";
import { apiErrorMessage, deleteTransactionTemplateById } from "@/api";
import { ConfirmationDialog } from "@/components/confirmation-dialog";
import { ReferenceEntityDeleteDescription } from "@/components/reference-entity-delete-description";
import type { RowAction } from "@/components/row-actions";
import { focusWithoutTooltip } from "@/components/tooltip";
import { Button } from "@/components/ui/button";
import { captureTransactionEntryLaunchContext } from "@/features/ledger";
import {
  captureOverlayOpener,
  type OverlayOpener,
  restoreOverlayOpener,
} from "@/features/overlay-focus";
import { recurringDefinitionRecordsFromTemplate } from "@/features/recurring";
import { ReferenceTree, type ReferenceTreeRow } from "@/features/reference";
import {
  openNewRecurringDefinitionEditor,
  openTransactionEntryTemplate,
  removeTransactionTemplate,
} from "@/store";

import {
  refreshAfterTemplateMutation,
  type useTemplateList,
} from "./use-transaction-templates-resource";

interface TemplateTreeLeaf extends TransactionTemplate {
  readonly is_hidden: false;
}

interface TemplateTreeGroup {
  readonly fqn: string;
  readonly is_hidden: false;
}

interface TemplatesPageContentProps {
  readonly templatesResource: ReturnType<typeof useTemplateList>;
  readonly defaultSearch: string;
  readonly editor?: {
    readonly onCreateTemplate: (opener: HTMLElement) => void;
    readonly onEditTemplate: (
      template: TransactionTemplate,
      opener: HTMLElement,
    ) => void;
    readonly onNotice: (message: string) => void;
    readonly onRestructurePath: (fqn: string, opener: HTMLElement) => void;
  };
  readonly search: string;
  readonly searchInputId: string;
}

type DeleteTarget = {
  readonly opener: OverlayOpener;
  readonly template: TransactionTemplate;
};

const visibleTemplatesFocusTarget = (
  searchInputId: string,
  fallback: HTMLElement | null,
): HTMLElement | null => {
  const searchField = document.getElementById(searchInputId);
  if (searchField?.getClientRects().length) {
    return searchField;
  }
  const controlsTrigger = document.querySelector<HTMLElement>(
    "[data-mobile-table-controls-trigger]",
  );
  return controlsTrigger?.getClientRects().length ? controlsTrigger : fallback;
};

const templateGroups = (
  templates: readonly TransactionTemplate[],
): readonly TemplateTreeGroup[] => {
  const groups = new Set<string>();
  for (const template of templates) {
    const segments = template.fqn.split(":");
    for (let index = 1; index < segments.length; index += 1) {
      groups.add(segments.slice(0, index).join(":"));
    }
  }
  return [...groups].map((fqn) => ({ fqn, is_hidden: false }));
};

const templateSummary = (template: TransactionTemplate): string => {
  const records = template.records.filter((record) => !record.tombstoned_at);
  const accounts = records.filter(
    (record) => record.account_id !== null,
  ).length;
  const amounts = records.filter((record) => record.amount !== null).length;
  return `${records.length} ${records.length === 1 ? "record" : "records"} · ${accounts} ${accounts === 1 ? "account" : "accounts"} · ${amounts} ${amounts === 1 ? "amount" : "amounts"}`;
};

const TemplateEmptySprite = () => (
  <svg
    aria-hidden="true"
    className="size-12"
    data-testid="templates-empty-sprite"
    shapeRendering="crispEdges"
    viewBox="0 0 48 48"
  >
    <path
      d="M6 10h24v4h12v28H6z"
      fill="var(--color-class-adjustment-bright)"
      stroke="var(--border-ink)"
      strokeWidth="4"
    />
    <path d="M12 20h24v4H12zm0 8h16v4H12z" fill="var(--table-header)" />
    <path d="M32 28h4v4h-4z" fill="var(--color-class-income-bright)" />
  </svg>
);

export const TemplatesPageContent = ({
  templatesResource,
  defaultSearch,
  editor,
  search,
  searchInputId,
}: TemplatesPageContentProps) => {
  const normalizedSearch = search.trim();
  const focusFallbackRef = useRef<HTMLDivElement | null>(null);
  const [deleteTarget, setDeleteTarget] = useState<DeleteTarget>();
  const [deleteErrorMessage, setDeleteErrorMessage] = useState<string>();
  const [deleting, setDeleting] = useState(false);
  const { snapshot, loading } = templatesResource;
  const actionable = editor && templatesResource.actionable;
  const displayedTemplates = snapshot?.templates ?? [];
  const leaves: readonly TemplateTreeLeaf[] = displayedTemplates.map(
    (template) => ({
      ...template,
      is_hidden: false,
    }),
  );
  const groups = templateGroups(displayedTemplates);

  const closeDeleteDialog = () => {
    if (deleting) {
      return;
    }
    const opener = deleteTarget?.opener;
    setDeleteTarget(undefined);
    setDeleteErrorMessage(undefined);
    window.requestAnimationFrame(() => {
      restoreOverlayOpener(opener);
    });
  };

  const confirmDelete = async () => {
    if (!deleteTarget || deleting) {
      return;
    }
    setDeleting(true);
    setDeleteErrorMessage(undefined);
    const result = await deleteTransactionTemplateById(
      deleteTarget.template.transaction_template_id,
    );
    if (result.data !== undefined || !result.error) {
      removeTransactionTemplate(deleteTarget.template.transaction_template_id);
      await refreshAfterTemplateMutation();
      setDeleteTarget(undefined);
      setDeleting(false);
      editor?.onNotice("Template deleted.");
      window.requestAnimationFrame(() => {
        templatesResource.whenSettled(() =>
          restoreOverlayOpener(deleteTarget.opener),
        );
      });
      return;
    }
    setDeleting(false);
    setDeleteErrorMessage(
      apiErrorMessage(result.error, "Template could not be deleted."),
    );
  };

  const renderActions = (
    row: ReferenceTreeRow<TemplateTreeLeaf, TemplateTreeGroup>,
  ): readonly RowAction[] => {
    if (!actionable) return [];
    const moveAction: RowAction = {
      icon: <ArrowsHorizontal aria-hidden="true" />,
      label: "Move or rename",
      onSelect: (opener) => {
        opener.blur();
        editor.onRestructurePath(row.fqn, opener);
      },
    };
    if (!row.leaf) {
      return [moveAction];
    }
    return [
      {
        icon: <Play aria-hidden="true" />,
        label: "Use template",
        onSelect: (opener) => {
          openTransactionEntryTemplate(
            opener,
            row.leaf!,
            captureTransactionEntryLaunchContext(),
          );
        },
      },
      {
        icon: <Pencil aria-hidden="true" />,
        label: "Edit template",
        onSelect: (opener) => {
          editor.onEditTemplate(row.leaf!, opener);
        },
      },
      {
        icon: <Repeat aria-hidden="true" />,
        label: "Create recurring",
        onSelect: (opener) => {
          openNewRecurringDefinitionEditor(
            opener,
            recurringDefinitionRecordsFromTemplate(row.leaf!),
          );
        },
      },
      moveAction,
      {
        icon: <Trash aria-hidden="true" />,
        label: "Delete template",
        onSelect: (opener) => {
          setDeleteErrorMessage(undefined);
          setDeleteTarget({
            opener: captureOverlayOpener(opener),
            template: row.leaf!,
          });
        },
      },
    ];
  };

  const refreshErrorMessage = snapshot
    ? templatesResource.errorMessage
    : undefined;
  const loadErrorMessage = snapshot
    ? undefined
    : templatesResource.errorMessage;
  const retryTemplates = () => {
    focusWithoutTooltip(
      visibleTemplatesFocusTarget(searchInputId, focusFallbackRef.current),
      {
        preventScroll: true,
      },
    );
    templatesResource.retry();
  };

  return (
    <div
      ref={focusFallbackRef}
      className="flex min-h-0 flex-1 flex-col gap-3"
      tabIndex={-1}
    >
      {refreshErrorMessage ? (
        <div
          className="border-destructive bg-card flex flex-wrap items-center justify-between gap-3 border-2 p-3 shadow-[var(--shadow-pixel)]"
          role="alert"
        >
          <div>
            <p className="text-destructive font-semibold">
              Templates could not be refreshed.
            </p>
            <p className="text-muted-foreground text-sm">
              Showing the last loaded template tree.
            </p>
            <details className="text-muted-foreground mt-3 text-sm">
              <summary className="text-foreground cursor-pointer">
                API error
              </summary>
              <pre className="mt-2 overflow-auto font-mono text-xs whitespace-pre-wrap">
                {refreshErrorMessage}
              </pre>
            </details>
          </div>
          <Button type="button" variant="outline" onClick={retryTemplates}>
            Retry
          </Button>
        </div>
      ) : null}
      <ReferenceTree
        shortcutGroupTitle="Templates"
        badgeHeader="Defaults"
        emptyDescription="Reusable transaction shapes will appear here once templates exist."
        emptyFilteredDescription="No templates match the current full-path search."
        emptySprite={<TemplateEmptySprite />}
        emptyTitle="No templates"
        emptyAction={
          editor && (
            <Button
              type="button"
              onClick={(event) => {
                editor.onCreateTemplate(event.currentTarget);
              }}
            >
              <Plus aria-hidden="true" />
              New template
            </Button>
          )
        }
        errorMessage={loadErrorMessage}
        filtered={normalizedSearch !== ""}
        groups={groups}
        leafId={(template) => template.transaction_template_id}
        leaves={snapshot ? leaves : undefined}
        entry={{
          identity: defaultSearch,
          initialResultReady: !loading && Boolean(snapshot || loadErrorMessage),
        }}
        loading={loading}
        loadErrorTitle="Templates could not be loaded."
        onRetry={retryTemplates}
        onRowClick={
          !actionable
            ? undefined
            : (row, opener) => {
                if (row.leaf) {
                  editor.onEditTemplate(row.leaf, opener);
                }
              }
        }
        renderActions={editor ? renderActions : undefined}
        renderBadge={(row) =>
          row.leaf ? (
            <span className="font-mono text-xs">
              {templateSummary(row.leaf)}
            </span>
          ) : null
        }
        rowTestId="templates-tree-row"
        rowActivationLabel={(row) => `Edit template ${row.fqn}`}
      />
      <ConfirmationDialog
        confirmIcon={<Trash aria-hidden="true" />}
        confirmLabel="Delete template"
        errorMessage={deleteErrorMessage}
        open={Boolean(deleteTarget)}
        pending={deleting}
        pendingLabel="Deleting"
        title="Delete template"
        onConfirm={() => {
          void confirmDelete();
        }}
        onOpenChange={(open) => {
          if (!open) {
            closeDeleteDialog();
          }
        }}
      >
        {deleteTarget ? (
          <ReferenceEntityDeleteDescription
            name={deleteTarget.template.fqn}
            noun="template"
          />
        ) : null}
      </ConfirmationDialog>
    </div>
  );
};
