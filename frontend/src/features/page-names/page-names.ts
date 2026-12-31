import { useShallow } from "zustand/react/shallow";

import type {
  PageReads,
  PageRecord,
  PageValueVariable,
  PageVariable,
} from "@/api";
import type { PageRead } from "@/models/page-definition";
import {
  getPagesSnapshot,
  getWidgetsSnapshot,
  pageReadKey,
  setPageInput,
  usePageRecordView,
  useWidgetsStore,
} from "@/store";

const usePageRecord = (pageRead: PageRead) =>
  usePageRecordView(pageRead).record;

const usePageVariables = (pageRead: PageRead) =>
  usePageRecord(pageRead)?.definition.variables;

const useSessionInputs = (pageRead: PageRead) =>
  useWidgetsStore(useShallow((state) => state.inputs[pageReadKey(pageRead)]));

/** Session inputs as a read takes them, in one order whatever was set first. */
const requestInputs = (inputs: ReturnType<typeof useSessionInputs> = {}) =>
  Object.keys(inputs)
    .sort()
    .map((id) => `${id}=${inputs[id]}`);

/** Variables of a page and the session inputs that replace their values, as `id=value`. */
export interface NamesRead {
  readonly id: string;
  readonly inputs: string[];
  readonly variables: readonly PageVariable[];
}

/** All names of a page, with what the server says reads them. */
export interface PageNames extends NamesRead {
  readonly reads: PageReads | undefined;
}

/** One list for every page without variables, because hooks compare it by identity. */
const noVariables: readonly PageVariable[] = [];

const pageNames = (
  { page_id }: PageRead,
  record: PageRecord | undefined,
  inputs: ReturnType<typeof useSessionInputs>,
): PageNames => ({
  id: page_id,
  inputs: requestInputs(inputs),
  reads: record?.reads,
  variables: record?.definition.variables ?? noVariables,
});

export const usePageNames = (pageRead: PageRead): PageNames =>
  pageNames(pageRead, usePageRecord(pageRead), useSessionInputs(pageRead));

/** The same for a refresh, which runs outside the widgets it reads for. */
export const getPageNames = (pageRead: PageRead): PageNames =>
  pageNames(
    pageRead,
    getPagesSnapshot().records[pageReadKey(pageRead)]?.record,
    getWidgetsSnapshot().inputs[pageReadKey(pageRead)],
  );

const only = (
  { id, inputs, variables }: PageNames,
  read: ReadonlySet<string>,
): NamesRead => ({
  id,
  inputs: inputs.filter((input) => read.has(input.split("=", 1)[0] ?? "")),
  variables: variables.filter((variable) => read.has(variable.id)),
});

/**
 * What the variables with these IDs stand for: they and all that they read, with the session inputs among them. Only a
 * change of it can change what a filter that names them picks, so it is also the key of a request and of its answer.
 */
export const namesRead = (
  names: PageNames,
  ids: readonly string[],
): NamesRead =>
  only(
    names,
    new Set(ids.flatMap((id) => [id, ...(names.reads?.variables[id] ?? [])])),
  );

/** The session inputs that one widget reads. */
export const widgetInputs = (names: PageNames, widgetId: string): string[] =>
  only(names, new Set(names.reads?.widgets[widgetId])).inputs;

/** The page's filter variable with an ID, undefined for any other ID. */
export const filterVariable = (
  variables: readonly PageVariable[] | undefined,
  id: string | undefined,
) => {
  const named = variables?.find((variable) => variable.id === id);
  return named?.kind === "filter" ? named : undefined;
};

export const useFilterVariable = (pageRead: PageRead, id: string | undefined) =>
  filterVariable(usePageVariables(pageRead), id);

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
