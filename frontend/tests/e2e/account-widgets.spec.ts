import { expect } from "@playwright/test";
import { test } from "@tests/e2e/test";

interface AccountFixture {
  readonly account_id: number;
  readonly display_label: string;
  readonly fqn: string;
}

const pageId = "custom_e2e_account_widgets";

test("read-only account widgets page independently and share one write-free detail", async ({
  page,
}) => {
  const accountsResponse = await page.request.get(
    "/api/accounts?limit=500&offset=0&sort=fqn&sort_dir=asc",
  );
  expect(accountsResponse.ok()).toBe(true);
  const { accounts } = (await accountsResponse.json()) as {
    readonly accounts: readonly AccountFixture[];
  };
  const checking = accounts.find(
    (account) => account.fqn === "bank:Chase:joint_checking",
  );
  expect(checking, "bank:Chase:joint_checking fixture").toBeDefined();
  const fixed = {
    entity_kind: "account",
    id: checking?.account_id,
    scope_kind: "leaf",
    source: "fixed",
  };
  const saved = await page.request.put(`/api/pages/${pageId}`, {
    data: {
      id: pageId,
      title: "Chase accounts",
      widgets: [
        {
          id: "summary",
          kind: "account_summary",
          scope: fixed,
          config: { read_only: true },
        },
        {
          id: "checking",
          kind: "account_register",
          scope: fixed,
          config: { read_only: true },
        },
        {
          id: "chase",
          kind: "account_register",
          scope: {
            entity_kind: "account",
            path: "bank:Chase",
            scope_kind: "group",
            source: "fixed",
          },
          config: { read_only: true },
        },
      ],
    },
  });
  expect(saved.ok(), await saved.text()).toBe(true);

  try {
    await page.goto(`/pages/${pageId}`);

    const summary = page.locator('[data-widget-id="summary"]');
    await expect(summary.getByTestId("account-header")).toContainText(
      checking?.display_label ?? "",
    );
    await expect(
      summary.getByRole("button", { name: /feature account/i }),
    ).toHaveCount(0);

    const checkingRegister = page.locator('[data-widget-id="checking"]');
    const chaseRegister = page.locator('[data-widget-id="chase"]');
    const firstRow = checkingRegister
      .getByTestId("account-register-row")
      .first();
    await firstRow.press("Shift+Tab");
    await expect(
      checkingRegister
        .getByRole("heading")
        .getByText(checking?.display_label ?? ""),
    ).toBeFocused();
    await expect(page.getByRole("tooltip")).toContainText(
      "bank:Chase:joint_checking",
    );

    await checkingRegister.getByLabel("Rows").click();
    await page.getByRole("option", { exact: true, name: "25" }).click();
    await expect(checkingRegister.getByText("Page 1 of 2")).toBeVisible();
    await expect(chaseRegister.getByText("Page 1 of 3")).toBeVisible();
    const firstText = await firstRow.innerText();
    await checkingRegister.getByRole("button", { name: "Next" }).click();
    await expect(checkingRegister.getByText("Page 2 of 2")).toBeVisible();
    await expect(firstRow).not.toHaveText(firstText, { useInnerText: true });
    await expect(page).toHaveURL(`/pages/${pageId}`);
    await expect(chaseRegister.getByText("Page 1 of 3")).toBeVisible();

    const detail = page.getByTestId("transaction-detail-panel");
    await chaseRegister.getByTestId("account-register-row").first().click();
    await expect(page).toHaveURL(/[?&]chase\.transaction=\d+(?:&|$)/);
    await expect(detail).toBeVisible();
    for (const action of ["Edit", "Duplicate", "Delete"]) {
      await expect(
        detail.getByRole("button", { name: action, exact: true }),
      ).toHaveCount(0);
    }

    await checkingRegister
      .getByTestId("account-register-row")
      .first()
      .press("Enter");
    await expect(page).toHaveURL(/[?&]checking\.transaction=\d+(?:&|$)/);
    await expect(page).not.toHaveURL(/[?&]chase\.transaction=/);
    await expect(detail).toHaveCount(1);
    await expect(detail).toBeVisible();
    for (const action of ["Edit", "Duplicate", "Delete"]) {
      await expect(
        detail.getByRole("button", { name: action, exact: true }),
      ).toHaveCount(0);
    }
  } finally {
    const deleted = await page.request.delete(`/api/pages/${pageId}`);
    expect(deleted.ok(), await deleted.text()).toBe(true);
  }
});
