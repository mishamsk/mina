import { Plus } from "pixelarticons/react";
import { useContext } from "react";
import { Link } from "react-router";

import type { PageHeaderAction as Action } from "@/api";
import { Tooltip } from "@/components/tooltip";
import { Button } from "@/components/ui/button";
import { captureTransactionEntryLaunchContext } from "@/features/ledger";
import { PageCommandsContext } from "@/features/widget-frame";
import {
  openNewRecurringDefinitionEditor,
  openNewTemplateEditor,
  openTransactionEntryPanel,
} from "@/store";
import { isInAppPath } from "@/utils/link";

const openEditor = {
  recurring: openNewRecurringDefinitionEditor,
  template: openNewTemplateEditor,
  transaction: (opener: HTMLElement) => {
    openTransactionEntryPanel(
      opener,
      undefined,
      captureTransactionEntryLaunchContext(),
    );
  },
};

/**
 * A page's configured header button. A link draws as an outline link, opening an in-app path in place, with `{id}`
 * standing for the page scope entity's ID and nothing drawn until it is known. Editor and widget targets draw as one New
 * button: an editor opens a new item as `n`, the palette and each list's own button do, and a widget target presses that
 * widget's registered create command.
 */
export const PageHeaderAction = ({
  action: { label, target },
  scopeId,
  verbatim,
}: {
  readonly action: Action;
  readonly scopeId?: number;
  /** Draws the label as typed. */
  readonly verbatim: boolean;
}) => {
  const commands = useContext(PageCommandsContext)?.commands;
  const className = verbatim ? "normal-case" : undefined;
  if ("link" in target) {
    if (target.link.includes("{id}") && scopeId === undefined) return null;
    const link = target.link.replaceAll(
      "{id}",
      encodeURIComponent(String(scopeId)),
    );
    return (
      <Button asChild variant="outline" className={className}>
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
      ? commands?.get(target.widget)?.create
      : openEditor[target.editor];
  const button = (
    <Button
      type="button"
      className={className}
      disabled={!create}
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
