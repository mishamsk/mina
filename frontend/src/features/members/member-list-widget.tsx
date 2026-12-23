import { Plus } from "pixelarticons/react";
import { useContext, useId, useRef, useState } from "react";
import { useSearchParams } from "react-router";

import type { Member } from "@/api";
import { Toast, toastDurationMs } from "@/components/toast";
import { Button } from "@/components/ui/button";
import {
  referenceKeys,
  referenceListEntry,
  ReferenceToolbar,
  ReferenceWidgetFrame,
} from "@/features/reference";
import { PrimaryWidgetContext, useWidgetUrl } from "@/features/widget-url";
import type {
  MemberListWidgetConfig,
  WidgetProps,
} from "@/models/page-definition";
import { canLaunchEditor } from "@/store";

import { MembersPageContent } from "./members-page-content";
import { MembersSidePanel } from "./members-side-panel";
import { useMembersResource } from "./use-members-resource";

interface Notice {
  readonly id: number;
  readonly message: string;
}

export const MemberListWidget = ({
  config,
  widgetId,
}: WidgetProps<MemberListWidgetConfig>) => {
  const [searchParams, setSearchParams] = useSearchParams();
  const searchInputId = useId();
  const widgetUrl = useWidgetUrl(widgetId);
  const primary = useContext(PrimaryWidgetContext) === widgetId;
  const defaultSearch = config.q?.trim() ?? "";
  const search =
    widgetUrl.read(searchParams, referenceKeys.search, [defaultSearch])[0] ??
    "";
  const defaultIncludeHidden = config.include_hidden ?? false;
  const includeHidden =
    widgetUrl.read(searchParams, referenceKeys.hidden, [
      String(defaultIncludeHidden),
    ])[0] === "true";
  const membersPage = useMembersResource({ includeHidden, q: search });
  const [panelMode, setPanelMode] = useState<"create" | "edit" | undefined>();
  const [selectedMemberId, setSelectedMemberId] = useState<
    number | undefined
  >();
  const [openedMember, setOpenedMember] = useState<Member | undefined>();
  const [notice, setNotice] = useState<Notice | undefined>();
  const createMemberButtonRef = useRef<HTMLButtonElement | null>(null);
  const panelOpenerRef = useRef<HTMLElement | null>(null);
  const snapshotMember = membersPage.snapshot?.members.find(
    (member) => member.member_id === selectedMemberId,
  );
  const selectedMember =
    snapshotMember ??
    (openedMember?.member_id === selectedMemberId ? openedMember : undefined);

  const showNotice = (message: string) => {
    setNotice((current) => ({
      id: (current?.id ?? 0) + 1,
      message,
    }));
  };

  const restorePanelOpenerFocus = () => {
    const opener = panelOpenerRef.current;
    panelOpenerRef.current = null;
    const target = opener?.isConnected ? opener : createMemberButtonRef.current;
    if (target) {
      window.requestAnimationFrame(() => {
        target.focus({ preventScroll: true });
      });
    }
  };

  const openCreatePanel = (opener: HTMLElement) => {
    if (!canLaunchEditor(`widget:${widgetId}`)) return;
    panelOpenerRef.current = opener;
    setSelectedMemberId(undefined);
    setOpenedMember(undefined);
    setPanelMode("create");
  };

  const openEditPanel = (member: Member, opener: HTMLElement) => {
    if (!canLaunchEditor(`widget:${widgetId}`)) return;
    panelOpenerRef.current = opener;
    setSelectedMemberId(member.member_id);
    setOpenedMember(member);
    setPanelMode("edit");
  };

  const closePanel = () => {
    setPanelMode(undefined);
    setSelectedMemberId(undefined);
    setOpenedMember(undefined);
    restorePanelOpenerFocus();
  };

  const closeDeletedMemberEditor = (memberId: number) => {
    if (panelMode === "edit" && selectedMemberId === memberId) {
      closePanel();
    }
  };

  return (
    <ReferenceWidgetFrame
      title="Members"
      primary={primary}
      action={
        <Button
          ref={createMemberButtonRef}
          type="button"
          onClick={(event) => {
            openCreatePanel(event.currentTarget);
          }}
        >
          <Plus aria-hidden="true" />
          New member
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
          searchPlaceholder="Member name"
          setSearchParams={setSearchParams}
          toggleLabel="Include hidden"
          toggleOffTooltip="Include hidden members"
          toggleOnTooltip="Hide hidden members"
        />
      }
    >
      <MembersPageContent
        entry={primary ? referenceListEntry(config, membersPage) : undefined}
        searchInputId={searchInputId}
        includeHidden={includeHidden}
        membersPage={membersPage}
        onEditMember={openEditPanel}
        onMemberDeleted={closeDeletedMemberEditor}
        onNotice={showNotice}
        search={search}
      />
      <Toast
        key={notice?.id ?? "empty"}
        className="text-[var(--color-money-in)]"
        durationMs={toastDurationMs}
        message={notice?.message}
        onDismiss={() => {
          setNotice(undefined);
        }}
      />
      <MembersSidePanel
        includeHidden={includeHidden}
        member={selectedMember}
        mode={panelMode ?? "create"}
        onClose={closePanel}
        onNotice={showNotice}
        open={Boolean(panelMode)}
      />
    </ReferenceWidgetFrame>
  );
};
