import {
  type FocusEvent,
  type ReactNode,
  useEffect,
  useLayoutEffect,
  useRef,
  useState,
} from "react";

import {
  Tooltip as TooltipRoot,
  TooltipContent,
  TooltipProvider,
  TooltipTrigger,
} from "@/components/ui/tooltip";
import { cn } from "@/lib/utils";

interface TooltipProps {
  readonly asChild?: boolean;
  readonly children: ReactNode;
  readonly className?: string;
  readonly disabled?: boolean;
  readonly focusable?: boolean;
  readonly forceOpen?: boolean;
  readonly hoverOnly?: boolean;
  readonly label: string;
  readonly onEscape?: () => void;
  readonly persistentForceOpen?: boolean;
  readonly redispatchEscape?: boolean;
  readonly triggerLabel?: string;
}

const suppressFocusTooltipAttribute = "data-mina-suppress-focus-tooltip";

export const focusWithoutTooltip = (
  element: HTMLElement | null | undefined,
  options?: FocusOptions,
) => {
  if (!element) {
    return;
  }

  element.setAttribute(suppressFocusTooltipAttribute, "true");
  element.focus(options);
  window.requestAnimationFrame(() => {
    element.removeAttribute(suppressFocusTooltipAttribute);
  });
};

export const AppTooltipProvider = ({
  children,
}: {
  readonly children: ReactNode;
}) => (
  <TooltipProvider delayDuration={150} disableHoverableContent>
    {children}
  </TooltipProvider>
);

export const Tooltip = ({
  asChild = false,
  children,
  className,
  disabled = false,
  focusable = true,
  forceOpen = false,
  hoverOnly = false,
  label,
  onEscape,
  persistentForceOpen = false,
  redispatchEscape = true,
  triggerLabel,
}: TooltipProps) => {
  const [open, setOpen] = useState(false);
  const [forcedOpenState, setForcedOpenState] = useState({
    dismissed: false,
    source: forceOpen,
  });
  const forwardEscapeTargetRef = useRef<EventTarget | null>(null);
  const wrapperRef = useRef<HTMLSpanElement>(null);
  const suppressNextOpenRef = useRef(false);
  if (forcedOpenState.source !== forceOpen) {
    setForcedOpenState({ dismissed: false, source: forceOpen });
  }
  const forcedOpenDismissed =
    forcedOpenState.source === forceOpen && forcedOpenState.dismissed;
  const effectiveOpen = disabled
    ? false
    : (forceOpen && !forcedOpenDismissed) || open;

  useEffect(() => {
    if (effectiveOpen || !forwardEscapeTargetRef.current) {
      return;
    }

    const target = forwardEscapeTargetRef.current;
    forwardEscapeTargetRef.current = null;
    const timeout = window.setTimeout(() => {
      target.dispatchEvent(
        new KeyboardEvent("keydown", {
          bubbles: true,
          cancelable: true,
          code: "Escape",
          composed: true,
          key: "Escape",
        }),
      );
    });

    return () => {
      window.clearTimeout(timeout);
    };
  }, [effectiveOpen]);

  // A focused wrapper that stops being focusable hands focus to the control it wraps.
  useLayoutEffect(() => {
    const wrapper = wrapperRef.current;
    if (!wrapper) return;
    const handOff = (event: globalThis.FocusEvent) => {
      if (
        event.target !== wrapper ||
        event.relatedTarget !== null ||
        wrapper.hasAttribute("tabindex")
      )
        return;
      // The wrapped control may be enabled in the same update, so hand off once it settles.
      queueMicrotask(() => {
        if (document.activeElement !== document.body) return;
        wrapper
          .querySelector<HTMLElement>(
            "button:not(:disabled), input:not(:disabled), select:not(:disabled), textarea:not(:disabled), a[href], [tabindex]:not([tabindex='-1'])",
          )
          ?.focus({ preventScroll: true });
      });
    };
    wrapper.addEventListener("focusout", handOff);
    return () => {
      wrapper.removeEventListener("focusout", handOff);
    };
  }, [asChild]);

  const handleFocusCapture = (event: FocusEvent<HTMLElement>) => {
    if (hoverOnly) return;
    if (
      event.currentTarget.hasAttribute(suppressFocusTooltipAttribute) ||
      (event.target instanceof HTMLElement &&
        event.target.closest(`[${suppressFocusTooltipAttribute}]`))
    ) {
      suppressNextOpenRef.current = true;
    }
  };

  const handleOpenChange = (nextOpen: boolean) => {
    if (disabled) {
      setOpen(false);
      return;
    }

    if (nextOpen && suppressNextOpenRef.current) {
      suppressNextOpenRef.current = false;
      setOpen(false);
      return;
    }

    if (nextOpen) {
      setForcedOpenState({ dismissed: false, source: forceOpen });
    } else if (forceOpen && !persistentForceOpen) {
      setForcedOpenState({ dismissed: true, source: forceOpen });
    }

    if (!nextOpen) {
      suppressNextOpenRef.current = false;
    }
    setOpen(nextOpen);
  };

  const handleEscapeKeyDown = (event: KeyboardEvent) => {
    // Another overlay took this Escape, and the tooltip stays open. Forwarding it on a later close would press it twice.
    if (event.defaultPrevented) return;
    // Radix prevents the native event while dismissing its layer. Stop that
    // delivery and forward the Escape from its original target after the
    // tooltip unmounts so exactly one interactive ladder level handles it.
    event.stopPropagation();
    forwardEscapeTargetRef.current = redispatchEscape ? event.target : null;
    if (forceOpen && persistentForceOpen) {
      setForcedOpenState({ dismissed: true, source: forceOpen });
    }
    onEscape?.();
  };

  return (
    <TooltipRoot open={effectiveOpen} onOpenChange={handleOpenChange}>
      {asChild ? (
        <TooltipTrigger
          asChild
          className={className}
          onFocusCapture={handleFocusCapture}
          onFocus={hoverOnly ? (event) => event.preventDefault() : undefined}
        >
          {children}
        </TooltipTrigger>
      ) : (
        <TooltipTrigger
          asChild
          onFocusCapture={handleFocusCapture}
          onFocus={hoverOnly ? (event) => event.preventDefault() : undefined}
        >
          <span
            ref={wrapperRef}
            aria-label={triggerLabel}
            className={cn("inline-flex max-w-full min-w-0", className)}
            tabIndex={focusable ? 0 : undefined}
          >
            {children}
          </span>
        </TooltipTrigger>
      )}
      <TooltipContent onEscapeKeyDown={handleEscapeKeyDown}>
        {label}
      </TooltipContent>
    </TooltipRoot>
  );
};
