import { Search } from "pixelarticons/react";
import { useMemo, useState } from "react";

import {
  apiErrorMessage,
  approveMatchLinks,
  findMatchLinks,
  type MatchLink,
  type SkippedMatchLink,
} from "@/api";
import { ActionButton, ActionFailure } from "@/components/action-button";
import { ErrorState } from "@/components/error-state";
import { Toast } from "@/components/toast";
import { Button } from "@/components/ui/button";
import { Card, CardContent } from "@/components/ui/card";
import { Skeleton } from "@/components/ui/skeleton";
import {
  buildLookupMaps,
  parsePositiveInteger,
  refreshAfterTransactionWrite,
  useLedgerLookupsResource,
} from "@/features/ledger";
import {
  captureOverlayOpener,
  restoreOverlayOpener,
} from "@/features/overlay-focus";
import { refreshAfterRecurringDefinitionConfirmation } from "@/features/recurring";
import { WidgetFrame } from "@/features/widget-frame";
import { useWidgetControls } from "@/features/widget-url";
import { cn } from "@/lib/utils";
import type { WidgetConfig, WidgetProps } from "@/models/page-definition";

import { MatchLinkConfirmation, MatchLinkRow } from "./match-link-row";
import { useMatchLinkActions } from "./use-match-link-actions";
import { useMatchLinks } from "./use-match-links";
import { kindWords, skipWords } from "./words";

const pageSize = 25;
/** The most links one approval request may name. */
const maxApproved = 500;

const states = { approved: "Approved", proposed: "Proposed" } as const;

const stateKey = "state";
const limitKey = "limit";
export const matchLinksParamNames = [stateKey, limitKey];
const stateDefaults = ["proposed"];
const limitDefaults = [String(pageSize)];

const captureFocus = (control: HTMLElement) => {
  const opener = captureOverlayOpener(control);
  return () => restoreOverlayOpener(opener);
};

/** Transfers and possible duplicates are approved one at a time. */
const approvedTogether = ({ is_exact: exact, kind }: MatchLink): boolean =>
  exact && (kind === "expected_bill" || kind === "typed_entry");

const counted = (count: number, noun: string): string =>
  `${count} ${noun}${count === 1 ? "" : "s"}`;

/** Proposed match links with the actions that settle them, or the approved ones with Split apart. */
export const MatchLinksWidget = ({
  pageRead,
  widgetId,
}: WidgetProps<WidgetConfig<"match_links">>) => {
  const lookups = useLedgerLookupsResource();
  const maps = useMemo(
    () => buildLookupMaps(lookups.snapshot),
    [lookups.snapshot],
  );
  const controls = useWidgetControls(pageRead, widgetId);
  const state =
    controls.read(controls.params, stateKey, stateDefaults)[0] === "approved"
      ? "approved"
      : "proposed";
  const limit = parsePositiveInteger(
    controls.read(controls.params, limitKey, limitDefaults)[0] ?? null,
    pageSize,
  );
  const show = (nextState: keyof typeof states, nextLimit: number) =>
    controls.setParams(
      controls.write(
        controls.write(
          controls.currentParams(),
          stateKey,
          [nextState],
          stateDefaults,
        ),
        limitKey,
        [String(nextLimit)],
        limitDefaults,
      ),
    );
  const { errorMessage, loading, retry, snapshot } = useMatchLinks({
    limit,
    state,
  });
  const [notice, setNotice] = useState<{
    readonly id: number;
    readonly message: string;
  }>();
  const [leftOut, setLeftOut] = useState<
    readonly { readonly link: MatchLink; readonly skipped: SkippedMatchLink }[]
  >([]);
  const showNotice = (message: string) =>
    setNotice((current) => ({ id: (current?.id ?? 0) + 1, message }));
  const actions = useMatchLinkActions({ captureFocus, onNotice: showNotice });

  const links = (snapshot?.links ?? []).filter((link) => link.state === state);
  const exact = links.filter(approvedTogether);
  // A skipped link that was settled on its row since is not left out any more.
  const notMerged = leftOut.filter(({ link }) =>
    links.some(({ match_link_id: id }) => id === link.match_link_id),
  );

  const approveExact = (opener: HTMLElement) => {
    const sent = exact.slice(0, maxApproved);
    setLeftOut([]);
    actions.run(opener, async () => {
      const { data, error } = await approveMatchLinks({
        body: { match_link_ids: sent.map((link) => link.match_link_id) },
      });
      if (!data)
        return apiErrorMessage(error, "The links could not be approved.");
      const merged = `${counted(data.merged.length, "link")} merged.`;
      showNotice(
        exact.length > sent.length
          ? `${merged} Up to ${maxApproved} are approved at a time; press Approve all exact again for the rest.`
          : merged,
      );
      setLeftOut(
        data.skipped.flatMap((skipped) => {
          const link = sent.find(
            ({ match_link_id: id }) => id === skipped.match_link_id,
          );
          return link ? [{ link, skipped }] : [];
        }),
      );
      await refreshAfterTransactionWrite(
        data.merged.flatMap((link) => [
          link.transaction,
          link.other_transaction,
        ]),
        sent.flatMap((link) => [link.transaction, link.other_transaction]),
      );
    });
  };

  const findLinks = (opener: HTMLElement) => {
    setLeftOut([]);
    actions.run(opener, async () => {
      const { data, error } = await findMatchLinks();
      if (!data) return apiErrorMessage(error, "Links could not be searched.");
      showNotice(
        data.proposed === 0
          ? "No new links."
          : `${counted(data.proposed, "new link")}.`,
      );
      // The search first brings the bills that are due into the books.
      await refreshAfterRecurringDefinitionConfirmation();
    });
  };

  return (
    <WidgetFrame
      title="Match links"
      className="flex min-w-0 flex-col gap-3"
      data-testid="match-links"
      data-widget-restore-target
      tabIndex={-1}
      trailing={
        <div className="flex flex-wrap items-center gap-2">
          <div className="flex gap-2" role="group" aria-label="Link state">
            {(["proposed", "approved"] as const).map((option) => (
              <Button
                key={option}
                type="button"
                variant="outline"
                aria-pressed={state === option}
                className={
                  state === option ? "bg-[var(--table-header)]" : undefined
                }
                onClick={() => show(option, pageSize)}
              >
                {states[option]}
              </Button>
            ))}
          </div>
          {state === "proposed" && exact.length > 1 ? (
            <ActionButton pending={actions.pending} onClick={approveExact}>
              Approve all exact
            </ActionButton>
          ) : null}
          <ActionButton pending={actions.pending} onClick={findLinks}>
            <Search aria-hidden="true" />
            Find links now
          </ActionButton>
        </div>
      }
    >
      <ActionFailure
        message={actions.confirmation ? undefined : actions.failure}
      />
      {notMerged.length > 0 ? (
        <div
          className="bg-card border-2 border-[var(--border-ink)] p-3 text-sm"
          role="status"
        >
          <p className="font-semibold">
            {counted(notMerged.length, "link")} not merged:
          </p>
          <ul className="list-disc pl-5">
            {notMerged.map(({ link, skipped }) => (
              <li key={link.match_link_id}>
                {kindWords[link.kind]}, {link.other_transaction.display_title}:{" "}
                {skipWords[skipped.reason]}.
              </li>
            ))}
          </ul>
        </div>
      ) : null}
      {errorMessage ? (
        <ErrorState
          message="Match links could not be loaded."
          details={errorMessage}
          onRetry={retry}
        />
      ) : (
        <Card
          aria-busy={loading || undefined}
          className={cn(links.length > 0 && "py-0")}
        >
          {links.length > 0 ? (
            <ul aria-label={`${states[state]} match links`}>
              {links.map((link) => (
                <MatchLinkRow
                  key={link.match_link_id}
                  actions={actions}
                  className="focus-visible:outline-ring focus-visible:outline-2 focus-visible:outline-offset-[-2px]"
                  data-focus-row={`match-link-${link.match_link_id}`}
                  link={link}
                  maps={maps}
                  tabIndex={-1}
                />
              ))}
            </ul>
          ) : (
            <CardContent>
              {loading ? (
                <Skeleton className="h-16" />
              ) : (
                <p className="text-muted-foreground">
                  {state === "proposed"
                    ? "No links to review."
                    : "No approved links."}
                </p>
              )}
            </CardContent>
          )}
        </Card>
      )}
      {snapshot && links.length > 0 && snapshot.totalCount > links.length ? (
        <Button
          type="button"
          variant="outline"
          className="self-start"
          onClick={() => show(state, limit + pageSize)}
        >
          Show more
        </Button>
      ) : null}
      <MatchLinkConfirmation actions={actions} maps={maps} />
      <Toast
        key={notice?.id ?? "empty"}
        className="text-[var(--color-money-in)]"
        message={notice?.message}
        onDismiss={() => setNotice(undefined)}
      />
    </WidgetFrame>
  );
};
