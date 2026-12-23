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

type Editor = Extract<Action["target"], { editor: unknown }>["editor"];

/** The launches `n`, the command palette and each list's own New button use for a new item. */
const openEditor: Readonly<Record<Editor, (opener: HTMLElement) => void>> = {
  recurring: openNewRecurringDefinitionEditor,
  template: openNewTemplateEditor,
  transaction: () => {
    openTransactionEntryPanel(
      undefined,
      captureTransactionEntryLaunchContext(),
    );
  },
};

const noCommands: ReadonlyMap<string, CreateCommand> = new Map();

/**
 * A page header's configured button. Editor and widget targets draw as a New button: an editor opens for a new item,
 * and a widget target presses that widget's create command once it has registered, with this button as the opener. A
 * link draws as an outline link, in-app through the router and https natively.
 */
export const PageHeaderAction = ({
  action: { label, target },
  commands = noCommands,
}: {
  readonly action: Action;
  /** The page's registered create commands; pages without widget targets omit them. */
  readonly commands?: ReadonlyMap<string, CreateCommand>;
}) => {
  if ("link" in target) {
    return (
      <Button asChild variant="outline">
        {target.link.startsWith("/") ? (
          <Link to={target.link}>{label}</Link>
        ) : (
          <a href={target.link}>{label}</a>
        )}
      </Button>
    );
  }
  const content = (
    <>
      <Plus aria-hidden="true" />
      {label}
    </>
  );
  if ("widget" in target) {
    const create = commands.get(target.widget);
    return (
      <Button
        type="button"
        disabled={!create}
        data-widget-slot-for={target.widget}
        {...{ [createCommandMarker]: target.widget }}
        onClick={(event) => {
          create?.(event.currentTarget);
        }}
      >
        {content}
      </Button>
    );
  }
  const editor = target.editor;
  const button = (
    <Button
      type="button"
      data-entry-modal-restore-target={
        editor === "transaction" ? "" : undefined
      }
      onClick={(event) => {
        openEditor[editor](event.currentTarget);
      }}
    >
      {content}
    </Button>
  );
  return editor === "transaction" ? (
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
