import { Plus } from "pixelarticons/react";
import { useId, useRef, useState } from "react";
import { useSearchParams } from "react-router";

import { apiErrorMessage, restructureLedgerTransactionTemplates } from "@/api";
import { Toast, toastDurationMs } from "@/components/toast";
import { focusWithoutTooltip } from "@/components/tooltip";
import { Button } from "@/components/ui/button";
import {
  RestructureDialog,
  type RestructureSubmitInput,
} from "@/features/hierarchy";
import { ReferenceToolbar, ReferenceWidgetFrame } from "@/features/reference";
import { useWidgetUrl } from "@/features/widget-url";
import type {
  TemplateListWidgetConfig,
  WidgetProps,
} from "@/models/page-definition";
import {
  openEditTemplateEditor,
  openNewTemplateEditor,
  restructureTransactionTemplates,
  useAuthenticationView,
  useTemplateEditorView,
} from "@/store";

import { TemplatesPageContent } from "./templates-page-content";
import { refreshTransactionTemplates } from "./use-transaction-templates-resource";

interface Notice {
  readonly id: number;
  readonly message: string;
}

const movedTemplateMessage = (count: number): string =>
  `Moved ${count} ${count === 1 ? "template" : "templates"}.`;

export const TemplateListWidget = ({
  config,
  widgetId,
}: WidgetProps<TemplateListWidgetConfig>) => {
  const [searchParams, setSearchParams] = useSearchParams();
  const searchInputId = useId();
  const widgetUrl = useWidgetUrl(widgetId);
  const defaultSearch = config.q?.trim() ?? "";
  const search = widgetUrl.read(searchParams, "q", [defaultSearch])[0] ?? "";
  const [restructurePath, setRestructurePath] = useState<string>();
  const [restructureError, setRestructureError] = useState<string>();
  const [notice, setNotice] = useState<Notice>();
  const restructureOpenerRef = useRef<HTMLElement | null>(null);
  const templateEditor = useTemplateEditorView();
  const canLaunchEditor =
    useAuthenticationView().householdReady && !searchParams.get("entry");

  const showNotice = (message: string) => {
    setNotice((current) => ({
      id: (current?.id ?? 0) + 1,
      message,
    }));
  };

  const restoreRestructureFocus = () => {
    const opener = restructureOpenerRef.current;
    restructureOpenerRef.current = null;
    const searchField = document.getElementById(searchInputId);
    const controlsTrigger = document.querySelector<HTMLElement>(
      "[data-mobile-table-controls-trigger]",
    );
    window.requestAnimationFrame(() => {
      focusWithoutTooltip(
        opener?.isConnected && opener.getClientRects().length
          ? opener
          : searchField instanceof HTMLElement &&
              searchField.getClientRects().length
            ? searchField
            : controlsTrigger?.getClientRects().length
              ? controlsTrigger
              : null,
        { preventScroll: true },
      );
    });
  };

  const closeRestructureDialog = (restoreFocus = true) => {
    setRestructurePath(undefined);
    setRestructureError(undefined);
    if (restoreFocus) {
      restoreRestructureFocus();
    }
  };

  const submitRestructure = async ({
    fromFqn,
    toFqn,
  }: RestructureSubmitInput) => {
    setRestructureError(undefined);
    const result = await restructureLedgerTransactionTemplates({
      from_fqn: fromFqn,
      to_fqn: toFqn,
    });
    if (result.data) {
      restructureTransactionTemplates(fromFqn, toFqn);
      closeRestructureDialog();
      showNotice(movedTemplateMessage(result.data.moved_count));
      void refreshTransactionTemplates();
      return;
    }
    setRestructureError(
      apiErrorMessage(result.error, "Template path could not be moved."),
    );
  };

  return (
    <ReferenceWidgetFrame
      widgetId={widgetId}
      title="Templates"
      action={
        <Button
          type="button"
          disabled={!canLaunchEditor}
          data-template-editor-restore-target
          onClick={(event) => {
            openNewTemplateEditor(event.currentTarget);
          }}
        >
          <Plus aria-hidden="true" />
          New template
        </Button>
      }
      toolbar={
        <ReferenceToolbar
          includeHidden={false}
          search={search}
          searchInputId={searchInputId}
          widgetUrl={widgetUrl}
          defaultSearch={defaultSearch}
          searchPlaceholder="Full template path"
          setSearchParams={setSearchParams}
          showIncludeHiddenToggle={false}
        />
      }
    >
      <div className="flex min-h-0 flex-1 flex-col">
        <TemplatesPageContent
          canLaunchEditor={canLaunchEditor}
          searchInputId={searchInputId}
          onCreateTemplate={openNewTemplateEditor}
          onEditTemplate={(template, opener) => {
            openEditTemplateEditor(template, opener);
          }}
          onNotice={showNotice}
          onRestructurePath={(fqn, opener) => {
            restructureOpenerRef.current = opener;
            setRestructureError(undefined);
            setRestructurePath(fqn);
          }}
          search={search}
        />
      </div>
      <Toast
        key={notice?.id ?? "empty"}
        className="text-[var(--color-money-in)]"
        durationMs={toastDurationMs}
        message={notice?.message}
        onDismiss={() => {
          setNotice(undefined);
        }}
      />
      {restructurePath ? (
        <RestructureDialog
          key={restructurePath}
          entityLabel="Template path"
          errorMessage={restructureError}
          escapeDisabled={templateEditor.open}
          fromFqn={restructurePath}
          hint="Rename this template path or move its full subtree to an unoccupied destination."
          onClearError={() => {
            setRestructureError(undefined);
          }}
          onClose={() => {
            closeRestructureDialog();
          }}
          onSubmit={submitRestructure}
        />
      ) : null}
    </ReferenceWidgetFrame>
  );
};
