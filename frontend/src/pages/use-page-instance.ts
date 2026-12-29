import { useLayoutEffect, useState } from "react";
import { useLocation } from "react-router";

import {
  clearPageInstance,
  type PageInstance,
  resolvePage,
  setPageInstance,
} from "@/store";

/** Keep the published object stable while mounted widgets contribute Entry rows to it. */
export const usePageInstance = (page?: PageInstance) => {
  const location = useLocation();
  const showing = page ?? resolvePage(location);
  const [instance, setInstance] = useState(showing);
  if (instance.key !== showing.key) setInstance(showing);
  useLayoutEffect(() => {
    setPageInstance(instance);
    return () => clearPageInstance(instance);
  }, [instance]);
  return instance;
};
