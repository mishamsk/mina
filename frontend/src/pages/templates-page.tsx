import { templatesPageDefinition } from "@/models/page-definition";

import { ReferenceListPage } from "./reference-list-page";

export const TemplatesPage = () => (
  <ReferenceListPage
    definition={templatesPageDefinition}
    help="Reusable, date-free record defaults for starting transaction entry."
  />
);
