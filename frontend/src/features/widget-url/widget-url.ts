import { createContext, useContext, useLayoutEffect, useMemo } from "react";
import {
  type NavigateFunction,
  type NavigateOptions,
  useNavigate,
  useSearchParams,
} from "react-router";

import type { PageDefinition } from "@/api";
import type { MissingScope } from "@/features/page-scope";
import type { PageRead, ResolvedScope } from "@/models/page-definition";
import {
  getWidgetsSnapshot,
  pageReadKey,
  setWidgetControlSession,
  usePageRecordView,
  usePagesStore,
  useWidgetsStore,
  type WidgetControlSession,
  widgetStateKey,
} from "@/store";

/** The current visit still shows a cached definition while its defaults refresh. */
export const WidgetDefaultsPendingContext = createContext(false);

/** The page's `primary_widget`, supplied by the widget host to the widgets it renders. */
export const PrimaryWidgetContext = createContext<string | undefined>(
  undefined,
);

/** Detail stays in the address even when controls belong to a session. */
export const useWidgetUrl = (widgetId: string) => {
  const primary = useContext(PrimaryWidgetContext);
  return {
    key: (name: string) =>
      widgetId === primary ? name : `${widgetId}.${name}`,
  };
};

/** Transaction detail is exclusive across the page's primary and scoped widget keys. */
export const transactionDetailParams = (params: URLSearchParams) =>
  Array.from(params).filter(([key]) =>
    /^(?:[a-z][a-z0-9_]*\.)?transaction$/.test(key),
  );

type NextParams =
  URLSearchParams | ((current: URLSearchParams) => URLSearchParams);
type SetParams = (
  next: NextParams,
  options?: Pick<NavigateOptions, "replace" | "flushSync">,
) => void;

export interface WidgetControls {
  readonly params: URLSearchParams;
  /** The address waits for its page's fresh defaults, so nothing may prefill it yet; never set for a session. */
  readonly defaultsPending: boolean;
  /** A control write, which pushes unless asked to replace; Back from an open overlay closes it onto the new list. */
  readonly setParams: SetParams;
  /** Rewrites the current entry alone, open overlay included, for what no control asked for, such as prefill. */
  readonly setParamsInPlace: (next: NextParams) => void;
  /** A fresh copy for handlers that run after render. */
  readonly currentParams: () => URLSearchParams;
  readonly read: (
    params: URLSearchParams,
    name: string,
    defaults: readonly string[],
  ) => readonly string[];
  readonly write: (
    params: URLSearchParams,
    name: string,
    values: readonly string[],
    defaults: readonly string[],
  ) => URLSearchParams;
}

const read: WidgetControls["read"] = (params, name, defaults) =>
  params.has(name) ? params.getAll(name) : defaults;

const writer =
  (pending: boolean): WidgetControls["write"] =>
  (params, name, values, defaults) => {
    const next = new URLSearchParams(params);
    // An explicit edit, including a clear, must survive a change of default.
    if (
      !pending &&
      values.length === defaults.length &&
      values.every((value, index) => value === defaults[index])
    ) {
      next.delete(name);
    } else if (values.length === 1 && next.has(name)) {
      next.set(name, values[0] ?? "");
    } else {
      next.delete(name);
      for (const value of values) next.append(name, value);
    }
    return next;
  };

const sessionEntry = (definition: PageDefinition, widgetId: string) =>
  definition.primary_widget === widgetId
    ? undefined
    : JSON.stringify(
        definition.widgets.find((widget) => widget.id === widgetId),
      );

// A removed widget cannot observe its own removal. Check every published definition,
// including reads that finish after the page has been left.
usePagesStore.subscribe(({ records }, previous) => {
  for (const [key, session] of Object.entries(
    getWidgetsSnapshot().controlSessions,
  )) {
    const { pageRead, widgetId, entry } = session;
    const id = pageReadKey(pageRead);
    const view = records[id];
    if (view === previous.records[id]) continue;
    if (
      view?.missing ||
      (view?.record && sessionEntry(view.record.definition, widgetId) !== entry)
    )
      setWidgetControlSession(key, undefined);
  }
});

const addressParams = () => new URLSearchParams(window.location.search);

const sessionActions = (key: string, token: symbol) => {
  const current = () => {
    const session = getWidgetsSnapshot().controlSessions[key];
    return session?.token === token ? session : undefined;
  };
  const currentParams = () => new URLSearchParams(current()?.params);
  const setParams: SetParams = (next) => {
    const session = current();
    if (!session) return;
    const params = typeof next === "function" ? next(currentParams()) : next;
    setWidgetControlSession(key, { ...session, params });
  };
  return { currentParams, setParams, setParamsInPlace: setParams };
};

const addressActions = (navigate: NavigateFunction) => {
  const go = (params: URLSearchParams, options?: NavigateOptions) =>
    void navigate(
      { search: params.toString(), hash: window.location.hash },
      options,
    );
  const resolve = (next: NextParams) =>
    typeof next === "function" ? next(addressParams()) : next;
  // Both writes stay synchronous, so the overlay never leaves the address between two interactions.
  const setParams: SetParams = (next, options) => {
    const params = resolve(next);
    const background = new URLSearchParams(params);
    background.delete("entry");
    for (const [key] of transactionDetailParams(params)) background.delete(key);
    const overlay = background.size < params.size;
    if (overlay) go(background, { replace: true });
    go(params, overlay ? { ...options, replace: false } : options);
  };
  return {
    currentParams: addressParams,
    setParams,
    setParamsInPlace: (next: NextParams) => {
      go(resolve(next), { replace: true });
    },
  };
};

/** One source for control reads and writes. Bound widgets pass the entity from useBoundScope. */
export const useWidgetControls = (
  pageRead: PageRead,
  widgetId: string,
  scope?: ResolvedScope | MissingScope,
): WidgetControls => {
  const pending = useContext(WidgetDefaultsPendingContext);
  const [address] = useSearchParams();
  const navigate = useNavigate();
  const { record } = usePageRecordView(pageRead);
  const entry = record && sessionEntry(record.definition, widgetId);
  const entity =
    scope && !("missing" in scope)
      ? JSON.stringify([
          scope.entity_kind,
          scope.scope_kind,
          scope.scope_kind === "leaf" ? scope.id : scope.path,
        ])
      : undefined;
  const key = widgetStateKey(pageRead, widgetId);
  const stored = useWidgetsStore((state) => state.controlSessions[key]);
  const session = useMemo<WidgetControlSession | undefined>(() => {
    if (entry === undefined) return undefined;
    if (stored?.entry === entry && stored.entity === entity) return stored;
    return {
      pageRead,
      widgetId,
      entry,
      entity,
      token: Symbol(key),
      params: new URLSearchParams(),
    };
  }, [entry, entity, stored, key, pageRead, widgetId]);

  useLayoutEffect(() => {
    if (session && session !== stored) setWidgetControlSession(key, session);
  }, [key, session, stored]);

  const token = session?.token;
  const actions = useMemo(
    () => (token ? sessionActions(key, token) : addressActions(navigate)),
    [key, navigate, token],
  );

  return {
    ...actions,
    params: session?.params ?? address,
    defaultsPending: pending && !session,
    read,
    write: writer(pending),
  };
};
