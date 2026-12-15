import { membersPageDefinition } from "@/models/page-definition";

import { ReferenceListPage } from "./reference-list-page";

export const MembersPage = () => (
  <ReferenceListPage
    definition={membersPageDefinition}
    help="Members attribute journal records to a person or leave them as whole-household activity."
  />
);
