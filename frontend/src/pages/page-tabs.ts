import { useSearchParams } from "react-router";

import { type ShortcutGroup } from "@/store";

/** Reads and writes the page's `tab` query parameter; every other parameter of the address stays. */
export const useTabParameter = (): readonly [
  string | null,
  (tab: string) => void,
] => {
  const [searchParams, setSearchParams] = useSearchParams();
  const setTab = (tab: string) => {
    setSearchParams((current) => {
      const next = new URLSearchParams(current);
      next.set("tab", tab);
      return next;
    });
  };
  return [searchParams.get("tab"), setTab];
};

/** Keyboard help for a page whose tabs use the shared tab strip. */
export const tabShortcutGroup = (id: string, title: string): ShortcutGroup => ({
  id,
  title,
  order: 10,
  shortcuts: [
    { id: `${id}-0`, keys: ["←", "→"], label: "Switch tabs" },
    { id: `${id}-1`, keys: ["Home"], label: "Go to the first tab" },
    { id: `${id}-2`, keys: ["End"], label: "Go to the last tab" },
  ],
});
