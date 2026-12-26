import { expect } from "@playwright/test";
import { test } from "@tests/e2e/test";
import { createAccount, createCategory } from "@tests/e2e/transactions/support";

test("two browse tables keep independent searches and open read-only detail", async ({
  page,
}) => {
  const wallet = await createAccount(page, "Travel wallet", "owned", "USD");
  const merchant = await createAccount(page, "Station kiosk", "flow");
  const category = await createCategory(page, "Day trips", "expense");
  for (const memo of ["Seaside picnic", "Seaside ticket", "Hiking supplies"]) {
    const spend = await page.request.post("/api/transactions/spend", {
      data: {
        amount: "12.34",
        category_id: category.category_id,
        counterparty_account_id: merchant.account_id,
        currency: "USD",
        funding_account_id: wallet.account_id,
        initiated_date: "2026-05-31",
        memo,
      },
    });
    expect(spend.ok(), await spend.text()).toBe(true);
  }
  const table = (id: string) => ({
    id,
    kind: "transactions",
    controls: id + "_search",
    config: { form: "browse" },
  });
  const saved = await page.request.put("/api/pages/custom_outings", {
    data: {
      id: "custom_outings",
      title: "Outings",
      primary_widget: "all",
      widgets: [
        { id: "all_search", kind: "controls", config: {} },
        table("all"),
        { id: "wallet_search", kind: "controls", config: {} },
        {
          ...table("wallet"),
          scope: {
            source: "fixed",
            entity_kind: "account",
            scope_kind: "leaf",
            id: wallet.account_id,
          },
        },
      ],
    },
  });
  expect(saved.ok(), await saved.text()).toBe(true);

  await page.goto("/pages/custom_outings");
  const widget = (id: string) => page.locator(`[data-widget-id="${id}"]`);
  const rows = (id: string) =>
    widget(id).locator("[data-transaction-row='true']");
  const primary = rows("all");
  const second = rows("wallet");
  await expect(second).toHaveCount(3);
  await widget("all_search").getByRole("searchbox").fill("Seaside");
  await expect(primary).toHaveCount(2);
  await expect(primary).toContainText([/Seaside/, /Seaside/]);
  await expect(page).toHaveURL(/[?&]q=Seaside(?:&|$)/);
  await expect(second).toHaveCount(3);
  const address = page.url();

  await widget("wallet_search").getByRole("searchbox").fill("Hiking");
  await expect(second).toHaveCount(1);
  await expect(second).toContainText("Hiking supplies");
  await expect(primary).toHaveCount(2);
  await expect(page).toHaveURL(address);
  await second.press("Enter");
  const detail = page.getByTestId("transaction-detail-panel");
  await expect(detail).toBeVisible();
  await expect(detail).toContainText("Hiking supplies");
  await expect(
    detail.getByRole("button", { name: /^(Edit|Duplicate|Delete)/ }),
  ).toHaveCount(0);
  await page.keyboard.press("Escape");
  await expect(detail).toBeHidden();
  await expect(second).toBeFocused();

  await page.reload();
  await expect(widget("all_search").getByRole("searchbox")).toHaveValue(
    "Seaside",
  );
  await expect(primary).toHaveCount(2);
  await expect(second).toHaveCount(3);
});
