import { useEffect, useMemo, useState } from "react";

import { getRecurringDefinition, listTransactions } from "@/api";
import {
  filterEntityLiterals,
  quotedFilterName,
} from "@/models/transaction-filters";
import type { LedgerLookupsSnapshot } from "@/store";

import { buildLookupMaps } from "./format";
import { recurringDefinitionMutationEvent } from "./use-transactions-resource";

const entityIDFromLiteral = (value: string): number | undefined => {
  const match = /^#0*([1-9]\d*)$/.exec(value);
  if (!match) return undefined;
  const id = Number(match[1]);
  return Number.isSafeInteger(id) ? id : undefined;
};

/** What every surface shows for an ID literal without a known entity. */
export const missingEntityLabel = (field: string) =>
  `Missing ${field.replace("_", " ")}`;

/** Transactions name even a cancelled definition, which has no read of its own; one without transactions names itself. */
const definitionName = async (id: number, signal: AbortSignal) => {
  const { data } = await listTransactions({
    query: { filter: `recurring_definition:#${id}`, limit: 1 },
    signal,
  });
  const name = data?.transactions[0]?.recurring_definition_fqn;
  if (name) return name;
  const { data: definition } = await getRecurringDefinition({
    path: { recurring_definition_id: id },
    signal,
  });
  return definition?.fqn;
};

const useDefinitionNames = (
  literals: ReturnType<typeof filterEntityLiterals>,
) => {
  const [names, setNames] = useState(new Map<number, string | undefined>());
  useEffect(() => {
    const ids = new Set<number>();
    for (const { field, rawValue } of literals) {
      if (field !== "recurring_definition") continue;
      const id = entityIDFromLiteral(rawValue);
      if (id) ids.add(id);
    }
    if (!ids.size) return;
    let request: AbortController;
    const refresh = () => {
      request?.abort();
      const controller = new AbortController();
      request = controller;
      void Promise.all(
        [...ids].map(
          async (id) =>
            [id, await definitionName(id, controller.signal)] as const,
        ),
      ).then((entries) => {
        if (!controller.signal.aborted) setNames(new Map(entries));
      });
    };
    refresh();
    window.addEventListener(recurringDefinitionMutationEvent, refresh);
    return () => {
      request.abort();
      window.removeEventListener(recurringDefinitionMutationEvent, refresh);
    };
  }, [literals]);
  return names;
};

/** Chips and read-only source share the same names without changing the filter used for edits or requests. */
export const useFilterPresentation = (
  source = "",
  lookups?: LedgerLookupsSnapshot,
) => {
  const maps = useMemo(() => buildLookupMaps(lookups), [lookups]);
  const literals = useMemo(() => filterEntityLiterals(source), [source]);
  const definitions = useDefinitionNames(literals);
  const byField = {
    account: maps.accountsById,
    category: maps.categoriesById,
    tag: maps.tagsById,
    member: maps.membersById,
  };

  const resolve = (field: string, value: string) => {
    const id = entityIDFromLiteral(value);
    if (id === undefined) return;
    if (field === "recurring_definition") {
      const name = definitions.get(id);
      return name ? { name } : undefined;
    }
    const entity = byField[field as keyof typeof byField]?.get(id);
    if (!entity) return;
    return {
      name: "fqn" in entity ? entity.fqn : entity.name,
      displayTitle:
        "display_label" in entity ? entity.display_label : undefined,
      hidden: entity.is_hidden,
    };
  };

  const formatSource = () => {
    let displaySource = "";
    let offset = 0;
    for (const { field, rawValue, start } of literals) {
      const entity = resolve(field, rawValue);
      displaySource +=
        source.slice(offset, start) +
        (entity
          ? quotedFilterName(field, entity.name)
          : missingEntityLabel(field));
      offset = start + rawValue.length;
    }
    return displaySource + source.slice(offset);
  };

  return { maps, resolve, formatSource };
};
