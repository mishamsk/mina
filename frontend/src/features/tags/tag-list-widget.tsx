import { useId, useState } from "react";

import {
  apiErrorMessage,
  restructureLedgerTags,
  type Tag,
  type TagListWidgetConfig,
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
  referenceListEntry,
  ReferenceToolbar,
} from "@/features/reference";
import { WidgetFrame } from "@/features/widget-frame";
import { useWidgetControls } from "@/features/widget-url";
import type { WidgetProps } from "@/models/page-definition";
import { canLaunchEditor } from "@/store";

import { TagsPageContent } from "./tags-page-content";
import { TagsSidePanel } from "./tags-side-panel";
import { refreshTagsAfterMutation, useTagsResource } from "./use-tags-resource";

interface Notice {
  readonly id: number;
  readonly message: string;
  readonly tone: "error" | "success";
}

const movedTagMessage = (count: number): string =>
  `Moved ${count} ${count === 1 ? "tag" : "tags"}.`;

export const TagListWidget = ({
  config,
  pageId,
  widgetId,
}: WidgetProps<TagListWidgetConfig>) => {
  const controls = useWidgetControls(pageId, widgetId);
  const searchInputId = useId();
  const { includeHidden, search, defaultSearch, defaultIncludeHidden } =
    readReferenceListFilters(controls, config);
  const tagsPage = useTagsResource({ includeHidden, q: search });
  const [panelMode, setPanelMode] = useState<"create" | "edit" | undefined>();
  const [selectedTagId, setSelectedTagId] = useState<number | undefined>();
  const [openedTag, setOpenedTag] = useState<Tag | undefined>();
  const [panelOpener, setPanelOpener] = useState<HTMLElement | undefined>();
  const [restructure, setRestructure] = useState<
    RestructureTarget | undefined
  >();
  const [restructureError, setRestructureError] = useState<
    string | undefined
  >();
  const [notice, setNotice] = useState<Notice | undefined>();
  const snapshotTag = tagsPage.snapshot?.tags.find(
    (tag) => tag.tag_id === selectedTagId,
  );
  const selectedTag =
    snapshotTag ??
    (openedTag?.tag_id === selectedTagId ? openedTag : undefined);
  const showNotice = (message: string, tone: Notice["tone"] = "success") => {
    const publish = () =>
      setNotice((current) => ({ id: (current?.id ?? 0) + 1, message, tone }));
    if (tone === "error") publish();
    else tagsPage.whenSettled(publish);
  };

  const openCreatePanel = (opener: HTMLElement) => {
    if (!canLaunchEditor(`widget:${widgetId}`)) return;
    setRestructure(undefined);
    setRestructureError(undefined);
    setPanelOpener(opener);
    setSelectedTagId(undefined);
    setOpenedTag(undefined);
    setPanelMode("create");
  };

  const openEditPanel = (tag: Tag, opener: HTMLElement) => {
    if (!canLaunchEditor(`widget:${widgetId}`)) return;
    setRestructure(undefined);
    setRestructureError(undefined);
    setPanelOpener(opener);
    setSelectedTagId(tag.tag_id);
    setOpenedTag(tag);
    setPanelMode("edit");
  };

  const closePanel = () => {
    setPanelMode(undefined);
    setSelectedTagId(undefined);
    setOpenedTag(undefined);
  };

  const closeDeletedTagEditor = (tagId: number) => {
    if (panelMode === "edit" && selectedTagId === tagId) {
      closePanel();
    }
  };

  const openRestructureDialog = (fqn: string, opener: HTMLElement) => {
    setPanelMode(undefined);
    setSelectedTagId(undefined);
    setOpenedTag(undefined);
    setRestructureError(undefined);
    setRestructure({ fqn, opener });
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
    const result = await restructureLedgerTags({
      from_fqn: fromFqn,
      to_fqn: toFqn,
    });

    if (result.data) {
      closeRestructureDialog();
      await refreshTagsAfterMutation({ restructure: true });
      showNotice(movedTagMessage(result.data.moved_count));
      return;
    }

    setRestructureError(
      apiErrorMessage(result.error, "Tag path could not be moved."),
    );
  };

  return (
    <WidgetFrame
      title="Tags"
      add={
        config.read_only
          ? undefined
          : {
              label: "New tag",
              onAdd: openCreatePanel,
            }
      }
      className="flex min-h-0 flex-1 flex-col gap-3"
    >
      <WidgetToolbar>
        <ReferenceToolbar
          includeHidden={includeHidden}
          search={search}
          searchInputId={searchInputId}
          controls={controls}
          defaultSearch={defaultSearch}
          defaultIncludeHidden={defaultIncludeHidden}
          searchPlaceholder="Full tag path"
          toggleLabel="Include hidden"
          toggleOffTooltip="Include hidden tags"
          toggleOnTooltip="Hide hidden tags"
        />
      </WidgetToolbar>
      <div className="flex min-h-0 flex-1 flex-col">
        <TagsPageContent
          entry={referenceListEntry(config, tagsPage)}
          editor={
            config.read_only
              ? undefined
              : {
                  onEditTag: openEditPanel,
                  onTagDeleted: closeDeletedTagEditor,
                  onNotice: showNotice,
                  onRestructurePath: openRestructureDialog,
                }
          }
          search={search}
          tagsPage={tagsPage}
        />
      </div>
      <Toast
        key={notice?.id ?? "empty"}
        className={
          notice?.tone === "error"
            ? "text-destructive"
            : "text-[var(--color-money-in)]"
        }
        durationMs={toastDurationMs}
        message={notice?.message}
        onDismiss={() => {
          setNotice(undefined);
        }}
      />
      {!config.read_only && (
        <TagsSidePanel
          mode={panelMode ?? "create"}
          onClose={closePanel}
          onNotice={showNotice}
          open={Boolean(panelMode)}
          opener={panelOpener}
          tag={selectedTag}
        />
      )}
      {!config.read_only && restructure ? (
        <RestructureDialog
          key={restructure.fqn}
          entityLabel="Tag path"
          errorMessage={restructureError}
          hint="The whole tag subtree moves with this path."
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
