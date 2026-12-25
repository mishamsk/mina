import { Navigate, useParams } from "react-router";

import { usePageDefinition } from "@/features/page-definitions";

import { StoredPage } from "./page-shell";

/** A custom page stored by an agent, rendered from its definition at `/pages/:pageId`. */
export const CustomPage = () => {
  const { pageId = "" } = useParams();
  return pageId.startsWith("custom_") ? (
    <CustomPageContent pageId={pageId} />
  ) : (
    <Navigate to="/overview" replace />
  );
};

/** Runs as the heading of each page instance mounts, leaving focus alone where a control or a pending entry owns it. */
const focusHeading = (heading: HTMLHeadingElement | null) => {
  if (
    document.activeElement === document.body &&
    !new URLSearchParams(window.location.search).get("entry")
  )
    heading?.focus();
};

const CustomPageContent = ({ pageId }: { readonly pageId: string }) => (
  <StoredPage
    pageId={pageId}
    resource={usePageDefinition({ page_id: pageId })}
    fallbackTitle="Page"
    missingTitle="Page not found"
    titleClassName="wrap-anywhere normal-case!"
    titleId="custom-page-title"
    titleRef={focusHeading}
  />
);
