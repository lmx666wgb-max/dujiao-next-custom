# 前台 E2E / 视觉基线

## 运行环境

默认访问 `http://127.0.0.1:8080`。阶段 2 起，按项目要求直接在 8080 主项目上做前台检测；登录态用例只使用专用测试账号，不碰真实用户。

涉及下单、支付的写入型用例仍要评估数据影响；当前到货提醒用例会在测试账号下订阅/取消订阅售罄商品，测试结束会恢复未订阅状态。

可用环境变量：

```bash
E2E_BASE_URL=http://127.0.0.1:8080
E2E_BROWSER_CHANNEL=chrome

# 登录态用例需要；setup 项目只登录一次，后续用例复用 storageState
E2E_USER_EMAIL=<测试账号邮箱>
E2E_USER_PASSWORD=<测试账号密码>
```

本机使用系统 Chrome，不额外下载 Playwright 浏览器。

## 登录态复用

`auth.setup.ts` 先登录一次，把会话写入 `tests/e2e/.auth/user.json`；`auth.spec.ts`、`arrival-reminder.spec.ts` 通过 `test.use({ storageState })` 复用，避免每次用例都打登录接口触发限流。`.auth/` 已加入 `.gitignore`，不会提交 token。

## 命令

```bash
cd frontend/user

# 单元测试（原有）
pnpm run test

# 路由 smoke + 视觉回归
pnpm run test:e2e

# 第一次生成/更新视觉基线
pnpm run test:e2e:update

# 查看 HTML 报告
pnpm run test:e2e:report
```

## 目录

```text
tests/e2e/
  auth.setup.ts             # 登录一次，保存 storageState
  auth-state.ts             # storageState 路径
  smoke.spec.ts             # Prism / classic 路由 smoke
  visual.spec.ts            # Prism / classic 关键页截图
  auth.spec.ts              # 登录态个人中心面板
  arrival-reminder.spec.ts   # 登录态到货提醒开关
  fly-to-cart.spec.ts       # Prism 手机端飞入购物车
  __screenshots__/          # 视觉基线，需要提交
  .auth/                    # 登录 token，不提交
  report/                   # HTML 报告，不提交
```

## 规则

- 视觉基线按项目（desktop / mobile）和测试文件自动分目录。
- 页面截图前会固定亮色主题和模板，并冻结动画，避免基线抖动。
- 新增页面或改版后，先运行 `pnpm run test:e2e:update`，人工确认截图变化，再提交基线。
- 登录态用例统一复用 `auth.setup.ts` 的 storageState；不要在多个 spec 里重复登录，登录限流是 5 次/5 分钟、封禁 15 分钟。
- 只读 smoke 和登录态用例可以指向 8080；涉及真实下单/支付的写入型用例仍要先确认数据影响。
