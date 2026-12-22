import { useLayoutEffect, useRef } from "react";
import { Navigate, useParams, useSearchParams } from "react-router";

import { PageHelp } from "@/components/page-help";
import { PageHeader } from "@/features/app-shell";
import { usePageDefinition } from "@/features/page-definitions";
import { UrlInputsContext } from "@/features/page-scope";

import { StoredPageWidgets } from "./stored-page-widgets";

/** A custom page stored by an agent, rendered from its definition at `/pages/:pageId`. */
export const CustomPage = () => {
  const { pageId = "" } = useParams();
  return pageId.startsWith("custom_") ? (
    <CustomPageContent key={pageId} pageId={pageId} />
  ) : (
    <Navigate to="/overview" replace />
  );
};

const CustomPageContent = ({ pageId }: { readonly pageId: string }) => {
  const [params] = useSearchParams();
  const initialEntry = useRef(params.get("entry"));
  const heading = useRef<HTMLHeadingElement>(null);
  useLayoutEffect(() => {
    if (!initialEntry.current && document.activeElement === document.body)
      heading.current?.focus();
  }, []);
  const page = usePageDefinition(pageId);
  const title =
    page.status === "ready"
      ? page.definition.title
      : page.status === "missing"
        ? "Page not found"
        : "Page";

  return (
    <section
      className="flex flex-col gap-6"
      aria-labelledby="custom-page-title"
    >
      <PageHeader
        title={title}
        titleClassName="wrap-anywhere normal-case!"
        help={
          <PageHelp label="Custom page help">
            This page shows a saved layout of household widgets. Reload to see
            changes made through the API, CLI or MCP.
          </PageHelp>
        }
        titleRef={heading}
        titleId="custom-page-title"
        titleTabIndex={-1}
        eyebrow="Custom page"
      />
      <UrlInputsContext value>
        <StoredPageWidgets resource={page} />
      </UrlInputsContext>
    </section>
  );
};
