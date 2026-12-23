import { expect, test } from "../fixtures/test";
import { createAccount } from "../fixtures/accounts";
import type { APIRequestContext } from "@playwright/test";

import { app, breadcrumb, unique } from "../fixtures/app";
import { createContact } from "../fixtures/contacts";
import {
  addNextStep,
  boardOf,
  closeDeal,
  createDeal as dealIn,
  createFlow,
  dealOf,
} from "../fixtures/deals";
import { createEstimate } from "../fixtures/estimates";

const createSubject = (request: APIRequestContext) => createContact(request);

const createDeal = async (
  request: APIRequestContext,
  { deal_flow_id, amount = "50000" }: { deal_flow_id: number; amount?: string },
) => {
  const subject = await createSubject(request);
  const deal = await dealIn(request, { deal_flow_id, contact_id: subject.id, amount });
  return { deal, subject };
};

test.describe("deal flows", () => {
  test.use({
    // oxlint-disable-next-line no-empty-pattern
    storageState: async ({}, use) => {
      const { request } = await createAccount("Deal types");
      await use(await request.storageState());
      await request.dispose();
    },
  });

  test("creates a deal type with the default stages", async ({ page, request }) => {
    await createFlow(request);
    const name = unique("Prodej");
    await page.goto("/settings/deal-flows");
    await page.getByRole("button", { name: "Add deal type" }).click();
    await expect(page.getByRole("heading", { name: "New deal type" })).toBeVisible();
    await expect(page.getByLabel("Deal type name")).toHaveValue(/^Type \d+$/);
    await page.getByLabel("Deal type name").fill(name);
    await expect(page.getByLabel("Stage 1")).toHaveValue("Reached out");
    await expect(page.getByLabel("Stage 4")).toHaveValue("Closing");
    await page.getByRole("button", { name: "Add stage" }).click();
    await page.getByLabel("Stage 5").fill("Podpis");
    await page.getByRole("button", { name: "Save" }).click();

    await expect(page.getByText("The deal type was created.")).toBeVisible();
    await expect(page).toHaveURL(/\/deal-flows$/);
    await expect(page.getByRole("link", { name: new RegExp(name) })).toHaveAttribute(
      "aria-current",
      "page",
    );
    for (const [i, stage] of [
      "Reached out",
      "Proposal sent",
      "Negotiation",
      "Closing",
      "Podpis",
    ].entries()) {
      await expect(page.getByLabel(`Stage ${i + 1}`)).toHaveValue(stage);
    }
  });

  test("edits a deal type; a stage a deal sits in can't be deleted", async ({ page, request }) => {
    const flow = await createFlow(request);
    await createDeal(request, { deal_flow_id: flow.id });
    await page.goto("/settings/deal-flows");
    await page.getByRole("link", { name: flow.name }).click();

    await expect(page.getByRole("heading", { name: "Edit deal type" })).toBeVisible();
    await expect(page.getByText("Your changes will also affect 1 existing deal.")).toBeVisible();
    await expect(page.getByRole("link", { name: "new deal type" })).toBeVisible();
    await expect(page.getByRole("button", { name: "Delete stage" })).toHaveCount(2);
    await expect(
      page.getByLabel(
        "You can’t delete a stage while deals are in it. If you rename it, those deals will show the new name.",
      ),
    ).toHaveCount(1);

    await page.getByLabel("Stage 1").fill("První kontakt");
    await page.getByRole("button", { name: "Delete stage" }).last().click();
    await page.getByRole("button", { name: "Save" }).click();
    await expect(page.getByText("The deal type was saved.")).toBeVisible();
    await expect(page.getByRole("link", { name: new RegExp(flow.name) })).toHaveAttribute(
      "aria-current",
      "page",
    );
    await expect(page.getByLabel("Stage 1")).toHaveValue("První kontakt");
    await expect(page.getByLabel("Stage 2")).toHaveValue("Nabídka poslána");
    await expect(page.getByLabel("Stage 3")).toHaveCount(0);
  });

  test("refuses to delete a stage a deal sits in", async ({ request }) => {
    const flow = await createFlow(request);
    await createDeal(request, { deal_flow_id: flow.id });
    const res = await app(request).send("PUT", `/settings/deal-flows/${flow.id}`, {
      name: flow.name,
      stages: flow.stages.slice(1),
    });
    expect(res.status).toBe(409);
    expect(res.text).toContain("DEAL_STAGE_IN_USE");
  });
});

test.describe("deals", () => {
  test("creates a deal from the form; it starts in the first stage", async ({ page, request }) => {
    const flow = await createFlow(request);
    const subject = await createSubject(request);
    const name = unique("Nový web");
    await page.goto(`/deals/create?deal_flow_id=${flow.id}`);

    await page.getByRole("combobox", { name: "Client" }).fill(subject.name);
    await page.getByRole("option", { name: new RegExp(subject.name) }).click();
    await page.getByRole("textbox", { name: /^Name\s*\*?$/ }).fill(name);
    await page.getByLabel("Approximate value").fill("120000");
    await page.getByLabel("Opening note").fill("Poptávka přes web");
    await page.getByRole("button", { name: "Create deal" }).click();

    await expect(page.getByRole("heading", { level: 1, name })).toBeVisible();
    await expect(page.locator("[aria-current=step]")).toContainText("Oslovení");
    await expect(page.getByText("Stage changed to Oslovení")).toBeVisible();
    await expect(page.getByText("Poptávka přes web")).toBeVisible();
  });

  test("shows the deal on the board with the column total", async ({ page, request }) => {
    const flow = await createFlow(request);
    const { deal } = await createDeal(request, { deal_flow_id: flow.id, amount: "50000" });
    await page.goto(`/deal-board?deal_flow_id=${flow.id}`);

    const column = page.getByRole("region", { name: "Oslovení" });
    await expect(column.getByRole("link", { name: deal.name })).toBeVisible();
    await expect(column).toContainText("Stage: Oslovení (1)");
    await expect(column).toContainText("CZK 50,000.00");
    await expect(page.getByRole("region", { name: "Vyjednávání" })).toContainText("No deals");
  });

  test("moves a deal from the phone board without dragging", async ({ page, request }) => {
    const flow = await createFlow(request);
    const { deal } = await createDeal(request, { deal_flow_id: flow.id });
    await page.setViewportSize({ width: 390, height: 800 });
    await page.goto(`/deal-board?deal_flow_id=${flow.id}`);
    const source = page.getByRole("region", { name: "Oslovení" });
    const target = page.getByRole("region", { name: "Vyjednávání" });
    await expect(source.getByRole("button", { name: `Move deal ${deal.name}` })).toBeVisible();
    await source.getByRole("button", { name: `Move deal ${deal.name}` }).click();
    await page.getByRole("menuitem", { name: "Vyjednávání" }).click();
    await expect(target.getByRole("link", { name: deal.name })).toBeVisible();
    await expect(source).toContainText("No deals");
    await expect(target).toContainText("CZK 50,000.00");
    await page.reload();
    await expect(target.getByRole("link", { name: deal.name })).toBeVisible();
  });

  test("moves through stages, wins and reopens", async ({ page, request }) => {
    const flow = await createFlow(request);
    const { deal } = await createDeal(request, { deal_flow_id: flow.id });
    await page.goto(`/deals/${deal.id}`);

    await page.getByRole("button", { name: /Vyjednávání/ }).click();
    await expect(page.locator("[aria-current=step]")).toContainText("Vyjednávání");
    await expect(page.getByText("Stage changed to Vyjednávání")).toBeVisible();

    await page.getByRole("button", { name: "Won" }).click();
    await expect(page.getByText("Closed as won")).toBeVisible();
    await expect(page.getByRole("button", { name: "Reopen" })).toBeVisible();
    await expect(page.getByRole("link", { name: "Edit" })).toHaveCount(0);
    await expect(page.getByRole("link", { name: "New estimate" })).toHaveCount(0);
    await expect(page.getByRole("button", { name: "Lost" })).toHaveCount(0);
    await expect(page.locator("[aria-current=step]")).toContainText("Vyjednávání");

    await page.goto("/deals?status=won");
    await expect(breadcrumb(page)).toHaveText(/Deals.*Won/);
    const row = page
      .getByRole("listitem")
      .filter({ has: page.getByRole("link", { name: deal.name }) });
    await expect(row).toContainText("CZK 50,000.00");
    const board = await boardOf(request, flow.id);
    expect(board.columns.flatMap((c) => c.deals.map((d) => d.id))).not.toContain(deal.id);

    await page.goto(`/deals/${deal.id}`);
    await page.getByRole("button", { name: "Reopen" }).click();
    await expect(page.getByText("Reopened")).toBeVisible();
    await expect(page.getByRole("button", { name: "Lost" })).toBeVisible();
  });

  test("plans a next step, lists it and marks it done", async ({ page, request }) => {
    const flow = await createFlow(request);
    const { deal } = await createDeal(request, { deal_flow_id: flow.id });
    const step = unique("Zavolat");
    await page.goto(`/deals/${deal.id}`);

    const { owner_name: ownerName } = await dealOf(request, deal.id);
    await expect(
      page.getByText("What’s next?", {
        exact: false,
      }),
    ).toBeVisible();
    await expect(page.getByLabel("User")).toHaveValue(/.+/);
    await page.getByRole("textbox", { name: "Next step" }).fill(step);
    await page.getByRole("button", { name: "Save" }).click();
    await expect(page.getByText("Due by Today")).toBeVisible();
    await expect(page.getByText(`${ownerName}: ${step}`)).toBeVisible();
    await expect(page.getByRole("textbox", { name: "Next step" })).toHaveCount(0);

    await page.getByRole("button", { name: "Edit next step" }).click();
    await page.getByRole("textbox", { name: "Next step" }).fill(`${step} znovu`);
    await page.getByRole("button", { name: "Save" }).click();
    await expect(page.getByText(`${ownerName}: ${step} znovu`)).toBeVisible();

    await page.goto("/deal-next-steps");
    await expect(page.getByText(`${step} znovu`)).toBeVisible();
    await expect(page.getByRole("link", { name: `Deal: ${deal.name}` })).toBeVisible();

    await page.goto(`/deals/${deal.id}`);
    await page.getByRole("button", { name: "Mark as done" }).click();
    await expect(page.getByText(`Step completed: ${step} znovu`)).toBeVisible();
    await expect(page.getByRole("textbox", { name: "Next step" })).toBeVisible();
    await expect(page.getByText("What’s next?", { exact: false })).toHaveCount(0);
    await expect(page.getByRole("button", { name: "Mark as incomplete" })).toBeEnabled();
  });

  test("deletes a next step after confirming", async ({ page, request }) => {
    const flow = await createFlow(request);
    const { deal } = await createDeal(request, { deal_flow_id: flow.id });
    await addNextStep(request, deal.id, { name: "Poslat nabídku" });
    await page.goto(`/deals/${deal.id}`);
    await page.getByRole("button", { name: "Delete next step" }).click();
    await expect(page.getByText("Delete this step?")).toBeVisible();
    await page.getByRole("alertdialog").getByRole("button", { name: "Delete next step" }).click();
    await expect(page.getByText("Poslat nabídku")).toHaveCount(0);
    await expect(page.getByRole("textbox", { name: "Next step" })).toBeVisible();
  });

  test("adds, edits and deletes a note", async ({ page, request }) => {
    const flow = await createFlow(request);
    const { deal } = await createDeal(request, { deal_flow_id: flow.id });
    await page.goto(`/deals/${deal.id}`);

    const history = page.getByRole("region", { name: "History" });
    await history.getByRole("button", { name: "New note" }).click();
    await history.getByLabel("Note text").fill("Klient chce slevu");
    await history.getByRole("button", { name: "Save" }).click();
    await expect(history.getByLabel("Note text")).toHaveCount(0);
    await expect(history.getByText("Klient chce slevu")).toBeVisible();

    await history.getByRole("button", { name: "Edit note" }).click();
    await history.getByLabel("Note text").fill("Klient chce slevu 5 %");
    await history.getByRole("button", { name: "Save" }).click();
    await expect(history.getByLabel("Note text")).toHaveCount(0);
    await expect(history.getByText("Klient chce slevu 5 %")).toBeVisible();

    await page.getByRole("button", { name: "Delete note" }).click();
    await expect(page.getByText("Delete this note?")).toBeVisible();
    await page.getByRole("alertdialog").getByRole("button", { name: "Delete" }).click();
    await expect(page.getByText("Klient chce slevu 5 %")).toHaveCount(0);
  });

  test("duplicates a deal through the prefilled form", async ({ page, request }) => {
    const flow = await createFlow(request);
    const { deal } = await createDeal(request, { deal_flow_id: flow.id });
    await page.goto(`/deals/${deal.id}`);
    await page.getByRole("button", { name: "More deal actions…" }).click();
    await page.getByRole("menuitem", { name: "Duplicate" }).click();

    await expect(page.getByRole("heading", { name: "New deal" })).toBeVisible();
    await expect(page.getByRole("textbox", { name: /^Name\s*\*?$/ })).toHaveValue(deal.name);
    await page.getByRole("button", { name: "Create deal" }).click();
    await expect(page).not.toHaveURL(new RegExp(`/deals/${deal.id}$`));
    await expect(page.getByRole("heading", { level: 1, name: deal.name })).toBeVisible();
  });

  test("links a new estimate to the deal", async ({ page, request }) => {
    const flow = await createFlow(request);
    const { deal } = await createDeal(request, { deal_flow_id: flow.id });
    await page.goto(`/deals/${deal.id}`);
    await expect(page.getByRole("link", { name: "New estimate" })).toHaveAttribute(
      "href",
      `/estimates/create?deal_id=${deal.id}`,
    );
  });

  test("lists the deal's estimates on the deal", async ({ page, request }) => {
    const flow = await createFlow(request);
    const { deal, subject } = await createDeal(request, { deal_flow_id: flow.id });
    const estimate = await createEstimate(request, {
      contact_id: subject.id,
      deal_id: deal.id,
      name: "Návrh",
      price: "5000",
    });
    await page.goto(`/deals/${deal.id}`);
    await expect(page.getByRole("link", { name: estimate.number! })).toBeVisible();
  });

  test("lists the deal on its contact, which can't be deleted then", async ({ page, request }) => {
    const flow = await createFlow(request);
    const { deal, subject } = await createDeal(request, { deal_flow_id: flow.id });
    await page.goto(`/contacts/${subject.id}`);
    await expect(page.getByRole("heading", { name: "Deals" })).toBeVisible();
    await expect(page.getByRole("link", { name: deal.name })).toBeVisible();

    const res = await app(request).send("DELETE", `/contacts/${subject.id}`);
    expect(res.status).toBe(409);
  });

  test("shows a foreign-currency deal converted on the board and in the header", async ({
    page,
    request,
  }) => {
    const flow = await createFlow(request);
    const subject = await createSubject(request);
    const deal = await dealIn(request, {
      contact_id: subject.id,
      deal_flow_id: flow.id,
      name: unique("Export"),
      amount: "1000",
      currency: "EUR",
      exchange_rate: "25",
    });
    await page.goto(`/deal-board?deal_flow_id=${flow.id}`);
    await expect(breadcrumb(page)).toHaveText(/Deals.*Active/);
    await expect(page.getByRole("region", { name: "Oslovení" })).toContainText(
      "Total value: CZK 25,000.00",
    );
    await expect(page.getByRole("region", { name: "Vyjednávání" })).toContainText(
      "Stage: Vyjednávání",
    );
    await expect(page.getByRole("region", { name: "Vyjednávání" })).not.toContainText("(0)");

    await page.goto(`/deals/${deal.id}`);
    await page.getByText("€1,000.00").first().hover();
    await expect(page.getByText("CZK 25,000.00")).toBeVisible();
  });

  test("lists lost deals with their stage", async ({ page, request }) => {
    const flow = await createFlow(request);
    const { deal } = await createDeal(request, { deal_flow_id: flow.id });
    await closeDeal(request, deal.id, "lost");
    await page.goto("/deals?status=lost");
    await expect(breadcrumb(page)).toHaveText(/Deals.*Lost/);
    const row = page
      .getByRole("listitem")
      .filter({ has: page.getByRole("link", { name: deal.name }) });
    await expect(row).toContainText("Oslovení");
    await expect(page.getByRole("link", { name: "Estimates" })).toHaveAttribute(
      "href",
      "/estimates",
    );
  });

  test("deletes a deal", async ({ page, request }) => {
    const flow = await createFlow(request);
    const { deal } = await createDeal(request, { deal_flow_id: flow.id });
    await page.goto(`/deals/${deal.id}`);
    await page.getByRole("button", { name: "More deal actions…" }).click();
    await page.getByRole("menuitem", { name: "Delete" }).click();
    await page.getByRole("alertdialog").getByRole("button", { name: "Delete" }).click();
    await expect(page).toHaveURL(/\/deal-board(\?.*)?$/);
  });
});
