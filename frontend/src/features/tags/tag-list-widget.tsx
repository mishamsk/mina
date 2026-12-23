import { Plus } from "pixelarticons/react";
import { useContext, useId, useRef, useState } from "react";
import { useSearchParams } from "react-router";

import { apiErrorMessage, restructureLedgerTags, type Tag } from "@/api";
import { Toast, toastDurationMs } from "@/components/toast";
import { focusWithoutTooltip } from "@/components/tooltip";
import { Button } from "@/components/ui/button";
import {
  RestructureDialog,
  type RestructureSubmitInput,
} from "@/features/hierarchy";
import {
  readReferenceListFilters,
  referenceListEntry,
  ReferenceToolbar,
  ReferenceWidgetFrame,
} from "@/features/reference";
import { PrimaryWidgetContext, useWidgetUrl } from "@/features/widget-url";
import type {
  TagListWidgetConfig,
  WidgetProps,
} from "@/models/page-definition";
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
  widgetId,
}: WidgetProps<TagListWidgetConfig>) => {
  const [searchParams, setSearchParams] = useSearchParams();
  const widgetUrl = useWidgetUrl(widgetId);
  const primary = useContext(PrimaryWidgetContext) === widgetId;
  const searchInputId = useId();
  const { includeHidden, search, defaultSearch, defaultIncludeHidden } =
    readReferenceListFilters(searchParams, widgetUrl, config);
  const tagsPage = useTagsResource({ includeHidden, q: search });
  const [panelMode, setPanelMode] = useState<"create" | "edit" | undefined>();
  const [selectedTagId, setSelectedTagId] = useState<number | undefined>();
  const [openedTag, setOpenedTag] = useState<Tag | undefined>();
  const [restructurePath, setRestructurePath] = useState<string | undefined>();
  const [restructureError, setRestructureError] = useState<
    string | undefined
  >();
  const [notice, setNotice] = useState<Notice | undefined>();
  const createTagButtonRef = useRef<HTMLButtonElement | null>(null);
  const panelOpenerRef = useRef<HTMLElement | null>(null);
  const restructureOpenerRef = useRef<HTMLElement | null>(null);
  const snapshotTag = tagsPage.snapshot?.tags.find(
    (tag) => tag.tag_id === selectedTagId,
  );
  const selectedTag =
    snapshotTag ??
    (openedTag?.tag_id === selectedTagId ? openedTag : undefined);
  const showNotice = (message: string, tone: Notice["tone"] = "success") => {
    setNotice((current) => ({
      id: (current?.id ?? 0) + 1,
      message,
      tone,
    }));
  };

  const restorePanelOpenerFocus = () => {
    const opener = panelOpenerRef.current;
    panelOpenerRef.current = null;
    const target = opener?.isConnected ? opener : createTagButtonRef.current;
    if (target) {
      window.requestAnimationFrame(() => {
        target.focus({ preventScroll: true });
      });
    }
  };

  const openCreatePanel = (opener: HTMLElement) => {
    if (!canLaunchEditor(`widget:${widgetId}`)) return;
    setRestructurePath(undefined);
    setRestructureError(undefined);
    restructureOpenerRef.current = null;
    panelOpenerRef.current = opener;
    setSelectedTagId(undefined);
    setOpenedTag(undefined);
    setPanelMode("create");
  };

  const openEditPanel = (tag: Tag, opener: HTMLElement) => {
    if (!canLaunchEditor(`widget:${widgetId}`)) return;
    setRestructurePath(undefined);
    setRestructureError(undefined);
    restructureOpenerRef.current = null;
    panelOpenerRef.current = opener;
    setSelectedTagId(tag.tag_id);
    setOpenedTag(tag);
    setPanelMode("edit");
  };

  const closePanel = () => {
    setPanelMode(undefined);
    setSelectedTagId(undefined);
    setOpenedTag(undefined);
    restorePanelOpenerFocus();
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
    panelOpenerRef.current = null;
    restructureOpenerRef.current = opener;
    setRestructureError(undefined);
    setRestructurePath(fqn);
  };

  const restoreRestructureOpenerFocus = () => {
    const opener = restructureOpenerRef.current;
    restructureOpenerRef.current = null;
    const target = opener?.isConnected ? opener : createTagButtonRef.current;
    if (target) {
      window.requestAnimationFrame(() => {
        focusWithoutTooltip(target, { preventScroll: true });
      });
    }
  };

  const closeRestructureDialog = ({
    restoreFocus = true,
  }: { readonly restoreFocus?: boolean } = {}) => {
    setRestructurePath(undefined);
    setRestructureError(undefined);
    if (restoreFocus) {
      restoreRestructureOpenerFocus();
    }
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
      closeRestructureDialog({ restoreFocus: false });
      const refreshed = await refreshTagsAfterMutation({ restructure: true });
      if (refreshed) {
        showNotice(movedTagMessage(result.data.moved_count));
      }
      restoreRestructureOpenerFocus();
      return;
    }

    setRestructureError(
      apiErrorMessage(result.error, "Tag path could not be moved."),
    );
  };

  return (
    <ReferenceWidgetFrame
      title="Tags"
      primary={primary}

      action={
        <Button
          ref={createTagButtonRef}
          type="button"
          onClick={(event) => {
            openCreatePanel(event.currentTarget);
          }}
        >
          <Plus aria-hidden="true" />
          New tag
        </Button>
      }
      toolbar={
        <ReferenceToolbar
          includeHidden={includeHidden}
          search={search}
          searchInputId={searchInputId}
          widgetUrl={widgetUrl}
          defaultSearch={defaultSearch}
          defaultIncludeHidden={defaultIncludeHidden}
          searchPlaceholder="Full tag path"
          setSearchParams={setSearchParams}
          toggleLabel="Include hidden"
          toggleOffTooltip="Include hidden tags"
          toggleOnTooltip="Hide hidden tags"
        />
      }
    >
      <TagsPageContent
        entry={primary ? referenceListEntry(config, tagsPage) : undefined}
        searchInputId={searchInputId}
        onEditTag={openEditPanel}
        onTagDeleted={closeDeletedTagEditor}
        onNotice={showNotice}
        onRestructurePath={openRestructureDialog}
        search={search}
        tagsPage={tagsPage}
      />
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
      <TagsSidePanel
        mode={panelMode ?? "create"}
        onClose={closePanel}
        onNotice={showNotice}
        open={Boolean(panelMode)}
        tag={selectedTag}
      />
      {restructurePath ? (
        <RestructureDialog
          key={restructurePath}
          entityLabel="Tag path"
          errorMessage={restructureError}
          fromFqn={restructurePath}
          hint="The whole tag subtree moves with this path."
          onClearError={() => {
            setRestructureError(undefined);
          }}
          onClose={closeRestructureDialog}
          onSubmit={submitRestructure}
        />
      ) : null}
    </ReferenceWidgetFrame>
  );
};
