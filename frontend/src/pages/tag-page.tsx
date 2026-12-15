import { useParams } from "react-router";

import { tagPageDefinition } from "@/models/page-definition";

import { EntityOverviewPage } from "./entity-overview-page";

const parsePositiveInteger = (
  value: string | undefined,
): number | undefined => {
  const parsed = Number(value);
  return Number.isInteger(parsed) && parsed > 0 ? parsed : undefined;
};

export const TagPage = () => {
  const { tagId: tagIdParam } = useParams();
  const tagId = parsePositiveInteger(tagIdParam);
  return (
    <EntityOverviewPage
      definition={tagPageDefinition}
      backHref="/tags"
      entityKindLabel="Tag"
      request={
        tagId
          ? { entityId: tagId, entityKind: "tag", scopeKind: "leaf" }
          : undefined
      }
    />
  );
};
