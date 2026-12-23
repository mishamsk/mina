import { expect, type Locator } from "@playwright/test";
import { expectNoDocumentHorizontalOverflow } from "@tests/e2e/overflow";
import { test } from "@tests/e2e/test";

const top = async (locator: Locator) => {
  await expect(locator).toBeVisible();
  return (await locator.boundingBox())?.y ?? Number.NaN;
};

test("Markdown notes and a divider sit beside data widgets and stack on a phone", async ({
  page,
}) => {
  const filter = 'category:"Food:*"';
  const rawHTML = 'Raw <b>bold</b> and <script>alert("x")</script> stay text.';
  const stored = await page.request.put("/api/pages/custom_household_notes", {
    data: {
      id: "custom_household_notes",
      title: "Household notes",
      widgets: [
        {
          id: "household_plan",
          kind: "markdown",
          width: "narrow",
          config: {
            text: [
              "# Monthly plan",
              "",
              "Keep *groceries* under budget: Groceries-household-reconciliation-checklist-without-spaces.",
              "",
              `- Review [food spending](/transactions?filter=${encodeURIComponent(filter)})`,
              "- Pay the card",
              "",
              rawHTML,
              "",
              "| Store | Planned | Spent | Notes for the month |",
              "| --- | ---: | ---: | --- |",
              "| Corner market | 120.00 | 98.40 | Weekly produce and bread run |",
            ].join("\n"),
          },
        },
        { id: "balances", kind: "balances", width: "wide", config: {} },
        { id: "rule", kind: "divider", config: {} },
        {
          id: "aside",
          kind: "markdown",
          show_header: false,
          config: { text: "Reconcile the card on Fridays." },
        },
      ],
    },
  });
  expect(stored.ok(), await stored.text()).toBe(true);

  await page.setViewportSize({ width: 1440, height: 900 });
  await page.goto("/pages/custom_household_notes");
  const plan = page.getByRole("heading", { level: 2, name: "Household plan" });
  await expect(plan).toBeVisible();
  await expect(
    page.getByRole("heading", { level: 3, name: "Monthly plan" }),
  ).toBeVisible();
  await expect(page.getByText(rawHTML)).toBeVisible();
  await expect(
    page.getByRole("region", { name: "Aside" }).getByText("Reconcile the card"),
  ).toBeVisible();
  await expect(page.getByRole("heading", { name: "Aside" })).toHaveCount(0);
  await expect(
    page.locator('[data-widget-id="rule"]').getByRole("separator"),
  ).toBeVisible();
  await page.getByRole("link", { name: "food spending" }).click();
  await expect(page).toHaveURL(
    `/transactions?filter=${encodeURIComponent(filter)}`,
  );
  await expect(
    page.getByRole("heading", { level: 1, name: "Transactions" }),
  ).toBeVisible();

  await page.setViewportSize({ width: 390, height: 844 });
  await page.goBack();
  const title = page.getByRole("heading", {
    level: 1,
    name: "Household notes",
  });
  expect(await top(title)).toBeLessThan(await top(plan));
  expect(await top(plan)).toBeLessThan(
    await top(page.getByRole("heading", { level: 2, name: "Balances" })),
  );
  await expectNoDocumentHorizontalOverflow(page);
  await expect(
    page.getByRole("button", { name: "Navigation", exact: true }),
  ).toBeVisible();

  const deleted = await page.request.delete(
    "/api/pages/custom_household_notes",
  );
  expect(deleted.ok(), await deleted.text()).toBe(true);
});
