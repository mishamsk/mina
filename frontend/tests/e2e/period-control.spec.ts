import { expect } from "@playwright/test";
import { test } from "@tests/e2e/test";

const review = {
  id: "custom_spending_review",
  title: "Spending review",
  header: { help: "Household flow and Food spend under one review window." },
  widgets: [
    {
      id: "review",
      kind: "period_control",
      area: "header",
      title: "Review window",
      config: { grain: "month", period_count: 12 },
    },
    {
      id: "household",
      kind: "flow_report",
      title: "Household flow",
      reads: { period: "review" },
      config: {},
    },
    {
      id: "food",
      kind: "flow_report",
      title: "Food spend",
      reads: { period: "review" },
      config: { include_category_path: ["Food"], economic_intent: "expense" },
    },
  ],
};

test.beforeEach(async ({ page }) => {
  const response = await page.request.put(`/api/pages/${review.id}`, {
    data: review,
  });
  expect(response.ok(), await response.text()).toBe(true);
});

test("Spending review moves both charts together until reload", async ({
  page,
}) => {
  await page.goto(`/pages/${review.id}`);
  const charts = page.getByTestId("entity-overview-chart");
  const window = page.getByRole("group", { name: "Review window" });
  await window
    .getByRole("slider", { name: "Final visible period" })
    .press("ArrowLeft");
  await expect(charts).toContainText(["11-period window", "11-period window"]);
  await window.getByRole("button", { name: "Year" }).click();
  await expect(charts).toContainText(["Yearly activity", "Yearly activity"]);
  await expect(page).toHaveURL(/\/pages\/custom_spending_review$/);

  await page.reload();
  await expect(charts).toContainText([
    /Monthly activity.*12-period window/s,
    /Monthly activity.*12-period window/s,
  ]);
});
