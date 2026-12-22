import { useParams } from "react-router";

import { EntityOverviewPage } from "./entity-overview-page";

const parsePositiveInteger = (
  value: string | undefined,
): number | undefined => {
  const parsed = Number(value);
  return Number.isInteger(parsed) && parsed > 0 ? parsed : undefined;
};

export const CategoryPage = () => {
  const { categoryId: categoryIdParam } = useParams();
  const categoryId = parsePositiveInteger(categoryIdParam);
  return (
    <EntityOverviewPage
      pageId="category"
      backHref="/categories"
      entityKindLabel="Category"
      request={
        categoryId
          ? { entityId: categoryId, entityKind: "category", scopeKind: "leaf" }
          : undefined
      }
    />
  );
};
