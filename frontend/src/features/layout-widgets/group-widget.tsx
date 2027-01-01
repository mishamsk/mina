import type { GroupWidgetConfig } from "@/api";
import { WidgetCard, WidgetFrame } from "@/features/widget-frame";
import type { WidgetProps } from "@/models/page-definition";

/** One card around the widgets the host lays out inside it. */
export const GroupWidget = ({ children }: WidgetProps<GroupWidgetConfig>) => (
  <WidgetFrame className="flex min-w-0 flex-col gap-3">
    <WidgetCard className="@container">{children}</WidgetCard>
  </WidgetFrame>
);
