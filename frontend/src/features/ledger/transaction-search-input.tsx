import { useEffect, useEffectEvent, useRef, useState } from "react";

import { useListSearchShortcuts } from "@/features/app-shell";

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
  const [draftState, setDraftState] = useState<{
    draft?: string;
    value: string;
    ready: boolean;
  }>({ value, ready });
  if (draftState.value !== value || draftState.ready !== ready) {
    // A keystroke can arrive after navigation but before the bare route renders.
    setDraftState({
      value,
      ready,
      draft: ready && draftState.ready ? undefined : draftState.draft,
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
