import { expect, type Page } from "@playwright/test";
import { test } from "@tests/e2e/test";

const putPage = async (
  page: Page,
  definition: { readonly id: string; readonly [field: string]: unknown },
) => {
  const response = await page.request.put(`/api/pages/${definition.id}`, {
    data: definition,
  });
  expect(response.ok(), await response.text()).toBe(true);
};

const deletePage = async (page: Page, id: string) => {
  const response = await page.request.delete(`/api/pages/${id}`);
  expect(response.ok(), await response.text()).toBe(true);
};

test("a stored Overview replaces Mina's default until it is deleted", async ({
  page,
}) => {
  await putPage(page, {
    id: "overview",
    title: "Overview",
    widgets: [
      {
        id: "flow",
        kind: "flow_report",
        config: { anchor_date: "2026-05-31", period_count: 6 },
      },
    ],
  });

  await page.goto("/overview");
  await expect(
    page.getByRole("heading", { name: "Household net flow" }),
  ).toBeVisible();
  await expect(page.getByText("6-period window")).toBeVisible();
  await expect(page.getByRole("heading", { name: "Balances" })).toHaveCount(0);

  await deletePage(page, "overview");
  await page.reload();
  await expect(page.getByRole("heading", { name: "Balances" })).toBeVisible();
  await expect(
    page.getByRole("heading", { name: "Recent activity" }),
  ).toBeVisible();
});

test("a custom page is linked after the reference pages and disappears when deleted", async ({
  page,
}) => {
  const filter = 'category:"Food:*"';
  await putPage(page, {
    id: "custom_e2e_review",
    title: "E2E Review",
    widgets: [
      {
        id: "flow",
        kind: "flow_report",
        width: "wide",
        config: { anchor_date: "2026-05-31" },
      },
      {
        id: "food",
        kind: "transactions",
        width: "narrow",
        config: { form: "preview", limit: 3, filter },
      },
    ],
  });

  await page.goto("/overview");
  const pagesGroup = page.getByRole("region", { name: "Pages" });
  await expect(
    page.getByRole("link", { name: /^(Templates|E2E Review|Status)$/i }),
  ).toHaveText([/Templates/i, "E2E Review", /Status/i]);
  await pagesGroup.getByRole("link", { name: "E2E Review" }).click();

  await expect(page).toHaveURL(/\/pages\/custom_e2e_review$/);
  await expect(
    page.getByRole("heading", { name: "E2E Review", level: 1 }),
  ).toBeVisible();
  await expect(page.getByTestId("transactions-preview-scope")).toHaveText(
    `Newest 3 matching ${filter}`,
  );
  await expect(page.getByTestId("overview-recent-activity-link")).toHaveCount(
    3,
  );
  await expect(page.getByRole("link", { name: "View all" })).toHaveAttribute(
    "href",
    `/transactions?${new URLSearchParams({ filter }).toString()}`,
  );

  await putPage(page, {
    id: "custom_remaining",
    title: "Remaining page",
    widgets: [{ id: "pulse", kind: "month_pulse", config: {} }],
  });
  await deletePage(page, "custom_e2e_review");
  await page.reload();
  await expect(page.getByText("This page no longer exists.")).toBeVisible();
  await expect(
    pagesGroup.getByRole("link", { name: "Remaining page" }),
  ).toBeVisible();
  await expect(
    pagesGroup.getByRole("link", { name: "E2E Review" }),
  ).toHaveCount(0);
  await page.getByRole("link", { name: "Back to Overview" }).click();
  await expect(page).toHaveURL(/\/overview$/);
});

test("a widget warns in place when its saved path no longer resolves", async ({
  page,
}) => {
  await putPage(page, {
    id: "custom_e2e_food",
    title: "E2E Food",
    widgets: [
      { id: "balances", kind: "balances", width: "wide", config: {} },
      {
        id: "food",
        kind: "transactions",
        width: "narrow",
        config: { form: "preview", limit: 3, filter: 'category:"Food:*"' },
      },
    ],
  });
  const moved = await page.request.post("/api/categories/restructure", {
    data: { from_fqn: "Food", to_fqn: "E2E Meals" },
  });
  expect(moved.ok(), await moved.text()).toBe(true);

  await page.goto("/pages/custom_e2e_food");
  const preview = page
    .getByTestId("widget-with-notices")
    .filter({ has: page.getByRole("heading", { name: "Recent activity" }) });
  const warning = preview.getByTestId("widget-notices");
  await expect(warning).toBeVisible();
  await expect(warning).toContainText(
    'category path "Food" has no active category at or under it',
  );
  await expect(page.getByRole("heading", { name: "Balances" })).toBeVisible();
  const result = preview.getByText("No transactions match this filter.");
  await expect(result).toBeVisible();
  expect((await warning.boundingBox())!.y).toBeLessThan(
    (await result.boundingBox())!.y,
  );
});
