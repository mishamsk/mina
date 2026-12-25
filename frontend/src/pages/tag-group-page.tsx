import { useMemo } from "react";
import { useSearchParams } from "react-router";

import type { ResolvedScope } from "@/models/page-definition";

import { EntityOverviewPage } from "./entity-overview-page";

export const TagGroupPage = () => {
  const [searchParams] = useSearchParams();
  const prefix = searchParams.get("prefix")?.trim();
  const entity = useMemo<ResolvedScope | undefined>(
    () =>
      prefix
        ? { entity_kind: "tag", scope_kind: "group", path: prefix }
        : undefined,
    [prefix],
  );
  return (
    <EntityOverviewPage
      pageId="tag_group"
      backHref="/tags"
      entityKindLabel="Tag"
      entity={entity}
      entityParam="prefix"
    />
  );
};
