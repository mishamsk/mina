import { createContext, useContext, useMemo } from "react";

/** The page's `primary_widget`, supplied by the widget host to the widgets it renders. */
export const PrimaryWidgetContext = createContext<string | undefined>(
  undefined,
);

/** One widget's view of the URL: parameter names scoped to that widget, values as arrays of strings. */
export interface WidgetUrl {
  /** The URL key of the scoped parameter `name`. */
  readonly name: (name: string) => string;
  /** All values of the scoped parameter when present, otherwise `defaults`. */
  readonly read: (
    params: URLSearchParams,
    name: string,
    defaults: readonly string[],
  ) => readonly string[];
  /** A copy of `params` with only the scoped parameter updated: removed when `values` equal `defaults`, otherwise holding every value. */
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

const widgetUrl = (prefix: string): WidgetUrl => ({
  name: (name) => `${prefix}${name}`,
  read: (params, name, defaults) => {
    const key = `${prefix}${name}`;
    return params.has(key) ? params.getAll(key) : defaults;
  },
  write: (params, name, values, defaults) => {
    const key = `${prefix}${name}`;
    const next = new URLSearchParams(params);
    if (sameValues(values, defaults)) {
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

/** Scopes URL parameter names to `name` for the page's primary widget and `<widgetId>.<name>` for every other widget. */
export const useWidgetUrl = (widgetId: string): WidgetUrl => {
  const primaryWidget = useContext(PrimaryWidgetContext);
  return useMemo(
    () => widgetUrl(widgetId === primaryWidget ? "" : `${widgetId}.`),
    [primaryWidget, widgetId],
  );
};
