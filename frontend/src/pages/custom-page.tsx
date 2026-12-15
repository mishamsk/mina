import { Navigate, useParams } from "react-router";

import { PageHeader } from "@/features/app-shell";
import { usePageDefinition } from "@/features/page-definitions";

import { StoredPageWidgets } from "./stored-page-widgets";

/** A custom page stored by an agent, rendered from its definition at `/pages/:pageId`. */
export const CustomPage = () => {
  const { pageId = "" } = useParams();
  return pageId.startsWith("custom_") ? (
    <CustomPageContent pageId={pageId} />
  ) : (
    <Navigate to="/overview" replace />
  );
};

const CustomPageContent = ({ pageId }: { readonly pageId: string }) => {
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
        titleId="custom-page-title"
        titleTabIndex={-1}
        eyebrow="Custom page"
      />
      <StoredPageWidgets key={pageId} resource={page} />
    </section>
  );
};
