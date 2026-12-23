import { Plus } from "pixelarticons/react";
import { Link } from "react-router";

import type { PageHeaderAction as Action } from "@/api";
import { Tooltip } from "@/components/tooltip";
import { Button } from "@/components/ui/button";
import { captureTransactionEntryLaunchContext } from "@/features/ledger";
import {
  type CreateCommand,
  createCommandMarker,
} from "@/features/widget-frame";
import {
  openNewRecurringDefinitionEditor,
  openNewTemplateEditor,
  openTransactionEntryPanel,
} from "@/store";

/**
 * A page's configured header button. Editor targets open a new item with the launches `n`, the palette and each
 * list's own button use; widget targets press that widget's registered create command; links draw as outline links.
 */
export const PageHeaderAction = ({
  action: { label, target },
  commands,
}: {
  readonly action: Action;
  readonly commands?: ReadonlyMap<string, CreateCommand>;
}) => {
  if ("link" in target)
    return (
      <Button asChild variant="outline">
        {target.link.startsWith("/") ? (
          <Link to={target.link}>{label}</Link>
        ) : (
          <a href={target.link}>{label}</a>
        )}
      </Button>
    );
  const content = (
    <>
      <Plus aria-hidden="true" />
      {label}
    </>
  );
  if ("widget" in target) {
    const create = commands?.get(target.widget);
    return (
      <Button
        type="button"
        disabled={!create}
        data-widget-slot-for={target.widget}
        {...{ [createCommandMarker]: target.widget }}
        onClick={(event) => create?.(event.currentTarget)}
      >
        {content}
      </Button>
    );
  }
  if (target.editor !== "transaction") {
    const open =
      target.editor === "template"
        ? openNewTemplateEditor
        : openNewRecurringDefinitionEditor;
    return (
      <Button type="button" onClick={(event) => open(event.currentTarget)}>
        {content}
      </Button>
    );
  }
  return (
    <Tooltip
      asChild
      hoverOnly
      label={`${label} · n (outside text fields and overlays)`}
    >
      <Button
        type="button"
        data-entry-modal-restore-target
        onClick={() => {
          openTransactionEntryPanel(
            undefined,
            captureTransactionEntryLaunchContext(),
          );
        }}
      >
        {content}
      </Button>
    </Tooltip>
  );
};
