import { chromium } from "playwright";
const browser = await chromium.launch({ channel: "chrome", headless: true });
try {
  const page = await browser.newPage({
    viewport: { width: 1440, height: 900 },
  });
  page.setDefaultTimeout(5000);
  page.on("pageerror", (e) => console.error(e.message));
  await page.goto("http://127.0.0.1:18763");
  const records = await (
    await page.request.get("http://127.0.0.1:18763/api/v1/argocd/instances")
  ).json();
  if (!Array.isArray(records) || records.length)
    throw Error("仅允许在空实例列表中执行");
  const click = async (name) =>
    page.getByRole("button", { name, exact: true }).last().click();
  const code = "qa-" + Date.now();
  await page.getByText("新增实例", { exact: false }).first().click();
  const inputs = page.locator(".el-drawer input.el-input__inner");
  for (const [i, v] of [
    "验收实例",
    code,
    "演示",
    "https://example.invalid",
  ].entries())
    await inputs.nth(i).fill(v);
  await click("保存实例");
  await page.getByText(code).first().waitFor();
  const rowClick = async (name) =>
    page
      .locator("tbody tr")
      .filter({ hasText: code })
      .getByRole("button", { name, exact: true })
      .click();
  await rowClick("编辑");
  await inputs.nth(0).fill("更新实例");
  await click("保存实例");
  await page.getByText("更新实例", { exact: true }).first().waitFor();
  await rowClick("停用");
  await click("确认");
  await rowClick("启用");
  await page
    .getByRole("button", { name: "停用", exact: true })
    .first()
    .waitFor();
  await page.reload();
  await page.getByText(code).first().waitFor();
  await rowClick("删除");
  await click("确认");
  await page.getByText(code).first().waitFor({ state: "hidden" });
  console.log("UI OK");
} finally {
  await browser.close();
}
