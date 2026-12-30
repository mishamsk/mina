import type { ReactNode } from "react";

import type {
  PageRoleTarget,
  PageScopeEntityKind,
  PageWidget,
  PageWidgetScope,
} from "@/api";

export type PageRead = PageRoleTarget;

export type WidgetKind = PageWidget["kind"];

export type WidgetConfig<TKind extends WidgetKind> = Extract<
  PageWidget,
  { readonly kind: TKind }
>["config"];

/** One entity input a widget resolved, from a fixed scope or the page address: a leaf or member by ID, or a group by path. */
export type ResolvedScope =
  | {
      readonly entity_kind: PageScopeEntityKind;
      readonly scope_kind: "leaf";
      readonly id: number;
    }
  | {
      readonly entity_kind: Exclude<PageScopeEntityKind, "member">;
      readonly scope_kind: "group";
      readonly path: string;
    };

/** Everything a widget receives. */
export interface WidgetProps<TConfig> {
  /** A group's widgets, laid out by the host; no other kind receives any. */
  readonly children?: ReactNode;
  readonly config: TConfig;
  readonly pageRead: PageRead;
  /** The declared binding: `shell` inherits the page scope, `fixed` names its own entity; a bound widget never widens without its entity. */
  readonly scope?: PageWidgetScope;
  readonly widgetId: string;
}
