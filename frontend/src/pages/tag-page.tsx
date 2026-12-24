import { useMemo } from "react";
import { useParams } from "react-router";

import type { ResolvedScope } from "@/models/page-definition";

import { EntityOverviewPage } from "./entity-overview-page";

const parsePositiveInteger = (
  value: string | undefined,
): number | undefined => {
  const parsed = Number(value);
  return Number.isInteger(parsed) && parsed > 0 ? parsed : undefined;
};

export const TagPage = () => {
  const { tagId: rawId } = useParams();
  const id = parsePositiveInteger(rawId);
  const entity = useMemo<ResolvedScope | undefined>(
    () =>
      id === undefined
        ? undefined
        : { entity_kind: "tag", scope_kind: "leaf", id },
    [id],
  );
  return (
    <EntityOverviewPage
      pageId="tag"
      backHref="/tags"
      entityKindLabel="Tag"
      entity={entity}
    />
  );
};
