import { useEffect, useEffectEvent, useRef, useState } from "react";
import { NavigationType, useLocation, useNavigationType } from "react-router";

import { useListSearchShortcuts } from "@/features/app-shell";

import { hasTransactionListParams } from "./transaction-page-position";

interface TransactionSearchInputProps {
  readonly ready: boolean;
  readonly id: string;
  readonly onSearchChange: (value: string) => void;
  readonly value: string;
}

export const TransactionSearchInput = ({
  id,
  ready,
  onSearchChange,
  value,
}: TransactionSearchInputProps) => {
  useListSearchShortcuts();
  const location = useLocation();
  const navigation = useNavigationType();
  const [draftState, setDraftState] = useState<{
    draft?: string;
    value: string;
    ready: boolean;
  }>({ value, ready });
  if (draftState.value !== value || draftState.ready !== ready) {
    // A bare visit can finish in place or replace its URL with defaults.
    // Back or Forward to an explicit list abandons that pending input.
    const completedPrefill =
      ready &&
      !draftState.ready &&
      (navigation === NavigationType.Replace ||
        !hasTransactionListParams(new URLSearchParams(location.search)));
    setDraftState({
      value,
      ready,
      draft: completedPrefill ? draftState.draft : undefined,
    });
  }
  const draft = draftState.draft ?? value;
  const pendingSearchRef = useRef<string | null>(null);
  const routePathnameRef = useRef(window.location.pathname);
  const flushPendingSearch = useEffectEvent(() => {
    if (
      pendingSearchRef.current !== null &&
      window.location.pathname === routePathnameRef.current
    ) {
      onSearchChange(pendingSearchRef.current);
    }
  });

  useEffect(() => {
    const normalizedSearch = draft.trim();
    if (!ready || normalizedSearch === value) {
      pendingSearchRef.current = null;
      return;
    }

    pendingSearchRef.current = normalizedSearch;
    const timeoutId = window.setTimeout(() => {
      pendingSearchRef.current = null;
      onSearchChange(normalizedSearch);
    }, 300);

    return () => {
      window.clearTimeout(timeoutId);
    };
  }, [draft, onSearchChange, ready, value]);

  useEffect(() => () => flushPendingSearch(), []);

  return (
    <input
      id={id}
      type="search"
      data-list-search-input
      autoComplete="off"
      className="bg-card text-foreground placeholder:text-muted-foreground h-9 border-2 border-[var(--border-ink)] px-2 font-mono text-sm shadow-[var(--shadow-pixel)]"
      placeholder="Memo or counterparty"
      value={draft}
      onChange={(event) => {
        setDraftState({ draft: event.target.value, value, ready });
      }}
    />
  );
};
