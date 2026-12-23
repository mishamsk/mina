import { useEffect } from "react";

// Callers memoize the group and supply stable registry actions.
export const useShortcutGroup = <T>(
  group: T,
  register: (group: T) => void,
  unregister: (group: T) => void,
  enabled = true,
): void => {
  useEffect(() => {
    if (!enabled) return;
    register(group);
    return () => unregister(group);
  }, [enabled, group, register, unregister]);
};
