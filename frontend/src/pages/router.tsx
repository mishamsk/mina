import {
  createBrowserRouter,
  createRoutesFromElements,
  Navigate,
  Route,
  useRouteError,
} from "react-router";

import { AppShell } from "@/features/app-shell";
import { exactPagePath, pageRoutes } from "@/models/page-routes";

import { Landing, RememberVisit } from "./landing";
import { PageScreen } from "./page-screen";
import { SettingsPage } from "./settings-page";
import { StatusPage } from "./status-page";

function RouteError(): never {
  throw useRouteError();
}

export const router = createBrowserRouter(
  createRoutesFromElements(
    <Route
      element={
        <>
          <RememberVisit />
          <AppShell />
        </>
      }
      errorElement={<RouteError />}
    >
      <Route path="/" element={<Landing />} />
      <Route element={<PageScreen />}>
        {pageRoutes.map(({ role, path }) => (
          <Route key={role} path={path} element={null} />
        ))}
        <Route path={exactPagePath} element={null} />
      </Route>
      <Route path="/status" element={<StatusPage />} />
      <Route path="/settings" element={<SettingsPage />} />
      <Route path="*" element={<Navigate to="/overview" replace />} />
    </Route>,
  ),
);
