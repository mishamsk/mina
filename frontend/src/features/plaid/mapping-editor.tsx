import { Check, Close, Plus } from "pixelarticons/react";
import { useEffect, useId, useLayoutEffect, useRef, useState } from "react";

import {
  apiErrorMessage,
  type ProviderBankAccount,
  type ProviderConnection,
  type ProviderMappingResponse,
  type ProviderResponse,
  type ProviderSuggestedFirstDay,
} from "@/api";
import {
  sidePanelClassName,
  sidePanelHeaderClassName,
} from "@/components/side-panel";
import { Tooltip } from "@/components/tooltip";
import { Button } from "@/components/ui/button";
import { AccountsSidePanel } from "@/features/accounts";
import {
  accountPickerLoader,
  accountPickerOption,
  type EntityOption,
  EntityPicker,
  loadAccountOptionsByIds,
  useLedgerLookupsResource,
  useResolvedEntityOptions,
} from "@/features/ledger";
import {
  escapeBelongsToAnotherOverlay,
  useEditor,
  useOverlayOpener,
} from "@/features/overlay-focus";
import { bankAccountTitle } from "@/features/provider-status";
import { formatLocalCivilDate } from "@/utils/date";

import { plaid } from "./provider";
import { firstDayBasisWords } from "./words";

export const mappingEditorId = "plaid-mapping";

export interface MappingTarget {
  readonly bankAccount: ProviderBankAccount;
  readonly connection: ProviderConnection;
  readonly opener: HTMLElement;
}

interface MappingEditorProps {
  readonly onClose: () => void;
  readonly onSaved: (response: ProviderMappingResponse) => Promise<void>;
  readonly status: ProviderResponse;
  readonly target: MappingTarget;
}

/** The bank account, other than the edited one, whose lines go to the chosen Mina account today. */
const currentFeed = (
  { connections }: ProviderResponse,
  edited: ProviderBankAccount,
  accountId: number | undefined,
): string | undefined => {
  for (const connection of connections) {
    for (const bankAccount of connection.bank_accounts) {
      if (
        bankAccount.handle !== edited.handle &&
        bankAccount.mapping.account_id === accountId &&
        bankAccount.mapping.waiting_reason === null
      ) {
        return `${connection.bank_name} ${bankAccountTitle(bankAccount)}`;
      }
    }
  }
  return undefined;
};

/** A path for a new account out of the bank's words, which may hold the path separator. */
const newAccountPath = (...names: readonly string[]): string =>
  names.map((name) => name.replaceAll(":", " ").trim()).join(":");

const noOptions: readonly EntityOption[] = [];

/** Chooses the Mina account that a bank account feeds, and its first day. */
export const MappingEditor = ({
  onClose,
  onSaved,
  status,
  target: { bankAccount, connection, opener },
}: MappingEditorProps) => {
  const id = useId();
  const panelRef = useRef<HTMLElement | null>(null);
  const { mapping } = bankAccount;
  const [accountId, setAccountId] = useState<number | undefined>(
    mapping.waiting_reason === "account_gone"
      ? undefined
      : (mapping.account_id ?? bankAccount.suggested_account?.account_id),
  );
  const [chosen, setChosen] = useState<EntityOption>();
  // What a person typed; until then the field shows the mapping's day or the suggested one.
  const [typedDay, setTypedDay] = useState<string>();
  const [suggestion, setSuggestion] = useState<
    ProviderSuggestedFirstDay & { readonly accountId: number }
  >();
  const [creating, setCreating] = useState(false);
  const [saving, setSaving] = useState(false);
  const [accountError, setAccountError] = useState<string>();
  const [error, setError] = useState<string>();

  const lookups = useLedgerLookupsResource();
  const options = useResolvedEntityOptions(
    accountId === undefined || chosen ? [] : [accountId],
    chosen ? [chosen] : noOptions,
    loadAccountOptionsByIds,
  );

  useEditor({
    draft: { accountId, typedDay },
    id: mappingEditorId,
    label: "mapping",
    open: !creating,
    panel: panelRef,
    saving,
  });
  useOverlayOpener(opener);
  useLayoutEffect(() => {
    if (!creating) panelRef.current?.focus({ preventScroll: true });
  }, [creating]);

  useEffect(() => {
    if (accountId === undefined) return;
    let active = true;
    void plaid.suggestedFirstDay(accountId).then(({ data }) => {
      if (active && data) setSuggestion({ ...data, accountId });
    });
    return () => {
      active = false;
    };
  }, [accountId]);

  useEffect(() => {
    if (creating) return;
    const onKeyDown = (event: KeyboardEvent) => {
      if (
        event.key !== "Escape" ||
        event.defaultPrevented ||
        // An open picker of this panel closes first.
        (event.target instanceof Element &&
          event.target.matches("[role='combobox'][aria-expanded='true']")) ||
        escapeBelongsToAnotherOverlay(event, panelRef.current)
      ) {
        return;
      }
      event.preventDefault();
      event.stopPropagation();
      if (!saving) onClose();
    };
    document.addEventListener("keydown", onKeyDown, { capture: true });
    return () => {
      document.removeEventListener("keydown", onKeyDown, { capture: true });
    };
  }, [creating, onClose, saving]);

  const suggested =
    suggestion?.accountId === accountId ? suggestion : undefined;
  const firstDay =
    typedDay ??
    (accountId !== undefined && accountId === mapping.account_id
      ? mapping.first_day
      : suggested?.first_day) ??
    "";
  const movedFeed =
    accountId === undefined
      ? undefined
      : currentFeed(status, bankAccount, accountId);

  const chooseAccount = (
    nextId: number | undefined,
    option: EntityOption | undefined,
  ) => {
    setAccountId(nextId);
    setChosen(option);
    setTypedDay(undefined);
    setAccountError(undefined);
  };

  const save = async () => {
    if (saving) return;
    if (accountId === undefined) {
      setAccountError("Choose a Mina account.");
      return;
    }
    setSaving(true);
    setError(undefined);
    const result = await plaid.setMapping({
      account_id: accountId,
      bank_account_handle: bankAccount.handle,
      connection_handle: connection.handle,
      first_day: firstDay || undefined,
      state: "mapped",
    });
    if (result.data) {
      await onSaved(result.data);
      return;
    }
    setSaving(false);
    setError(apiErrorMessage(result.error, "The mapping could not be saved."));
  };

  if (creating) {
    return (
      <AccountsSidePanel
        open
        account={undefined}
        currencies={[
          ...new Set([
            ...(lookups.snapshot?.accounts.flatMap(({ currency }) =>
              currency ? [currency] : [],
            ) ?? []),
            bankAccount.balance?.currency ?? "USD",
          ]),
        ]}
        defaults={{
          currency: bankAccount.balance?.currency,
          fqn: newAccountPath(connection.bank_name, bankAccount.name),
        }}
        mode="create"
        opener={opener}
        onClose={() => setCreating(false)}
        onCreated={(account) =>
          chooseAccount(account.account_id, accountPickerOption(account))
        }
        // The picker shows the new account, and a notice would cover Save.
        onNotice={() => undefined}
      />
    );
  }

  return (
    <aside
      ref={panelRef}
      role="dialog"
      aria-labelledby={`${id}-title`}
      className={sidePanelClassName}
      data-testid="plaid-mapping-editor"
      tabIndex={-1}
    >
      <div className={sidePanelHeaderClassName}>
        <div className="min-w-0">
          <p className="font-heading text-muted-foreground text-xs font-semibold">
            {connection.bank_name}
          </p>
          <h2
            className="font-heading text-base font-bold break-words"
            id={`${id}-title`}
          >
            {bankAccountTitle(bankAccount)}
          </h2>
        </div>
        <Tooltip
          asChild
          hoverOnly
          label="Close mapping panel · Esc (after pickers close)"
        >
          <Button
            type="button"
            variant="outline"
            size="icon-sm"
            aria-label="Close mapping panel"
            disabled={saving}
            onClick={onClose}
          >
            <Close aria-hidden="true" />
          </Button>
        </Tooltip>
      </div>

      <form
        className="flex min-h-0 flex-1 flex-col"
        noValidate
        onSubmit={(event) => {
          event.preventDefault();
          void save();
        }}
      >
        <div className="flex min-h-0 flex-1 flex-col gap-4 overflow-y-auto p-4">
          <div className="flex flex-col gap-1">
            <EntityPicker
              id={`${id}-account`}
              disabled={saving}
              label="Mina account"
              loadOptions={accountPickerLoader({
                context: "shorthand_balance",
              })}
              options={options}
              value={accountId}
              onChange={chooseAccount}
            />
            {accountError ? (
              <p className="text-destructive text-xs" role="alert">
                {accountError}
              </p>
            ) : null}
            {movedFeed ? (
              <p
                className="border-2 border-[var(--color-class-adjustment-ink)] bg-[var(--color-class-adjustment-bright)] p-2 font-sans text-sm"
                role="status"
              >
                {movedFeed} feeds this account now. Saving unlinks it.
              </p>
            ) : null}
            <Button
              type="button"
              variant="outline"
              className="mt-2 self-start"
              disabled={saving}
              onClick={() => setCreating(true)}
            >
              <Plus aria-hidden="true" />
              Create an account
            </Button>
          </div>

          <div className="flex flex-col gap-1">
            <label className="text-sm font-semibold" htmlFor={`${id}-day`}>
              First day
            </label>
            <input
              id={`${id}-day`}
              type="date"
              aria-describedby={`${id}-day-help`}
              className="bg-card h-9 border-2 border-[var(--border-ink)] px-2 font-mono text-sm shadow-[var(--shadow-pixel)]"
              disabled={saving}
              value={firstDay}
              onChange={(event) => setTypedDay(event.target.value)}
            />
            <p
              className="text-muted-foreground font-sans text-xs"
              id={`${id}-day-help`}
            >
              {suggested
                ? `Suggested: ${formatLocalCivilDate(suggested.first_day)}, ${firstDayBasisWords[suggested.basis]}. `
                : null}
              Bank lines before the first day are not imported. Left empty, the
              suggested day is used.
            </p>
          </div>

          {error ? (
            <p
              className="border-destructive text-destructive border-2 p-2 text-sm"
              role="alert"
            >
              {error}
            </p>
          ) : null}
        </div>

        <div className="bg-card flex justify-end gap-2 border-t-2 border-[var(--border-ink)] p-4">
          <Button
            type="button"
            variant="outline"
            disabled={saving}
            onClick={onClose}
          >
            Cancel
          </Button>
          <Button type="submit" disabled={saving}>
            <Check aria-hidden="true" />
            {saving ? "Saving" : "Save"}
          </Button>
        </div>
      </form>
    </aside>
  );
};
