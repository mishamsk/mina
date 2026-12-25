import { useEffect, useState } from "react";

import { getPageInstance } from "@/store";

import { captureOverlayOpener, restoreOverlayOpener } from "./overlay-opener";

/**
 * Records the control an overlay opens from as the overlay mounts, and returns focus to it as the overlay unmounts. An
 * overlay that leaves together with its page returns nothing, since the next page takes focus itself.
 */
export const useOverlayOpener = (control: HTMLElement | undefined): void => {
  const [opener] = useState(() => captureOverlayOpener(control));
  useEffect(
    () => () => {
      if (opener.pageKey === getPageInstance()?.key) {
        restoreOverlayOpener(opener);
      }
    },
    [opener],
  );
};
