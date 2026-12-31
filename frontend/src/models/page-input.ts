import type { PageDefinition, PageValueVariable } from "@/api";

/**
 * One spelling for equal numbers, so `02.40` is `2.4`. Anything else stays as written.
 */
const plainNumber = (text: string): string => {
  const match = /^(-?)0*(\d+?)(?:\.(\d*?)0*)?$/.exec(text);
  if (!match) return text;
  const [, sign, whole, fraction] = match;
  const digits = fraction ? `${whole}.${fraction}` : whole;
  return digits === "0" ? "0" : `${sign}${digits}`;
};

/** How a request writes a value of the variable, the same for equal values. */
export const inputText = (
  { type }: PageValueVariable,
  value: string | number,
): string =>
  type === "integer" || type === "decimal"
    ? plainNumber(String(value))
    : String(value);

const valueVariable = (page: PageDefinition | undefined, id: string) => {
  const variable = page?.variables?.find((declared) => declared.id === id);
  return variable?.kind === "value" ? variable : undefined;
};

/** Whether a page still takes the value its reader set: the variable has its type and one of its controls offers it. */
export const stillTakesInput = (
  before: PageDefinition | undefined,
  after: PageDefinition | undefined,
  id: string,
  value: string,
): boolean => {
  const variable = valueVariable(after, id);
  return Boolean(
    variable &&
    variable.type === valueVariable(before, id)?.type &&
    after?.widgets.some(
      (widget) =>
        widget.kind === "input" &&
        widget.config.variable === id &&
        (!widget.config.choices ||
          widget.config.choices.some(
            (choice) => inputText(variable, choice) === value,
          )),
    ),
  );
};
