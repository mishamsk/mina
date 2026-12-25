import { useMemo } from "react";
import { useSearchParams } from "react-router";

import type { ResolvedScope } from "@/models/page-definition";

import { EntityOverviewPage } from "./entity-overview-page";

export const CategoryGroupPage = () => {
  const [searchParams] = useSearchParams();
  const prefix = searchParams.get("prefix")?.trim();
  const entity = useMemo<ResolvedScope | undefined>(
    () =>
      prefix
        ? { entity_kind: "category", scope_kind: "group", path: prefix }
        : undefined,
    [prefix],
  );
  return (
    <EntityOverviewPage
      pageId="category_group"
      backHref="/categories"
      entityKindLabel="Category"
      entity={entity}
      entityParam="prefix"
    />
  );
};
