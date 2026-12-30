import { type ReactNode, type RefObject } from "react";

import { getProvider, type ProviderResponse, type ProviderState } from "@/api";
import { Card, CardContent, CardHeader } from "@/components/ui/card";
import {
  SettingsCard,
  SettingsCardHeading,
  SettingsCardSkeleton,
  SettingsRead,
  type SettingsReadContentProps,
} from "@/features/setting-fields";

const readPlaid = () => getProvider({ path: { provider_id: "plaid" } });

const StatusCard = ({
  children,
  heading,
  headingRef,
}: {
  readonly children: ReactNode;
  readonly heading: string;
  readonly headingRef?: RefObject<HTMLHeadingElement | null>;
}) => (
  <Card data-testid="plaid-status">
    <CardHeader>
      <SettingsCardHeading focusRef={headingRef}>{heading}</SettingsCardHeading>
    </CardHeader>
    <CardContent className="grid gap-3 font-sans text-sm">
      {children}
    </CardContent>
  </Card>
);

const MissingKeys = ({
  data: provider,
  focusTargetRef,
}: SettingsReadContentProps<ProviderResponse>) => (
  <StatusCard heading="Plaid is not configured" headingRef={focusTargetRef}>
    <p>Missing from the environment of the Mina process:</p>
    <ul className="grid justify-items-start gap-2">
      {provider.keys
        .filter((key) => !key.is_set)
        .map((key) => (
          <li key={key.name}>
            <code className="bg-muted border border-[var(--border-ink)] px-2 py-1 font-mono text-xs break-all">
              {key.name}
            </code>
          </li>
        ))}
    </ul>
    <p className="text-muted-foreground">
      Plaid needs both of its keys. Mina reads them when it starts and never
      stores or shows them.
    </p>
  </StatusCard>
);

const notices: Record<
  Exclude<ProviderState, "not_configured">,
  { readonly heading: string; readonly text: string }
> = {
  configuration_unreadable: {
    heading: "Provider configuration cannot be read",
    text: "Plaid stays off, and Mina leaves the file as it is.",
  },
  demo: { heading: "Demo", text: "Plaid is not contacted in demo." },
  ready: {
    heading: "Plaid is configured",
    text: "Both keys are set in the environment of the Mina process.",
  },
};

const PlaidContent = ({
  data: provider,
  focusTargetRef,
}: SettingsReadContentProps<ProviderResponse>) => {
  if (provider.state === "not_configured") {
    return <MissingKeys data={provider} focusTargetRef={focusTargetRef} />;
  }
  const notice = notices[provider.state];
  return (
    <div className="grid gap-5">
      <SettingsCard
        fields={provider.settings}
        heading="Host settings"
        headingRef={focusTargetRef}
      />
      <StatusCard heading={notice.heading}>
        {provider.state === "configuration_unreadable" ? (
          <p>Reason: {provider.reason}.</p>
        ) : null}
        <p>{notice.text}</p>
      </StatusCard>
    </div>
  );
};

/** The Plaid tab of Settings. It only reads the provider's status, which never contacts Plaid. */
export const PlaidSettingsTab = ({
  pageTitleRef,
}: {
  readonly pageTitleRef: RefObject<HTMLHeadingElement | null>;
}) => (
  <SettingsRead
    Content={PlaidContent}
    failure="Plaid status could not be loaded."
    pageTitleRef={pageTitleRef}
    read={readPlaid}
    skeleton={
      <div aria-label="Loading Plaid status" aria-busy="true">
        <SettingsCardSkeleton />
      </div>
    }
  />
);
