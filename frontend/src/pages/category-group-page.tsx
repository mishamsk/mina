import { useSearchParams } from "react-router";

import { EntityOverviewPage } from "./entity-overview-page";

export const CategoryGroupPage = () => {
  const [searchParams] = useSearchParams();
  const prefix = searchParams.get("prefix")?.trim();
  return (
    <EntityOverviewPage
      pageId="category_group"
      backHref="/categories"
      entityKindLabel="Category"
      request={
        prefix
          ? { entityKind: "category", fqn: prefix, scopeKind: "group" }
          : undefined
      }
    />
  );
};
