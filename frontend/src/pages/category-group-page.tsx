import { useSearchParams } from "react-router";

import { categoryGroupPageDefinition } from "@/models/page-definition";

import { EntityOverviewPage } from "./entity-overview-page";

export const CategoryGroupPage = () => {
  const [searchParams] = useSearchParams();
  const prefix = searchParams.get("prefix")?.trim();
  return (
    <EntityOverviewPage
      definition={categoryGroupPageDefinition}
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
