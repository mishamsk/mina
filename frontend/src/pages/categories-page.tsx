import { categoriesPageDefinition } from "@/models/page-definition";

import { ReferenceListPage } from "./reference-list-page";

export const CategoriesPage = () => (
  <ReferenceListPage
    definition={categoriesPageDefinition}
    help="Category paths classify journal records by economic intent for transaction display and reporting."
  />
);
