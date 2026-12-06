const { test, expect } = require('@playwright/test');
const fs = require('node:fs/promises');

const projectId = '10000000-0000-4000-8000-000000000001';
const otherId = '10000000-0000-4000-8000-000000000002';
const categoryId = '20000000-0000-4000-8000-000000000001';
const childId = '20000000-0000-4000-8000-000000000002';
const longName = '高海拔长线徒步装备与备用保暖系统' + 'OutdoorEquipment'.repeat(6);
const longCategory = '多日徒步背包与宿营系统' + '超长分类名称'.repeat(4);

function fixture() {
  return {
    projects: [
      { id: projectId, name: '冬季长线徒步项目' + '很长的项目名称'.repeat(8),
        categories: [{ id: categoryId, name: longCategory, parentId: null,
          children: [{ id: childId, parentId: categoryId, name: '保暖与备用衣物', children: [] }] }],
        equipment: [
          { id: '30000000-0000-4000-8000-000000000001', categoryId, name: longName,
            notes: '防水收纳，长距离出行前检查。'.repeat(5), weight: 0.85, price: 9876543210.45 },
          { id: '30000000-0000-4000-8000-000000000002', categoryId: childId, name: '备用羽绒服',
            notes: '营地保暖', weight: 0.36, price: 1350 },
        ] },
      { id: otherId, name: '周末短途', categories: [], equipment: [] },
    ],
    library: Array.from({ length: 12 }, (_, index) => ({ id: 'library-' + index, name: '常用装备 ' + index,
      weight: 0.1 + index / 10, price: 99 + index, notes: '备用装备' })),
    selectedProjectId: projectId, expandedCategories: { [categoryId]: true },
  };
}

async function seed(page, data = fixture()) {
  await page.route('**/api/**', (route) => route.abort());
  await page.addInitScript((values) => {
    if (sessionStorage.getItem('mobile-test-seeded')) return;
    localStorage.clear();
    for (const [key, value] of Object.entries(values)) localStorage.setItem(key, JSON.stringify(value));
    sessionStorage.setItem('mobile-test-seeded', '1');
  }, data);
  await page.goto('/');
}

async function noOverflow(page, locator = page.locator('html')) {
  await expect.poll(() => locator.evaluate((el) => el.scrollWidth - el.clientWidth)).toBeLessThanOrEqual(1);
}

async function dialogFits(page, dialog = page.getByRole('dialog')) {
  await expect(dialog).toBeVisible();
  await noOverflow(page, dialog);
  const box = await dialog.boundingBox();
  const height = page.viewportSize().height;
  expect(box.y).toBeGreaterThanOrEqual(-1);
  expect(box.y + box.height).toBeLessThanOrEqual(height + 1);
}

async function openMenu(page) {
  await page.getByTitle('打开菜单', { exact: true }).click();
  await expect(page.getByRole('dialog', { name: '菜单', exact: true })).toBeVisible();
}

async function stored(page) { return page.evaluate(() => JSON.parse(localStorage.getItem('projects'))); }

async function chartSettled(page) {
  let previous;
  let unchanged = 0;
  await expect.poll(async () => {
    const paths = await page.locator('.recharts-sector').evaluateAll((els) => els.map((el) => el.getAttribute('d')).join('|'));
    unchanged = paths && paths === previous ? unchanged + 1 : 0;
    previous = paths;
    return unchanged;
  }, { intervals: [200] }).toBeGreaterThanOrEqual(3);
}

test('320px 空项目欢迎页可创建第一份清单', async ({ page }) => {
  await page.setViewportSize({ width: 320, height: 640 });
  await seed(page, { projects: [], library: [], selectedProjectId: null, expandedCategories: {} });
  await noOverflow(page);
  await expect(page.getByRole('button', { name: '导入 JSON', exact: true })).toBeVisible();
  await page.getByRole('button', { name: '创建第一个项目' }).click();
  await dialogFits(page);
  await page.getByLabel('项目名称', { exact: true }).fill('第一次徒步');
  await page.getByRole('button', { name: '创建项目', exact: true }).click();
  await expect(page.getByRole('dialog')).toBeHidden();
  expect((await stored(page))[0].name).toBe('第一次徒步');
  await noOverflow(page);
});

for (const [width, height] of [[320, 640], [360, 740], [390, 844], [430, 932], [768, 1024], [844, 390], [1024, 768], [1440, 900]]) {
  test.describe(width + 'x' + height, () => {
    test.use({ viewport: { width, height }, isMobile: width < 1024, hasTouch: width < 1024 });
    test('长内容布局和菜单无横向溢出', async ({ page }, testInfo) => {
      const errors = [];
      page.on('pageerror', (error) => errors.push(error.message));
      await seed(page);
      await expect(page.locator('.equipment-item')).toHaveCount(2);
      await noOverflow(page);
      const overflow = await page.locator('.equipment-item, .equipment-category').evaluateAll((els) =>
        els.filter((el) => el.scrollWidth > el.clientWidth + 1).map((el) => el.className));
      expect(overflow).toEqual([]);
      const actions = page.locator('.equipment-actions').first();
      const buttons = await actions.getByRole('button').all();
      const boxes = await Promise.all(buttons.map((button) => button.boundingBox()));
      expect(boxes[1].x).toBeGreaterThanOrEqual(boxes[0].x + boxes[0].width);
      if (width < 1024) {
        for (const button of await page.locator('.equipment-item button').all()) {
          const box = await button.boundingBox();
          expect(box.width).toBeGreaterThanOrEqual(44);
          expect(box.height).toBeGreaterThanOrEqual(44);
        }
      }
      await chartSettled(page);
      await page.screenshot({ path: testInfo.outputPath('page.png'), fullPage: true });
      if (width < 1024) {
        await openMenu(page);
        const menu = page.getByRole('dialog', { name: '菜单', exact: true });
        await dialogFits(page, menu);
        await menu.getByRole('button', { name: '导出 JSON', exact: true }).scrollIntoViewIfNeeded();
        await page.screenshot({ path: testInfo.outputPath('menu.png') });
        await menu.getByRole('button', { name: '关闭弹窗' }).click();
        await expect(menu).toBeHidden();
      } else {
        await expect(page.getByTitle('打开菜单', { exact: true })).toBeHidden();
        await expect(page.getByRole('button', { name: '导出 JSON', exact: true })).toBeVisible();
      }
      expect(errors).toEqual([]);
    });
  });
}

test('手机编辑、收藏、复用与 UUID 项目切换', async ({ page }) => {
  await seed(page);
  await page.locator('.mobile-toolbar h1 button').click();
  await page.getByLabel('项目名称', { exact: true }).fill('手机徒步计划');
  await page.getByLabel('项目名称', { exact: true }).press('Enter');
  await page.getByTitle('点击重命名分类', { exact: true }).first().click();
  await page.getByLabel('分类名称', { exact: true }).fill('背包与宿营');
  await page.getByLabel('分类名称', { exact: true }).press('Enter');
  expect((await stored(page))[0].name).toBe('手机徒步计划');
  expect((await stored(page))[0].categories[0].name).toBe('背包与宿营');
  for (const [title, label, value] of [
    ['点击编辑名称', '编辑装备名称', '轻量帐篷'],
    ['点击编辑备注', '编辑装备备注', '手机输入中文备注'],
    ['点击编辑重量', '编辑装备重量', '1.25'],
    ['点击编辑价格', '编辑装备价格', '2999.95'],
  ]) {
    await page.getByTitle(title, { exact: true }).first().click();
    const input = page.getByRole('textbox', { name: label }).or(page.getByRole('spinbutton', { name: label }));
    await input.fill(value);
    if (label === '编辑装备名称') {
      await input.dispatchEvent('keydown', { key: 'Enter', code: 'Enter', isComposing: true });
      await expect(input).toBeVisible();
    }
    if (label.includes('重量') || label.includes('价格')) await expect(input).toHaveAttribute('inputmode', 'decimal');
    await input.press('Enter');
  }
  expect((await stored(page))[0].equipment[0]).toMatchObject({ name: '轻量帐篷', notes: '手机输入中文备注', weight: 1.25, price: 2999.95 });
  await page.reload();
  await expect(page.getByTitle('点击编辑名称').first()).toHaveText('轻量帐篷');
  await page.getByTitle('收藏到常用装备', { exact: true }).first().click();
  await expect(page.getByTitle('已在常用装备', { exact: true }).first()).toBeVisible();
  await page.getByRole('button', { name: '添加装备', exact: true }).nth(1).click();
  await page.getByPlaceholder('搜索常用装备').fill('轻量帐篷');
  await page.getByTitle('添加到此分类', { exact: true }).click();
  await expect(page.getByTitle('已在此分类', { exact: true })).toBeDisabled();
  await page.getByRole('button', { name: '关闭弹窗' }).click();
  expect((await stored(page))[0].equipment.filter((e) => e.name === '轻量帐篷')).toHaveLength(2);
  await openMenu(page);
  await page.getByRole('combobox', { name: '切换项目' }).click();
  await noOverflow(page, page.getByRole('listbox'));
  await page.getByRole('option', { name: '周末短途', exact: true }).click();
  await expect(page.getByRole('dialog')).toBeHidden();
  await expect(page.locator('.mobile-toolbar h1')).toHaveText('周末短途');
  expect(await page.evaluate(() => JSON.parse(localStorage.getItem('selectedProjectId')))).toBe(otherId);
});

test('手机 JSON / CSV 导出、文件入口导入及分类引用重建', async ({ page }) => {
  await seed(page);
  await openMenu(page);
  let exported;
  for (const format of ['JSON', 'CSV']) {
    const downloadPromise = page.waitForEvent('download');
    await page.getByRole('button', { name: '导出 ' + format, exact: true }).click();
    const download = await downloadPromise;
    expect(download.suggestedFilename()).toMatch(new RegExp('\\.' + format.toLowerCase() + '$'));
    const content = await fs.readFile(await download.path(), 'utf8');
    if (format === 'JSON') { exported = JSON.parse(content); expect(exported.equipment).toHaveLength(2); }
    else { expect(content).toContain('"装备名称"'); expect(content).toContain('9876543210.45'); }
  }
  const chooserPromise = page.waitForEvent('filechooser');
  await page.getByRole('button', { name: '导入 JSON', exact: true }).click();
  const chooser = await chooserPromise;
  const file = { name: 'project.json', mimeType: 'application/json', buffer: Buffer.from(JSON.stringify(exported)) };
  await chooser.setFiles(file);
  await expect(page.getByRole('dialog')).toBeHidden();
  await expect.poll(async () => (await stored(page)).length).toBe(3);
  const imported = (await stored(page))[2];
  expect(imported.id).not.toBe(projectId);
  expect(imported.categories[0].id).not.toBe(categoryId);
  expect(imported.categories[0].children[0].parentId).toBe(imported.categories[0].id);
  expect(imported.equipment[0].categoryId).toBe(imported.categories[0].id);
  expect(imported.equipment[1].categoryId).toBe(imported.categories[0].children[0].id);
  await openMenu(page);
  await page.getByLabel('导入项目文件').setInputFiles(file);
  await expect.poll(async () => (await stored(page)).length).toBe(4);
  const allProjects = await stored(page);
  expect(allProjects[2].categories[0].id).not.toBe(allProjects[3].categories[0].id);
  await openMenu(page);
  await page.getByLabel('导入项目文件').setInputFiles({ name: 'invalid.json', mimeType: 'application/json', buffer: Buffer.from('{"projectName":42,"equipment":[]}') });
  await expect(page.getByText('导入失败：无效的导入文件格式', { exact: true })).toBeVisible();
  expect(await stored(page)).toHaveLength(4);
});

test('短屏登录、创建项目、装备选择与删除确认均可操作', async ({ page }, testInfo) => {
  await seed(page);
  await page.route('**/api/auth/login', (route) => route.fulfill({ status: 401, json: { error: '测试账号验证失败' } }));
  await openMenu(page);
  await page.getByRole('button', { name: '登录 / 注册' }).click();
  await expect(page.getByRole('dialog')).toHaveCount(1);
  await page.setViewportSize({ width: 390, height: 260 });
  await dialogFits(page);
  await page.getByRole('textbox', { name: '邮箱' }).fill('mobile@example.test');
  await page.getByLabel('密码', { exact: true }).fill('test-only-password');
  await page.getByRole('button', { name: '登录', exact: true }).click();
  await expect(page.getByText('测试账号验证失败', { exact: true })).toBeVisible();
  await page.screenshot({ path: testInfo.outputPath('short-login.png') });
  await page.getByRole('button', { name: '关闭弹窗' }).click();
  await openMenu(page);
  await page.getByRole('button', { name: '新建项目', exact: true }).click();
  await dialogFits(page);
  await page.getByRole('textbox', { name: '项目名称', exact: true }).fill('手机新项目');
  await page.getByRole('button', { name: '创建项目', exact: true }).click();
  await expect(page.getByRole('dialog')).toBeHidden();
  await expect.poll(async () => (await stored(page)).length).toBe(3);
  await page.getByRole('button', { name: '添加第一个分类' }).click();
  await page.getByRole('button', { name: '添加装备', exact: true }).click();
  await dialogFits(page);
  await page.getByPlaceholder('搜索常用装备').fill('常用装备 11');
  await page.getByTitle('添加到此分类', { exact: true }).click();
  await expect(page.getByTitle('已在此分类', { exact: true })).toBeDisabled();
  await page.getByRole('button', { name: '关闭弹窗' }).click();
  await expect(page.getByRole('dialog')).toBeHidden();
  await page.getByTitle('删除', { exact: true }).click();
  const alert = page.getByRole('alertdialog');
  await dialogFits(page, alert);
  await alert.getByRole('button', { name: '取消', exact: true }).click();
  await expect(page.locator('.equipment-item')).toHaveCount(1);
  await page.mouse.move(0, 0);
  await page.getByTitle('删除', { exact: true }).click();
  await page.getByRole('alertdialog').getByRole('button', { name: '删除', exact: true }).click();
  await expect(page.locator('.equipment-item')).toHaveCount(0);
});

test('可视区域随键盘缩小和偏移时弹窗保持可达', async ({ page }) => {
  await page.addInitScript(() => {
    const viewport = new EventTarget();
    Object.assign(viewport, { height: 844, offsetTop: 0, scale: 1 });
    Object.defineProperty(window, 'visualViewport', { value: viewport, configurable: true });
    window.testViewport = viewport;
  });
  await seed(page);
  await openMenu(page);
  await page.getByRole('button', { name: '登录 / 注册' }).click();
  await page.evaluate(() => {
    Object.assign(window.testViewport, { height: 300, offsetTop: 80 });
    window.testViewport.dispatchEvent(new Event('resize'));
  });
  const dialog = page.getByRole('dialog');
  await expect.poll(async () => (await dialog.boundingBox()).y).toBeGreaterThanOrEqual(80);
  const box = await dialog.boundingBox();
  expect(box.y + box.height).toBeLessThanOrEqual(380);
  await page.getByRole('button', { name: '登录', exact: true }).scrollIntoViewIfNeeded();
  const submit = await page.getByRole('button', { name: '登录', exact: true }).boundingBox();
  expect(submit.y).toBeGreaterThanOrEqual(80);
  expect(submit.y + submit.height).toBeLessThanOrEqual(380);
});
