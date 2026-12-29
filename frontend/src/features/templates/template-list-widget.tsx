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
  useRestructureTarget,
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
  pageRead,
  widgetId,
}: WidgetProps<TemplateListWidgetConfig>) => {
  const searchInputId = useId();
  const controls = useWidgetControls(pageRead, widgetId);
  const { search, defaultSearch } = readReferenceListFilters(controls, config);
  const restructure = useRestructureTarget();
  const [notice, setNotice] = useState<Notice>();
  const templatesResource = useTemplateList(search);

  const showNotice = (message: string) => {
    templatesResource.whenSettled(() => {
      setNotice((current) => ({
        id: (current?.id ?? 0) + 1,
        message,
      }));
    });
  };

  const submitRestructure = async ({
    fromFqn,
    toFqn,
  }: RestructureSubmitInput) => {
    restructure.setErrorMessage(undefined);
    const result = await restructureLedgerTransactionTemplates({
      from_fqn: fromFqn,
      to_fqn: toFqn,
    });
    if (result.data) {
      restructureTransactionTemplates(fromFqn, toFqn);
      restructure.close();
      await refreshAfterTemplateMutation();
      showNotice(movedTemplateMessage(result.data.moved_count));
      return;
    }
    restructure.setErrorMessage(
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
                  onRestructurePath: restructure.open,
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
      {restructure.target ? (
        <RestructureDialog
          key={restructure.target.fqn}
          entityLabel="Template path"
          errorMessage={restructure.errorMessage}
          hint="Rename this template path or move its full subtree to an unoccupied destination."
          onClearError={() => {
            restructure.setErrorMessage(undefined);
          }}
          onClose={restructure.close}
          onSubmit={submitRestructure}
          target={restructure.target}
        />
      ) : null}
    </WidgetFrame>
  );
};
