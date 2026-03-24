import { test, expect } from '@playwright/test';

test('login page loads and shows form', async ({ page }) => {
  await page.goto('/login');

  // Page title
  await expect(page).toHaveTitle('Login — Payment Service');

  // Form elements are visible
  await expect(page.locator('#id_username')).toBeVisible();
  await expect(page.locator('#id_password')).toBeVisible();
  await expect(page.locator('button[type="submit"]')).toBeVisible();
});

test('login fails with wrong credentials', async ({ page }) => {
  await page.goto('/login');

  await page.fill('#id_username', 'wronguser');
  await page.fill('#id_password', 'wrongpass');
  await page.click('button[type="submit"]');

  // Stays on login page and shows error
  await expect(page).toHaveURL(/login/);
  await expect(page.locator('.error')).toBeVisible();
  await expect(page.locator('.error')).toHaveText('Invalid username or password.');
});

test('login succeeds with valid credentials', async ({ page }) => {
  await page.goto('/login');

  await page.fill('#id_username', 'admin');
  await page.fill('#id_password', 'admin');
  await page.click('button[type="submit"]');

  // Redirected away from login page
  await expect(page).not.toHaveURL(/login/);
});
