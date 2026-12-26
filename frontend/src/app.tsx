import { AlertCircle } from "lucide-react";
import { useEffect, useState } from "react";
import { RouterProvider } from "react-router/dom";

import { apiErrorDetails, getShell } from "@/api";
import { ShellContext, type ShellView } from "@/features/app-shell";

import { ErrorBoundary } from "./components/error-boundary";
import { AppTooltipProvider } from "./components/tooltip";
import { Card, CardContent, CardHeader, CardTitle } from "./components/ui/card";
import { LoginScreen } from "./features/authentication";
import { watchSqlReports } from "./features/sql-widget";
import { router } from "./pages/router";
import { useAuthenticationView } from "./store/authentication";
import { useBootstrapView } from "./store/bootstrap";
import { setPageRoles } from "./store/page-instance";

const maxHeadingFocusAttempts = 10;

export const App = () => {
  const { errorMessage, status } = useBootstrapView();
  const authentication = useAuthenticationView();

  const ready =
    status === "ready" &&
    (authentication.phase === "authenticated" ||
      authentication.phase === "disabled");

  useEffect(() => {
    if (ready) return watchSqlReports();
  }, [ready]);

  if (status === "failed") {
    return (
      <main className="bg-background text-foreground min-h-svh px-5 py-8 sm:px-8">
        <section
          className="mx-auto w-full max-w-5xl"
          aria-labelledby="bootstrap-error-title"
        >
          <Card className="border-destructive/30 bg-destructive/5 max-w-xl">
            <CardHeader>
              <CardTitle
                id="bootstrap-error-title"
                className="text-destructive flex items-center gap-2"
              >
                <AlertCircle className="size-4" aria-hidden="true" />
                Mina
              </CardTitle>
            </CardHeader>
            <CardContent>
              <p className="text-destructive text-sm" role="alert">
                {errorMessage ?? "Browser state failed to load."}
              </p>
            </CardContent>
          </Card>
        </section>
      </main>
    );
  }

  return (
    <ErrorBoundary>
      <AppTooltipProvider>
        {authentication.phase === "unauthenticated" ? (
          <LoginScreen />
        ) : (
          <ReadyShell />
        )}
      </AppTooltipProvider>
    </ErrorBoundary>
  );
};

export const BootstrapSplash = () => (
  <main
    className="bg-background text-foreground min-h-svh px-5 py-8 sm:px-8"
    aria-busy="true"
  >
    <section
      className="mx-auto w-full max-w-5xl"
      aria-labelledby="bootstrap-title"
    >
      <Card className="max-w-xl">
        <CardHeader>
          <CardTitle id="bootstrap-title">Mina</CardTitle>
        </CardHeader>
        <CardContent>
          <p className="text-muted-foreground text-sm">
            Loading browser state...
          </p>
        </CardContent>
      </Card>
    </section>
  </main>
);

const ReadyShell = () => {
  const [attempt, setAttempt] = useState(0);
  const [view, setView] = useState<ShellView>();
  useEffect(() => {
    let active = true;
    const retry = () => {
      setView((current) => current && { ...current, pending: true });
      setAttempt((a) => a + 1);
    };
    void getShell().then((result) => {
      if (!active) return;
      setPageRoles(result.data?.page_roles.effective);
      setView({
        data: result.data,
        errorDetails: result.data ? undefined : apiErrorDetails(result.error),
        pending: false,
        retry,
      });
    });
    return () => {
      active = false;
    };
  }, [attempt]);
  const ready = !!view;
  useEffect(() => {
    if (!ready) return;
    let retryFrame: number | undefined;
    let attempts = 0;
    const focusPageHeading = () => {
      const activeElement = document.activeElement;
      if (
        activeElement instanceof HTMLElement &&
        activeElement !== document.body
      ) {
        return;
      }
      const heading = document.querySelector<HTMLElement>(
        "main h1[tabindex='-1']",
      );
      if (heading) {
        heading.focus({ preventScroll: true });
        return;
      }
      attempts += 1;
      if (attempts < maxHeadingFocusAttempts) {
        retryFrame = window.requestAnimationFrame(focusPageHeading);
      }
    };
    const frame = window.requestAnimationFrame(focusPageHeading);
    return () => {
      window.cancelAnimationFrame(frame);
      if (retryFrame !== undefined) {
        window.cancelAnimationFrame(retryFrame);
      }
    };
  }, [ready]);

  if (!view) return <BootstrapSplash />;
  return (
    <ShellContext.Provider value={view}>
      <RouterProvider router={router} />
    </ShellContext.Provider>
  );
};
