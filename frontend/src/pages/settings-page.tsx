import { SettingsPageContent } from "@/features/settings";

import { usePageInstance } from "./use-page-instance";

export const SettingsPage = () => {
  usePageInstance();
  return <SettingsPageContent />;
};
