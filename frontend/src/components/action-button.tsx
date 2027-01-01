import { type ReactNode } from "react";

import { Tooltip } from "@/components/tooltip";
import { Button } from "@/components/ui/button";

/** A text button held, and still focusable, while another action runs, and with its reason when it is unavailable. */
export const ActionButton = ({
  children,
  onClick,
  pending,
  unavailable,
  variant = "outline",
}: {
  readonly children: ReactNode;
  readonly onClick: (opener: HTMLElement) => void;
  readonly pending: boolean;
  readonly unavailable?: string;
  readonly variant?: "default" | "destructive" | "outline";
}) => {
  const held = pending || unavailable !== undefined;
  const button = (
    <Button
      type="button"
      variant={variant}
      aria-disabled={held ? true : undefined}
      onClick={(event) => {
        if (!held) onClick(event.currentTarget);
      }}
    >
      {children}
    </Button>
  );
  return unavailable ? (
    <Tooltip asChild label={unavailable}>
      {button}
    </Tooltip>
  ) : (
    button
  );
};

/** An action's error, in the block the action belongs to. */
export const ActionFailure = ({
  message,
}: {
  readonly message: string | undefined;
}) =>
  message ? (
    <p
      className="border-destructive text-destructive border-2 p-2 text-sm"
      role="alert"
    >
      {message}
    </p>
  ) : null;
