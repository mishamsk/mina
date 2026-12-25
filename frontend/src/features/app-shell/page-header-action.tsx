import { Plus } from "pixelarticons/react";
import { Link } from "react-router";

import type { PageHeaderAction as Action } from "@/api";
import { Tooltip } from "@/components/tooltip";
import { Button } from "@/components/ui/button";
import { captureTransactionEntryLaunchContext } from "@/features/ledger";
import type { CreateCommand } from "@/features/widget-frame";
import {
  openNewRecurringDefinitionEditor,
  openNewTemplateEditor,
  openTransactionEntryPanel,
} from "@/store";
import { isInAppPath } from "@/utils/link";

const openEditor = {
  recurring: openNewRecurringDefinitionEditor,
  template: openNewTemplateEditor,
  transaction: () => {
    openTransactionEntryPanel(
      undefined,
      captureTransactionEntryLaunchContext(),
    );
  },
};

/**
 * A page's configured header button. A link draws as an outline link, opening an in-app path in place, with `{id}`
 * standing for the page scope entity's ID and nothing drawn until it is known. Editor and widget targets draw as one New button that the editors fall back
 * to: an editor opens a new item as `n`, the palette and each list's own button do, and a widget target presses that
 * widget's registered create command.
 */
export const PageHeaderAction = ({
  action: { label, target },
  commands,
  scopeId,
}: {
  readonly action: Action;
  readonly commands?: ReadonlyMap<string, CreateCommand>;
  readonly scopeId?: number;
}) => {
  if ("link" in target) {
    if (target.link.includes("{id}") && scopeId === undefined) return null;
    const link = target.link.replaceAll(
      "{id}",
      encodeURIComponent(String(scopeId)),
    );
    return (
      <Button asChild variant="outline">
        {isInAppPath(link) ? (
          <Link to={link}>{label}</Link>
        ) : (
          <a href={link}>{label}</a>
        )}
      </Button>
    );
  }
  const create =
    "widget" in target
      ? commands?.get(target.widget)
      : openEditor[target.editor];
  const button = (
    <Button
      type="button"
      disabled={!create}
      data-entry-modal-restore-target=""
      data-template-editor-restore-target=""
      data-widget-slot-for={"widget" in target ? target.widget : undefined}
      onClick={(event) => create?.(event.currentTarget)}
    >
      <Plus aria-hidden="true" />
      {label}
    </Button>
  );
  return "editor" in target && target.editor === "transaction" ? (
    <Tooltip
      asChild
      hoverOnly
      label={`${label} · n (outside text fields and overlays)`}
    >
      {button}
    </Tooltip>
  ) : (
    button
  );
};
