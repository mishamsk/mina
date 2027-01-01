import { Reload } from "pixelarticons/react";
import {
  type ComponentType,
  type ReactNode,
  type RefObject,
  useEffect,
  useRef,
  useState,
} from "react";

import { apiErrorDetails } from "@/api";
import { Button } from "@/components/ui/button";
import { useCommandPaletteOpen } from "@/store";

export interface SettingsReadContentProps<Data> {
  readonly data: Data;
  /** Goes on the first heading of the content, which takes focus after a successful retry. */
  readonly focusTargetRef: RefObject<HTMLHeadingElement | null>;
}

interface SettingsReadProps<Data> {
  readonly Content: ComponentType<SettingsReadContentProps<Data>>;
  readonly failure: string;
  readonly pageTitleRef: RefObject<HTMLHeadingElement | null>;
  /** Defined outside the component: a new function reads again. */
  readonly read: () => Promise<{
    readonly data?: Data;
    readonly error?: unknown;
  }>;
  readonly skeleton: ReactNode;
}

/** One settings read: its placeholder, its content, and its failure with Retry. */
export const SettingsRead = <Data,>({
  Content,
  failure,
  pageTitleRef,
  read,
  skeleton,
}: SettingsReadProps<Data>) => {
  const commandPaletteOpen = useCommandPaletteOpen();
  const loadedFocusTargetRef = useRef<HTMLHeadingElement>(null);
  const retryFocusPendingRef = useRef(false);
  const retryButtonRef = useRef<HTMLButtonElement>(null);
  const [data, setData] = useState<Data>();
  const [errorDetails, setErrorDetails] = useState<string>();
  const [loading, setLoading] = useState(true);
  const [revision, setRevision] = useState(0);

  useEffect(() => {
    let active = true;
    void read().then((result) => {
      if (!active) {
        return;
      }
      if (result.data) {
        setData(result.data);
        setErrorDetails(undefined);
        setLoading(false);
        return;
      }
      setErrorDetails(apiErrorDetails(result.error, failure));
      setLoading(false);
    });
    return () => {
      active = false;
    };
  }, [failure, read, revision]);

  useEffect(() => {
    if (!data || !retryFocusPendingRef.current || commandPaletteOpen) {
      return;
    }
    retryFocusPendingRef.current = false;
    let focusFrame: number | undefined;
    const paletteRestoreFrame = window.requestAnimationFrame(() => {
      focusFrame = window.requestAnimationFrame(() => {
        if (
          document.activeElement === document.body ||
          document.activeElement === pageTitleRef.current
        ) {
          loadedFocusTargetRef.current?.focus();
        }
      });
    });
    return () => {
      window.cancelAnimationFrame(paletteRestoreFrame);
      if (focusFrame !== undefined) {
        window.cancelAnimationFrame(focusFrame);
      }
    };
  }, [commandPaletteOpen, data, pageTitleRef]);

  useEffect(() => {
    if (!errorDetails || !retryFocusPendingRef.current || commandPaletteOpen) {
      return;
    }
    retryFocusPendingRef.current = false;
    if (
      document.activeElement === document.body ||
      document.activeElement === pageTitleRef.current
    ) {
      retryButtonRef.current?.focus();
    }
  }, [commandPaletteOpen, errorDetails, pageTitleRef]);

  if (loading) {
    return skeleton;
  }
  if (errorDetails) {
    return (
      <div
        className="border-destructive bg-card border-2 p-4 shadow-[var(--shadow-pixel)]"
        role="alert"
      >
        <p className="text-destructive font-semibold">{failure}</p>
        <details className="text-muted-foreground mt-3 text-sm">
          <summary className="text-foreground cursor-pointer">
            API error
          </summary>
          <pre className="mt-2 overflow-auto font-mono text-xs whitespace-pre-wrap">
            {errorDetails}
          </pre>
        </details>
        <Button
          ref={retryButtonRef}
          type="button"
          variant="outline"
          className="mt-4"
          onClick={() => {
            retryFocusPendingRef.current = true;
            pageTitleRef.current?.focus({ preventScroll: true });
            setData(undefined);
            setErrorDetails(undefined);
            setLoading(true);
            setRevision((current) => current + 1);
          }}
        >
          <Reload aria-hidden="true" />
          Retry
        </Button>
      </div>
    );
  }
  return data ? (
    <Content data={data} focusTargetRef={loadedFocusTargetRef} />
  ) : null;
};
