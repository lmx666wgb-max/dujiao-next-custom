# 前台 E2E / 视觉基线

## 运行环境

默认访问 `http://127.0.0.1:8080`，只读 smoke 和截图可以直接跑。

涉及下单、支付、订单查询的写入型用例，必须使用 8081 临时环境和测试数据库，不要直接压 8080 的业务数据。

可用环境变量：

```bash
E2E_BASE_URL=http://127.0.0.1:8081
E2E_BROWSER_CHANNEL=chrome

# 登录态个人中心用例需要
E2E_USER_EMAIL=<测试账号邮箱>
E2E_USER_PASSWORD=<测试账号密码>
```

本机使用系统 Chrome，不额外下载 Playwright 浏览器。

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
  smoke.spec.ts             # Prism / classic 路由 smoke
  visual.spec.ts            # Prism / classic 关键页截图
  __screenshots__/          # 视觉基线，需要提交
  report/                   # HTML 报告，不提交
```

## 规则

- 视觉基线按项目（desktop / mobile）和测试文件自动分目录。
- 页面截图前会固定亮色主题和模板，并冻结动画，避免基线抖动。
- 新增页面或改版后，先运行 `pnpm run test:e2e:update`，人工确认截图变化，再提交基线。
- 只读 smoke 可以指向 8080；写入型测试必须指向 8081。
