import { useEffect, useRef } from "react";

import { getSettings, type SettingsResponse } from "@/api";
import { Skeleton } from "@/components/ui/skeleton";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { PageHeader, PageHelp } from "@/features/app-shell";
import {
  SettingsCard,
  SettingsCardSkeleton,
  SettingsRead,
  type SettingsReadContentProps,
} from "@/features/setting-fields";

import { providerTabs } from "./provider-tabs";

const minaTab = "mina";

const readSettings = () => getSettings();

const MinaSettingsSkeleton = () => (
  <div className="grid gap-6" aria-label="Loading settings" aria-busy="true">
    <div className="bg-card text-card-foreground grid min-w-0 gap-1 border-2 border-[var(--border-ink)] p-3 shadow-[var(--shadow-pixel)] sm:grid-cols-[auto_minmax(0,1fr)] sm:items-center sm:gap-4">
      <Skeleton className="h-5 w-28" />
      <Skeleton className="h-7 w-full sm:ml-auto sm:max-w-md" />
    </div>
    <SettingsCardSkeleton />
  </div>
);

const MinaSettings = ({
  data: settings,
  focusTargetRef,
}: SettingsReadContentProps<SettingsResponse>) => (
  <div className="grid gap-6">
    <div className="bg-card text-card-foreground grid min-w-0 gap-1 border-2 border-[var(--border-ink)] p-3 shadow-[var(--shadow-pixel)] sm:grid-cols-[auto_minmax(0,1fr)] sm:items-center sm:gap-4">
      <span className="font-heading text-sm font-semibold uppercase">
        Config file
      </span>
      <code className="bg-muted min-w-0 border border-[var(--border-ink)] px-2 py-1 text-xs break-all whitespace-pre-wrap sm:text-right">
        {settings.config_file_path || "Unavailable"}
      </code>
    </div>

    <div className="grid gap-5">
      {settings.groups.map((group, index) => (
        <SettingsCard
          key={group.group_key}
          fields={group.fields}
          heading={group.label}
          headingRef={index === 0 ? focusTargetRef : undefined}
          testId={`settings-group-${group.group_key}`}
        />
      ))}
    </div>
  </div>
);

export const SettingsPageContent = ({
  onTabChange,
  tab,
}: {
  readonly onTabChange: (tab: string) => void;
  /** The address's tab; an unknown or missing one shows Mina. */
  readonly tab: string | null;
}) => {
  const pageTitleRef = useRef<HTMLHeadingElement>(null);
  const activeTab =
    tab !== null && Object.hasOwn(providerTabs, tab) ? tab : minaTab;

  useEffect(() => {
    const focusFrame = window.requestAnimationFrame(() => {
      const activeElement = document.activeElement;
      if (
        activeElement === document.body ||
        (activeElement instanceof HTMLAnchorElement &&
          activeElement.pathname === "/settings")
      ) {
        pageTitleRef.current?.focus({ preventScroll: true });
      }
    });
    return () => {
      window.cancelAnimationFrame(focusFrame);
    };
  }, []);

  return (
    <section
      className="flex h-[calc(100svh-2.5rem)] min-h-0 min-w-0 [scrollbar-width:none] flex-col gap-6 overflow-y-auto pb-1 [&::-webkit-scrollbar]:hidden"
      aria-labelledby="settings-title"
    >
      <PageHeader
        title="Settings"
        titleClassName="outline-none"
        titleId="settings-title"
        titleRef={pageTitleRef}
        titleTabIndex={-1}
        eyebrow="Process configuration"
        help={
          <PageHelp label="Settings help">
            Mina loads configuration once at startup. This page reports the
            active values and their sources without changing the running process
            or its config file.
          </PageHelp>
        }
      />

      <Tabs value={activeTab} onValueChange={onTabChange}>
        <TabsList aria-label="Settings views">
          <TabsTrigger value={minaTab}>Mina</TabsTrigger>
          {Object.entries(providerTabs).map(([providerID, { label }]) => (
            <TabsTrigger key={providerID} value={providerID}>
              {label}
            </TabsTrigger>
          ))}
        </TabsList>
        <TabsContent value={minaTab}>
          <SettingsRead
            Content={MinaSettings}
            failure="Settings could not be loaded."
            pageTitleRef={pageTitleRef}
            read={readSettings}
            skeleton={<MinaSettingsSkeleton />}
          />
        </TabsContent>
        {Object.entries(providerTabs).map(([providerID, { Content }]) => (
          <TabsContent key={providerID} value={providerID}>
            <Content pageTitleRef={pageTitleRef} />
          </TabsContent>
        ))}
      </Tabs>
    </section>
  );
};
