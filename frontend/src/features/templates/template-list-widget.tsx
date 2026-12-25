import { useId, useState } from "react";

import {
  apiErrorMessage,
  restructureLedgerTransactionTemplates,
  type TemplateListWidgetConfig,
} from "@/api";
import { Toast, toastDurationMs } from "@/components/toast";
import { WidgetToolbar } from "@/features/app-shell";
import {
  RestructureDialog,
  type RestructureSubmitInput,
  type RestructureTarget,
} from "@/features/hierarchy";
import {
  readReferenceListFilters,
  ReferenceToolbar,
} from "@/features/reference";
import { WidgetFrame } from "@/features/widget-frame";
import { useWidgetControls } from "@/features/widget-url";
import type { WidgetProps } from "@/models/page-definition";
import {
  openEditTemplateEditor,
  openNewTemplateEditor,
  restructureTransactionTemplates,
  useTemplateEditorView,
} from "@/store";

import { TemplatesPageContent } from "./templates-page-content";
import {
  refreshAfterTemplateMutation,
  useTemplateList,
} from "./use-transaction-templates-resource";

interface Notice {
  readonly id: number;
  readonly message: string;
}

const movedTemplateMessage = (count: number): string =>
  `Moved ${count} ${count === 1 ? "template" : "templates"}.`;

export const TemplateListWidget = ({
  config,
  pageId,
  widgetId,
}: WidgetProps<TemplateListWidgetConfig>) => {
  const searchInputId = useId();
  const controls = useWidgetControls(pageId, widgetId);
  const { search, defaultSearch } = readReferenceListFilters(controls, config);
  const [restructure, setRestructure] = useState<RestructureTarget>();
  const [restructureError, setRestructureError] = useState<string>();
  const [notice, setNotice] = useState<Notice>();
  const templatesResource = useTemplateList(search);
  const templateEditor = useTemplateEditorView();

  const showNotice = (message: string) => {
    templatesResource.whenSettled(() => {
      setNotice((current) => ({
        id: (current?.id ?? 0) + 1,
        message,
      }));
    });
  };

  const closeRestructureDialog = () => {
    setRestructure(undefined);
    setRestructureError(undefined);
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
      await refreshAfterTemplateMutation();
      showNotice(movedTemplateMessage(result.data.moved_count));
      return;
    }
    setRestructureError(
      apiErrorMessage(result.error, "Template path could not be moved."),
    );
  };

  return (
    <WidgetFrame
      title="Templates"
      add={
        config.read_only
          ? undefined
          : { label: "New template", onAdd: openNewTemplateEditor }
      }
      className="flex min-h-0 flex-1 flex-col gap-3"
    >
      <WidgetToolbar>
        <ReferenceToolbar
          includeHidden={false}
          search={search}
          searchInputId={searchInputId}
          controls={controls}
          defaultSearch={defaultSearch}
          searchPlaceholder="Full template path"
          showIncludeHiddenToggle={false}
        />
      </WidgetToolbar>
      <div className="flex min-h-0 flex-1 flex-col">
        <TemplatesPageContent
          templatesResource={templatesResource}
          defaultSearch={defaultSearch}
          searchInputId={searchInputId}
          editor={
            config.read_only
              ? undefined
              : {
                  onCreateTemplate: openNewTemplateEditor,
                  onEditTemplate: openEditTemplateEditor,
                  onNotice: showNotice,
                  onRestructurePath: (fqn, opener) => {
                    setRestructureError(undefined);
                    setRestructure({ fqn, opener });
                  },
                }
          }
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
      {!config.read_only && restructure ? (
        <RestructureDialog
          key={restructure.fqn}
          entityLabel="Template path"
          errorMessage={restructureError}
          escapeDisabled={templateEditor.open}
          hint="Rename this template path or move its full subtree to an unoccupied destination."
          onClearError={() => {
            setRestructureError(undefined);
          }}
          onClose={closeRestructureDialog}
          onSubmit={submitRestructure}
          target={restructure}
        />
      ) : null}
    </WidgetFrame>
  );
};
