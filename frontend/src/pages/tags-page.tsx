import { PageHelp } from "@/components/page-help";
import { tagsPageDefinition } from "@/models/page-definition";

import { ReferenceListPage } from "./reference-list-page";

export const TagsPage = () => (
  <ReferenceListPage
    definition={tagsPageDefinition}
    help={
      <PageHelp label="Tags help">
        Tag paths group journal records for flexible slices like trips,
        projects, and tax markers.
      </PageHelp>
    }
  />
);
