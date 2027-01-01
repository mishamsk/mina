import {
  Close,
  ExternalLink,
  Inbox,
  Play,
  Plus,
  Reload,
} from "pixelarticons/react";
import { type ReactNode, type RefObject, useState } from "react";
import { Link } from "react-router";

import {
  type ProviderBankAccount,
  type ProviderConnection,
  type ProviderResponse,
  type ProviderState,
  type SettingField,
} from "@/api";
import { ActionButton, ActionFailure } from "@/components/action-button";
import { ConfirmationDialog } from "@/components/confirmation-dialog";
import { Toast } from "@/components/toast";
import { focusWithoutTooltip } from "@/components/tooltip";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader } from "@/components/ui/card";
import { useReviewCount } from "@/features/match-links";
import {
  captureOverlayOpener,
  type OverlayOpener,
  restoreOverlayOpener,
} from "@/features/overlay-focus";
import {
  refreshProviderStatus,
  useProviderStatus,
} from "@/features/provider-status";
import { startPlaidTransactionLoad } from "@/features/report-loads";
import {
  SettingsCard,
  SettingsCardHeading,
  SettingsCardSkeleton,
  SettingsRead,
  type SettingsReadContentProps,
} from "@/features/setting-fields";
import { pageAddress } from "@/models/page-routes";
import { canLaunchEditor } from "@/store";
import { formatLocalCivilDate } from "@/utils/date";

import { ConnectionBlock } from "./connection-block";
import {
  MappingEditor,
  mappingEditorId,
  type MappingTarget,
} from "./mapping-editor";
import { plaid } from "./provider";
import { SignIns } from "./sign-ins";
import { usePlaidActions } from "./use-plaid-actions";

const StatusCard = ({
  children,
  heading,
  headingRef,
}: {
  readonly children: ReactNode;
  readonly heading: string;
  readonly headingRef?: RefObject<HTMLHeadingElement | null>;
}) => (
  <Card data-testid="plaid-status">
    <CardHeader>
      <SettingsCardHeading focusRef={headingRef}>{heading}</SettingsCardHeading>
    </CardHeader>
    <CardContent className="grid gap-3 font-sans text-sm">
      {children}
    </CardContent>
  </Card>
);

const MissingKeys = ({
  data: provider,
  focusTargetRef,
}: SettingsReadContentProps<ProviderResponse>) => (
  <StatusCard heading="Plaid is not configured" headingRef={focusTargetRef}>
    <p>Missing from the environment of the Mina process:</p>
    <ul className="grid justify-items-start gap-2">
      {provider.keys
        .filter((key) => !key.is_set)
        .map((key) => (
          <li key={key.name}>
            <code className="bg-muted border border-[var(--border-ink)] px-2 py-1 font-mono text-xs break-all">
              {key.name}
            </code>
          </li>
        ))}
    </ul>
    <p className="text-muted-foreground">
      Plaid needs both of its keys. Mina reads them when it starts and never
      stores or shows them.
    </p>
  </StatusCard>
);

const notices: Record<
  Exclude<ProviderState, "not_configured">,
  { readonly heading: string; readonly text: string }
> = {
  configuration_unreadable: {
    heading: "Provider configuration cannot be read",
    text: "Plaid stays off, and Mina leaves the file as it is.",
  },
  demo: {
    heading: "Demo",
    text: "Plaid is not contacted in demo. Mapping works on these made-up connections.",
  },
  ready: {
    heading: "Plaid is configured",
    text: "Both keys are set in the environment of the Mina process.",
  },
};

/** The host settings in the tab's words: an empty schedule means that nothing loads by itself. */
const hostSettings = (
  settings: readonly SettingField[],
): readonly SettingField[] =>
  settings.map((field) =>
    field.setting_key === "plaid.load_schedule_utc" && field.value === ""
      ? { ...field, value: "Only when asked" }
      : field,
  );

interface OpenDialog {
  /** The connection to disconnect; connecting a bank without one. */
  readonly connection?: ProviderConnection;
  readonly opener: OverlayOpener;
}

const disconnectFailureId = (connection: ProviderConnection) =>
  `disconnect:${connection.handle}`;
const connectFailureId = "connect";

const Connections = ({
  data,
  focusTargetRef,
}: SettingsReadContentProps<ProviderResponse>) => {
  const status = useProviderStatus() ?? data;
  const actions = usePlaidActions();
  const reviewCount = useReviewCount();
  const [dialog, setDialog] = useState<OpenDialog>();
  const [mappingTarget, setMappingTarget] = useState<MappingTarget>();

  const openDialog = (opener: HTMLElement, connection?: ProviderConnection) =>
    setDialog({ connection, opener: captureOverlayOpener(opener) });
  const closeDialog = () => {
    setDialog(undefined);
    window.requestAnimationFrame(() => restoreOverlayOpener(dialog?.opener));
  };

  const signIn = (at: string, connectionHandle?: string) =>
    actions.run({
      at,
      call: async () => {
        // Opened in the click itself: a browser blocks a tab that opens after a wait.
        const page = window.open("", "_blank");
        if (!page)
          return {
            failure:
              "The browser blocked the new tab. Allow Mina to open tabs, then try again.",
          };
        const result = await plaid.startSignIn(connectionHandle);
        if (result.data) {
          page.opener = null;
          page.location.replace(result.data.address);
        } else {
          page.close();
        }
        return result;
      },
      failure: "The sign-in could not be started.",
      notice: () => undefined,
    });
  const load = (readFromStart: boolean) =>
    void actions.run({
      call: () => startPlaidTransactionLoad(readFromStart),
      failure: "The load could not be started.",
      notice: () => "Load started.",
    });
  const unmap = (
    connection: ProviderConnection,
    bankAccount: ProviderBankAccount,
    state: "do_not_import" | "undecided",
    notice: string,
  ) =>
    actions.run({
      at: connection.handle,
      call: () =>
        plaid.setMapping({
          bank_account_handle: bankAccount.handle,
          connection_handle: connection.handle,
          state,
        }),
      failure: "The mapping could not be changed.",
      notice: () => notice,
    });

  const { heading, text } =
    notices[status.state === "not_configured" ? "ready" : status.state];
  const unavailable =
    status.state === "demo" ? "Unavailable in demo" : undefined;
  const disconnecting = dialog?.connection;

  return (
    <div className="grid gap-5">
      <div className="grid items-start gap-5 xl:grid-cols-2">
        <StatusCard heading={heading} headingRef={focusTargetRef}>
          {status.state === "configuration_unreadable" ? (
            <p>Reason: {status.reason}.</p>
          ) : null}
          <p>{text}</p>
          {status.state === "configuration_unreadable" ? null : (
            <>
              {status.connections.length === 0 ? (
                <p>No bank is connected yet.</p>
              ) : null}
              <div className="flex flex-wrap gap-3">
                <ActionButton
                  pending={actions.pending}
                  unavailable={unavailable}
                  variant="default"
                  onClick={openDialog}
                >
                  <Plus aria-hidden="true" />
                  Connect a bank
                </ActionButton>
                <ActionButton
                  pending={actions.pending}
                  unavailable={unavailable}
                  onClick={() => load(false)}
                >
                  <Play aria-hidden="true" />
                  Load now
                </ActionButton>
                <ActionButton
                  pending={actions.pending}
                  unavailable={unavailable}
                  onClick={() => load(true)}
                >
                  Load from the start
                </ActionButton>
                <ActionButton
                  pending={actions.pending}
                  unavailable={unavailable}
                  onClick={() =>
                    void actions.run({
                      call: plaid.refresh,
                      failure: "The connections could not be read.",
                      notice: () => "Health and balances read.",
                    })
                  }
                >
                  <Reload aria-hidden="true" />
                  Refresh
                </ActionButton>
                <Button asChild variant="outline">
                  <Link to={pageAddress("review")}>
                    <Inbox aria-hidden="true" />
                    {reviewCount > 0
                      ? `Review · ${reviewCount} waiting`
                      : "Review"}
                  </Link>
                </Button>
              </div>
              <ActionFailure message={actions.failureAt()} />
              {[...actions.signInFailures].map(([signIn, message]) => (
                <div key={signIn} className="flex items-start gap-3">
                  <div className="min-w-0 flex-1">
                    <ActionFailure message={message} />
                  </div>
                  <ActionButton
                    pending={false}
                    onClick={() => {
                      actions.dismissSignInFailure(signIn);
                      // The pressed button goes with its line.
                      focusTargetRef.current?.focus({ preventScroll: true });
                    }}
                  >
                    <Close aria-hidden="true" />
                    Dismiss
                  </ActionButton>
                </div>
              ))}
            </>
          )}
        </StatusCard>
        <SettingsCard
          fields={hostSettings(status.settings)}
          heading="Host settings"
        />
      </div>

      <SignIns actions={actions} status={status} />

      {status.connections.map((connection) => (
        <ConnectionBlock
          key={connection.handle}
          actions={actions}
          connection={connection}
          handlers={{
            onIgnore: (bankAccount, opener) => {
              const buttons = opener.parentElement;
              void unmap(
                connection,
                bankAccount,
                "do_not_import",
                "Marked do not import.",
              ).then(() =>
                window.requestAnimationFrame(() => {
                  // The pressed button is gone, and Map is the one that stays.
                  if (document.activeElement === document.body)
                    focusWithoutTooltip(buttons?.querySelector("button"));
                }),
              );
            },
            onMap: (bankAccount, opener) => {
              if (!canLaunchEditor(mappingEditorId)) return;
              setMappingTarget({ bankAccount, connection, opener });
            },
            onUnlink: (bankAccount) =>
              void unmap(
                connection,
                bankAccount,
                "undecided",
                "Unlinked. Imported transactions stay.",
              ),
          }}
          unavailable={unavailable}
          onDisconnect={(opener) => openDialog(opener, connection)}
          onRepair={() => void signIn(connection.handle, connection.handle)}
        />
      ))}

      {mappingTarget ? (
        <MappingEditor
          key={mappingTarget.bankAccount.handle}
          status={status}
          target={mappingTarget}
          onClose={() => setMappingTarget(undefined)}
          onSaved={async ({ bank_account: bankAccount, unlinked }) => {
            await refreshProviderStatus();
            setMappingTarget(undefined);
            const firstDay = bankAccount.mapping.first_day;
            actions.showNotice(
              [
                firstDay
                  ? `Mapped from ${formatLocalCivilDate(firstDay)}.`
                  : "Mapped.",
                unlinked ? `${unlinked.name} is unlinked.` : "",
              ]
                .join(" ")
                .trim(),
            );
          }}
        />
      ) : null}

      <ConfirmationDialog
        confirmIcon={<ExternalLink aria-hidden="true" />}
        confirmLabel="Open Plaid"
        confirmVariant="default"
        errorMessage={actions.failureAt(connectFailureId)}
        open={dialog !== undefined && !disconnecting}
        pending={actions.pending}
        pendingLabel="Opening"
        title="Connect a bank"
        onConfirm={() => {
          void signIn(connectFailureId).then((started) => {
            if (started) closeDialog();
          });
        }}
        onOpenChange={closeDialog}
      >
        <p>
          This uses one connection of your Plaid plan, and disconnecting later
          does not return it.
        </p>
        <p>
          You sign in on Plaid’s page in a new browser tab. Mina never sees your
          bank password.
        </p>
      </ConfirmationDialog>
      <ConfirmationDialog
        confirmLabel="Disconnect"
        errorMessage={
          disconnecting && actions.failureAt(disconnectFailureId(disconnecting))
        }
        open={disconnecting !== undefined}
        pending={actions.pending}
        pendingLabel="Disconnecting"
        title="Disconnect a bank"
        onConfirm={() => {
          if (!disconnecting) return;
          void actions
            .run({
              at: disconnectFailureId(disconnecting),
              call: () => plaid.disconnect(disconnecting.handle),
              failure: "The bank could not be disconnected.",
              notice: () => "Disconnected. Imported transactions stay.",
            })
            .then((done) => {
              if (done) closeDialog();
            });
        }}
        onOpenChange={closeDialog}
      >
        <p>
          Mina stops loading from {disconnecting?.bank_name}. Imported
          transactions stay.
        </p>
        <p>
          This does not return a connection to your Plaid plan. Connecting the
          bank again uses another one.
        </p>
      </ConfirmationDialog>
      <Toast
        key={actions.notice?.id ?? "empty"}
        className="text-[var(--color-money-in)]"
        message={actions.notice?.message}
        onDismiss={actions.dismissNotice}
      />
    </div>
  );
};

const PlaidContent = (props: SettingsReadContentProps<ProviderResponse>) =>
  props.data.state === "not_configured" ? (
    <MissingKeys {...props} />
  ) : (
    <Connections {...props} />
  );

/** The Plaid tab of Settings: the connections, what each bank account feeds, and the loads. */
export const PlaidSettingsTab = ({
  pageTitleRef,
}: {
  readonly pageTitleRef: RefObject<HTMLHeadingElement | null>;
}) => (
  <SettingsRead
    Content={PlaidContent}
    failure="Plaid status could not be loaded."
    pageTitleRef={pageTitleRef}
    read={refreshProviderStatus}
    skeleton={
      <div aria-label="Loading Plaid status" aria-busy="true">
        <SettingsCardSkeleton />
      </div>
    }
  />
);
