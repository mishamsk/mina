import { useShallow } from "zustand/react/shallow";

import type { PageValueVariable, PageVariable } from "@/api";
import type { PageRead } from "@/models/page-definition";
import {
  getPagesSnapshot,
  getWidgetsSnapshot,
  pageReadKey,
  setPageInput,
  usePageRecordView,
  useWidgetsStore,
} from "@/store";

const usePageVariables = (pageRead: PageRead) =>
  usePageRecordView(pageRead).record?.definition.variables;

const useSessionInputs = (pageRead: PageRead) =>
  useWidgetsStore(useShallow((state) => state.inputs[pageReadKey(pageRead)]));

/** Session inputs as a read takes them, in one order whatever was set first. */
const requestInputs = (inputs: ReturnType<typeof useSessionInputs> = {}) =>
  Object.keys(inputs)
    .sort()
    .map((id) => `${id}=${inputs[id]}`);

/** What a request needs to read a page's names. A change of any variable or session input makes it another request. */
export const usePageNames = (pageRead: PageRead) => ({
  id: pageRead.page_id,
  inputs: requestInputs(useSessionInputs(pageRead)),
  variables: usePageVariables(pageRead),
});

export type PageNames = ReturnType<typeof usePageNames>;

/** The same for a refresh, which runs outside the widgets it reads for. */
export const getPageNames = (pageRead: PageRead): PageNames => ({
  id: pageRead.page_id,
  inputs: requestInputs(getWidgetsSnapshot().inputs[pageReadKey(pageRead)]),
  variables:
    getPagesSnapshot().records[pageReadKey(pageRead)]?.record?.definition
      .variables,
});

const nameInFilter = ({ id }: PageVariable) => String.raw`\$\(${id}\b`;

/** SQL reads a filter or another query as a table. */
const nameInQuery = ({ id, kind }: PageVariable) =>
  kind === "filter" || kind === "query"
    ? String.raw`\b${id}\b`
    : String.raw`\$${id}\b`;

/** The session inputs a filter's expression reads, itself or through the queries and filters it names. */
export const inputsRead = (
  { inputs, variables = [] }: PageNames,
  expression: string,
): readonly string[] => {
  const read = new Set<string>();
  const follow = (text: string, name: typeof nameInFilter) => {
    for (const variable of variables) {
      const { id, kind } = variable;
      if (read.has(id) || !new RegExp(name(variable)).test(text)) continue;
      read.add(id);
      if (kind === "filter") follow(variable.expression, nameInFilter);
      if (kind === "query") follow(variable.sql, nameInQuery);
    }
  };
  follow(expression, nameInFilter);
  return inputs.filter((input) => read.has(input.split("=", 1)[0] ?? ""));
};

/** The page's filter variable with an ID, undefined for any other ID. */
export const filterVariable = (
  { variables }: Pick<PageNames, "variables">,
  id: string | undefined,
) => {
  const named = variables?.find((variable) => variable.id === id);
  return named?.kind === "filter" ? named : undefined;
};

export const useFilterVariable = (pageRead: PageRead, id: string | undefined) =>
  filterVariable({ variables: usePageVariables(pageRead) }, id);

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

/**
 * The page's value variable with an ID, its own value and the one it holds for the session. Setting its own value, or
 * none, ends the session's.
 */
export const usePageInput = (pageRead: PageRead, id: string) => {
  const session = useSessionInputs(pageRead)?.[id];
  const variable = usePageVariables(pageRead)?.find(
    (declared) => declared.id === id,
  );
  if (variable?.kind !== "value") return undefined;
  const own = inputText(variable, variable.value);
  return {
    own,
    set: (value?: string) =>
      setPageInput(pageRead, id, value === own ? undefined : value),
    value: session ?? own,
    variable,
  };
};

/** What a block says about a variable it lacks, by the household's name for it. */
export const failureText = (label: string): string =>
  `“${label}” could not be worked out.`;

/**
 * What a block says when its read failed on a variable of the page, undefined for any other error. The error carries
 * only the variable's field, so the label comes from the definition the browser holds.
 */
export const useVariableFailure = (
  pageRead: PageRead,
  error: string | undefined,
): string | undefined => {
  const variables = usePageVariables(pageRead);
  const index = error?.match(/(?:^|")variables\[(\d+)\]\./)?.[1];
  const failed = index && variables?.[Number(index)];
  return failed ? failureText(failed.label) : undefined;
};
