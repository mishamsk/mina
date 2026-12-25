export const widgetIdFor = (element: Element | null | undefined) => {
  const widget = element?.closest<HTMLElement>(
    "[data-widget-id], [data-widget-slot-for]",
  );
  return widget?.dataset.widgetId ?? widget?.dataset.widgetSlotFor;
};

export const primaryWidget = () =>
  document.querySelector<HTMLElement>("[data-widget-primary]");

/** Help uses the resolved widget. Search can also fall back to the primary if the widget has no search. */
export const resolveShortcutWidget = (source: Element | null | undefined) => {
  const primary = primaryWidget()?.dataset.widgetId;
  return { widgetId: widgetIdFor(source) ?? primary, primary };
};
