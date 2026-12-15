import { useSearchParams } from "react-router";

import { tagGroupPageDefinition } from "@/models/page-definition";

import { EntityOverviewPage } from "./entity-overview-page";

export const TagGroupPage = () => {
  const [searchParams] = useSearchParams();
  const prefix = searchParams.get("prefix")?.trim();
  return (
    <EntityOverviewPage
      definition={tagGroupPageDefinition}
      backHref="/tags"
      entityKindLabel="Tag"
      request={
        prefix
          ? { entityKind: "tag", fqn: prefix, scopeKind: "group" }
          : undefined
      }
    />
  );
};
