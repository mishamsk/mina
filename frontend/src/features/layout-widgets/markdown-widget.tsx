import { Markdown, type MarkdownToJSX, RuleType } from "markdown-to-jsx/react";
import { type ComponentProps, useContext, useMemo } from "react";
import { Link } from "react-router";

import type { MarkdownWidgetConfig } from "@/api";
import { Tooltip } from "@/components/tooltip";
import { Checkbox } from "@/components/ui/checkbox";
import {
  FiguresFrame,
  LiveText,
  setFiguresAside,
} from "@/features/page-figures";
import {
  WidgetCard,
  WidgetFrame,
  WidgetSwitchesContext,
} from "@/features/widget-frame";
import { cn } from "@/lib/utils";
import type { WidgetProps } from "@/models/page-definition";
import { isInAppPath } from "@/utils/link";

/** Writes a live text's figures back as their author wrote them. */
interface Restoring {
  readonly restore: (text: string) => string;
}

/** In-app paths navigate without a reload; every other URL the sanitizer kept is a native link. */
const MarkdownLink = ({
  href: address,
  prefix,
  restore,
  title: hint,
  ...link
}: ComponentProps<"a"> & Restoring & { readonly prefix: string }) => {
  const href = address === undefined ? undefined : restore(address);
  const title = hint && restore(hint);
  const anchor =
    href !== undefined && isInAppPath(href) ? (
      <Link to={href} {...link} />
    ) : (
      <a
        href={href?.startsWith("#") ? `#${prefix}${href.slice(1)}` : href}
        {...link}
      />
    );
  return title ? (
    <Tooltip asChild label={title}>
      {anchor}
    </Tooltip>
  ) : (
    anchor
  );
};

const MarkdownImage = ({ alt, restore }: ComponentProps<"img"> & Restoring) =>
  alt && restore(alt);

const MarkdownCode = ({
  children,
  restore,
  ...code
}: ComponentProps<"code"> & Restoring) => (
  <code {...code}>
    {typeof children === "string" ? restore(children) : children}
  </code>
);

const MarkdownTaskBox = ({ checked }: ComponentProps<"input">) => (
  <Checkbox
    checked={checked}
    disabled
    className="mr-1 inline-flex align-middle after:hidden disabled:cursor-default disabled:opacity-100 disabled:shadow-[var(--shadow-chip)]!"
  />
);

const MarkdownTable = (table: ComponentProps<"table">) => (
  <div
    role="region"
    aria-label="Markdown table"
    tabIndex={0}
    className="overflow-x-auto"
  >
    <table {...table} />
  </div>
);

/**
 * The one Markdown setup: raw HTML stays literal text, nothing evaluates expressions, and a leading `---` is a rule.
 * Headings start at `h3`, or lower at `h4` under a title that is an `h3` itself. Images show their alt text so nothing
 * remote loads, task boxes are read-only and wide tables scroll inside the card. Override components are module-level:
 * one created per call would remount its element on every render, losing scroll and focus. `restore` belongs to live
 * text, whose figures were set aside: they are drawn in text and written back as they were everywhere else.
 */
const options = (
  prefix: string,
  lower: boolean,
  restore?: (text: string) => string,
): MarkdownToJSX.Options => ({
  disableFrontmatter: true,
  disableParsingRawHTML: true,
  forceBlock: true,
  forceWrapper: true,
  slugify: (text, slugify) => prefix + slugify(restore ? restore(text) : text),
  renderRule: (next, node, _, state) =>
    restore && node.type === RuleType.text ? (
      <LiveText key={state.key} text={restore(node.text)} />
    ) : (
      next()
    ),
  overrides: {
    a: {
      component: MarkdownLink,
      props: { prefix, restore: restore ?? String },
    },
    code: { component: MarkdownCode, props: { restore: restore ?? String } },
    h1: { component: lower ? "h4" : "h3" },
    h2: { component: lower ? "h5" : "h4" },
    h3: { component: lower ? "h6" : "h5" },
    h4: { component: "h6" },
    h5: { component: "h6" },
    img: { component: MarkdownImage, props: { restore: restore ?? String } },
    input: { component: MarkdownTaskBox },
    pre: { props: { role: "region", "aria-label": "Code block", tabIndex: 0 } },
    table: { component: MarkdownTable },
  },
});

const padding = "p-4 paper:px-3.5 paper:py-2";

const MarkdownText = ({
  restore,
  text,
  widgetId,
}: Partial<Restoring> & {
  readonly text: string;
  readonly widgetId: string;
}) => {
  const { grouped, showHeader, title } = useContext(WidgetSwitchesContext);
  const lower = Boolean(grouped && showHeader && title);
  return (
    <Markdown
      options={options(`markdown-${widgetId}-`, lower, restore)}
      className={cn("markdown-text", lower && "markdown-text--lower")}
    >
      {text}
    </Markdown>
  );
};

const LiveMarkdownWidget = (widget: WidgetProps<MarkdownWidgetConfig>) => {
  const { config, widgetId } = widget;
  const source = useMemo(() => setFiguresAside(config.text), [config.text]);
  return (
    <FiguresFrame {...widget} padding={padding}>
      <MarkdownText {...source} widgetId={widgetId} />
    </FiguresFrame>
  );
};

/**
 * The household's Markdown text in a card, headed only by a widget title. Only live text reads anything, and it shows
 * before its figures do.
 */
export const MarkdownWidget = (widget: WidgetProps<MarkdownWidgetConfig>) =>
  widget.config.live ? (
    <LiveMarkdownWidget {...widget} />
  ) : (
    <WidgetFrame className="flex min-w-0 flex-col gap-3">
      <WidgetCard padding={padding}>
        <MarkdownText text={widget.config.text} widgetId={widget.widgetId} />
      </WidgetCard>
    </WidgetFrame>
  );
