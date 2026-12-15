import { useMemo, useState } from "react";

import { PageHelp } from "@/components/page-help";
import { fixedPageClassName } from "@/components/reference-table-frame";
import { PageHeader, PageHeaderSlotsContext } from "@/features/app-shell";
import { WidgetHost } from "@/features/widget-host";
import type { PageDefinition } from "@/models/page-definition";

export const ReferenceListPage = ({
  definition,
  help,
}: {
  readonly definition: PageDefinition;
  readonly help: string;
}) => {
  const titleId = `${definition.id}-title`;
  const offersHeaderSlots = definition.primary_widget !== undefined;
  const [actionsSlot, setActionsSlot] = useState<HTMLDivElement | null>(null);
  const [toolbarSlot, setToolbarSlot] = useState<HTMLDivElement | null>(null);
  const headerSlots = useMemo(
    () => ({ actions: actionsSlot, toolbar: toolbarSlot }),
    [actionsSlot, toolbarSlot],
  );

  return (
    <section className={fixedPageClassName} aria-labelledby={titleId}>
      <PageHeader
        title={definition.title}
        titleId={titleId}
        eyebrow="Reference data"
        help={<PageHelp label={`${definition.title} help`}>{help}</PageHelp>}
        actions={
          offersHeaderSlots ? (
            <div ref={setActionsSlot} className="contents" />
          ) : undefined
        }
        toolbar={
          offersHeaderSlots ? (
            <div ref={setToolbarSlot} className="contents" />
          ) : undefined
        }
      />

      <PageHeaderSlotsContext
        value={offersHeaderSlots ? headerSlots : undefined}
      >
        <WidgetHost definition={definition} />
      </PageHeaderSlotsContext>
    </section>
  );
};
