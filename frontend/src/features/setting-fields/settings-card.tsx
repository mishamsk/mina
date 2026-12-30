import { BracketsContent, Star, Terminal } from "pixelarticons/react";
import { type ReactNode, type RefObject } from "react";

import { type SettingField, type SettingSource } from "@/api";
import { Tooltip } from "@/components/tooltip";
import { Card, CardContent, CardHeader } from "@/components/ui/card";
import { Skeleton } from "@/components/ui/skeleton";

const SettingsSkeletonRow = () => (
  <div className="grid gap-3 border-t border-[var(--hairline)] pt-4 first:border-t-0 first:pt-0 md:grid-cols-[minmax(0,1fr)_minmax(12rem,0.8fr)]">
    <div className="grid gap-2">
      <Skeleton className="h-4 w-36 max-w-full" />
      <Skeleton className="h-4 w-full max-w-sm" />
    </div>
    <div>
      <Skeleton className="h-9 w-full" />
    </div>
  </div>
);

export const SettingsCardSkeleton = () => (
  <Card aria-hidden="true">
    <CardHeader>
      <Skeleton className="h-5 w-48 max-w-full" />
    </CardHeader>
    <CardContent>
      <div className="grid gap-4">
        <SettingsSkeletonRow />
        <SettingsSkeletonRow />
      </div>
    </CardContent>
  </Card>
);

const SettingValue = ({ field }: { readonly field: SettingField }) => {
  switch (field.control) {
    case "boolean":
      return (
        <span className="font-heading font-semibold">
          {field.value === "true" ? "Enabled" : "Disabled"}
        </span>
      );
    case "integer":
      return (
        <span className="font-mono break-all tabular-nums">{field.value}</span>
      );
    case "select":
    case "text":
      return (
        <span className="font-mono break-all whitespace-pre-wrap">
          {field.value}
        </span>
      );
  }
};

const SettingIndicator = ({
  children,
  label,
}: {
  readonly children: ReactNode;
  readonly label: string;
}) => (
  <Tooltip focusable={false} label={label}>
    <span
      aria-label={label}
      className="text-muted-foreground inline-flex size-4 shrink-0"
    >
      {children}
    </span>
  </Tooltip>
);

const SettingIndicators = ({ source }: { readonly source: SettingSource }) => {
  if (source === "default") {
    return null;
  }

  return (
    <span className="inline-flex shrink-0 items-center gap-1">
      {source === "cli_override" ? (
        <SettingIndicator label="CLI override">
          <Terminal aria-hidden="true" className="size-4" />
        </SettingIndicator>
      ) : null}
      {source === "environment" ? (
        <SettingIndicator label="Environment variable override">
          <BracketsContent aria-hidden="true" className="size-4" />
        </SettingIndicator>
      ) : null}
      <SettingIndicator label="Non-default value">
        <Star
          aria-hidden="true"
          className="size-4 text-[var(--color-class-adjustment-ink)]"
        />
      </SettingIndicator>
    </span>
  );
};

const SettingRow = ({ field }: { readonly field: SettingField }) => (
  <div
    className="grid gap-3 border-t border-[var(--hairline)] pt-4 first:border-t-0 first:pt-0 md:grid-cols-[minmax(0,1fr)_minmax(12rem,0.8fr)] md:items-start"
    data-testid={`setting-${field.setting_key}`}
  >
    <dt className="min-w-0">
      <div className="flex min-w-0 flex-wrap items-center gap-1">
        <p className="font-heading min-w-0 text-sm font-semibold break-words">
          {field.label}
        </p>
        <SettingIndicators source={field.source} />
      </div>
      <p className="text-muted-foreground mt-1 font-sans text-sm break-words">
        {field.help}
      </p>
    </dt>
    <dd className="min-w-0">
      <div className="bg-muted flex min-h-9 min-w-0 items-center border border-[var(--border-ink)] px-3 py-2 text-sm">
        <SettingValue field={field} />
      </div>
    </dd>
  </div>
);

/** The heading of a settings card. With `focusRef` it can take focus from code. */
export const SettingsCardHeading = ({
  children,
  focusRef,
}: {
  readonly children: ReactNode;
  readonly focusRef?: RefObject<HTMLHeadingElement | null>;
}) => (
  <h2
    ref={focusRef}
    tabIndex={focusRef ? -1 : undefined}
    className="font-heading text-base leading-snug font-semibold break-words uppercase"
  >
    {children}
  </h2>
);

/** One titled group of read-only host settings with their source indicators. */
export const SettingsCard = ({
  fields,
  heading,
  headingRef,
  testId,
}: {
  readonly fields: readonly SettingField[];
  readonly heading: string;
  readonly headingRef?: RefObject<HTMLHeadingElement | null>;
  readonly testId?: string;
}) => (
  <Card data-testid={testId}>
    <CardHeader>
      <SettingsCardHeading focusRef={headingRef}>{heading}</SettingsCardHeading>
    </CardHeader>
    <CardContent>
      <dl className="grid gap-4">
        {fields.map((field) => (
          <SettingRow key={field.setting_key} field={field} />
        ))}
      </dl>
    </CardContent>
  </Card>
);
