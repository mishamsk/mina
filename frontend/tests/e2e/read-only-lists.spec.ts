import { expect } from "@playwright/test";
import { test } from "@tests/e2e/test";
import { createSearchSpend } from "@tests/e2e/transactions/support";

import type { PageRecord } from "@/api";

test("trip tags beside Transactions keep independent searches and open their pages", async ({
  page,
}) => {
  for (const fqn of [
    "Trip:Beach",
    "Trip:Camping",
    "Trip:Archive",
    "Equipment",
  ]) {
    const tag = await page.request.post("/api/tags", {
      data: { fqn, is_hidden: fqn === "Trip:Archive" },
    });
    expect(tag.ok(), await tag.text()).toBe(true);
  }
  await createSearchSpend(page, "Beach guide");
  await createSearchSpend(page, "Camping guide");

  const original = await page.request.get("/api/pages/transactions");
  expect(original.ok(), await original.text()).toBe(true);
  const { definition } = (await original.json()) as PageRecord;
  const saved = await page.request.put("/api/pages/transactions", {
    data: {
      ...definition,
      widgets: [
        ...definition.widgets,
        { id: "trip_search", kind: "controls", config: {} },
        {
          id: "trips",
          kind: "tag_list",
          controls: "trip_search",
          config: { read_only: true, q: "Trip" },
        },
        { id: "all_search", kind: "controls", config: {} },
        {
          id: "all",
          kind: "tag_list",
          controls: "all_search",
          config: { read_only: true, include_hidden: true },
        },
      ],
    },
  });
  expect(saved.ok(), await saved.text()).toBe(true);

  await page.goto("/transactions");
  const widget = (id: string) => page.locator(`[data-widget-id="${id}"]`);
  const trips = widget("trips");
  const all = widget("all");
  const search = widget("trip_search").getByRole("searchbox");
  const beach = trips.getByRole("link", { name: "Trip:Beach" });
  const camping = trips.getByRole("link", { name: "Trip:Camping" });
  const hidden = all
    .getByLabel("Open tag Trip:Archive")
    .getByLabel("Hidden item");
  // Titles and memos come with the rows; category labels can arrive later.
  const descriptions = widget("list").getByTestId(
    "transaction-description-text",
  );

  await expect(descriptions.first()).toBeVisible();
  const transactions = await descriptions.allTextContents();
  await expect(beach).toBeVisible();
  await expect(camping).toBeVisible();
  await expect(trips.getByRole("link", { name: "Trip:Archive" })).toHaveCount(
    0,
  );
  await expect(trips.getByRole("link", { name: "Equipment" })).toHaveCount(0);
  await expect(hidden).toBeVisible();
  await expect(all.getByRole("link", { name: "Equipment" })).toBeVisible();
  await expect(trips.getByRole("button")).toHaveCount(0);
  await expect(all.getByRole("button")).toHaveCount(0);

  await search.fill("Trip:Beach");
  await expect(camping).toHaveCount(0);
  await expect(beach).toBeVisible();
  await expect(all.getByRole("link", { name: "Trip:Camping" })).toBeVisible();
  await expect(hidden).toBeVisible();
  await expect(descriptions).toHaveText(transactions);
  await expect(page).toHaveURL("/transactions");

  await page.reload();
  await expect(search).toHaveValue("Trip");
  await expect(camping).toBeVisible();
  await beach.click();
  await expect(page).toHaveURL(/\/tags\/\d+$/);
  await expect(page.getByRole("heading", { level: 1 })).toContainText(
    "Trip:Beach",
  );
});
