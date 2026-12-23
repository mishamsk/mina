import { useWidgetShortcutGroup } from "@/features/overlay-focus";
import type { KeyboardShortcut, ShortcutGroup } from "@/store";

const listSearchShortcuts: readonly KeyboardShortcut[] = [
  { id: "list-search-slash", keys: ["/"], label: "Focus list search" },
  {
    id: "list-search-primary-shift-f",
    keys: ["Mod", "Shift", "F"],
    label: "Focus list search",
  },
];

const listSearchShortcutGroup: ShortcutGroup = {
  id: "list-search",
  title: "List search",
  order: 5,
  shortcuts: listSearchShortcuts,
};

export const useListSearchShortcuts = (): void => {
  useWidgetShortcutGroup(listSearchShortcutGroup);
};
