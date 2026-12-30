import { SettingsPageContent } from "@/features/settings";
import { useShortcutGroup } from "@/hooks/use-shortcut-group";
import { registerShortcutGroup, unregisterShortcutGroup } from "@/store";

import { tabShortcutGroup, useTabParameter } from "./page-tabs";
import { usePageInstance } from "./use-page-instance";

const settingsShortcuts = tabShortcutGroup("settings", "Settings");

export const SettingsPage = () => {
  usePageInstance();
  useShortcutGroup(
    settingsShortcuts,
    registerShortcutGroup,
    unregisterShortcutGroup,
  );
  const [tab, setTab] = useTabParameter();
  return <SettingsPageContent tab={tab} onTabChange={setTab} />;
};
