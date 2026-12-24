import { type ReactNode, useContext } from "react";
import { createPortal } from "react-dom";

import { MobileTableControls } from "@/components/mobile-table-controls";
import { WidgetIdContext } from "@/features/overlay-focus";
import { ControlsTargetContext } from "@/features/widget-frame";

/**
 * A table's search and filter row, drawn in the controls widget the table names and joining compact Controls there.
 * A table that names none draws no row. The row stays the table's, so focus and shortcuts resolve to it.
 */
export const WidgetToolbar = ({
  children,
}: {
  readonly children: ReactNode;
}) => {
  const target = useContext(ControlsTargetContext);
  const widgetId = useContext(WidgetIdContext);
  return target
    ? createPortal(
        <div className="contents" data-widget-slot-for={widgetId}>
          <MobileTableControls>{children}</MobileTableControls>
        </div>,
        target,
      )
    : null;
};
