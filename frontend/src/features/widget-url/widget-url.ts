import { createContext, useContext, useMemo } from "react";

/** The current visit still shows a cached definition while its defaults refresh. */
export const WidgetDefaultsPendingContext = createContext(false);

/** The page's `primary_widget`, supplied by the widget host to the widgets it renders. */
export const PrimaryWidgetContext = createContext<string | undefined>(
  undefined,
);

/** One widget's view of the URL: parameter names scoped to that widget, values as arrays of strings. */
export interface WidgetUrl {
  /** The parameter name `name` takes for this widget, for callers that manage the key themselves. */
  readonly key: (name: string) => string;
  /** All values of the scoped parameter when present, otherwise `defaults`. */
  readonly read: (
    params: URLSearchParams,
    name: string,
    defaults: readonly string[],
  ) => readonly string[];
  /** A copy of `params` with only the scoped parameter updated: removed when `values` equal known `defaults`, otherwise holding every value. */
  readonly write: (
    params: URLSearchParams,
    name: string,
    values: readonly string[],
    defaults: readonly string[],
  ) => URLSearchParams;
}

const sameValues = (
  left: readonly string[],
  right: readonly string[],
): boolean =>
  left.length === right.length &&
  left.every((value, index) => value === right[index]);

const widgetUrl = (prefix: string, pending = false): WidgetUrl => ({
  key: (name) => `${prefix}${name}`,
  read: (params, name, defaults) => {
    const key = `${prefix}${name}`;
    return params.has(key) ? params.getAll(key) : defaults;
  },
  write: (params, name, values, defaults) => {
    const key = `${prefix}${name}`;
    const next = new URLSearchParams(params);
    // An explicit edit, including a clear, must survive a change of default.
    if (!pending && sameValues(values, defaults)) {
      next.delete(key);
    } else if (values.length === 1 && next.has(key)) {
      next.set(key, values[0] ?? "");
    } else {
      next.delete(key);
      for (const value of values) {
        next.append(key, value);
      }
    }
    return next;
  },
});

/** Bare URL parameters for route controls outside widgets. */
export const unprefixedUrl = widgetUrl("");

/** Scopes URL parameter names to `name` for the page's primary widget and `<widgetId>.<name>` for every other widget. */
export const useWidgetUrl = (widgetId: string): WidgetUrl => {
  const pending = useContext(WidgetDefaultsPendingContext);
  const primaryWidget = useContext(PrimaryWidgetContext);
  return useMemo(
    () => widgetUrl(widgetId === primaryWidget ? "" : `${widgetId}.`, pending),
    [pending, primaryWidget, widgetId],
  );
};
