# SecondEvolution 会员官网 v18.4 · 生产前端与接口

这是第十八版（v18.4）交接开发包的生产实现：保留 v18.4 的七项常显导航（全维神经传感膜、全维神经生命舱、NeuraSilk、合作伙伴、前沿研究、神经图谱标定、我的）、两处圆形预览与舱体外观/舱内拖动对照、72 篇前沿研究阅读器、七步标定预约函与线下定价；接入同仓库 `server/` 的 Go + SQLite 服务。登录仍为 Google OAuth 2 + WebAuthn 通行密钥，所有受保护文案、72 篇论文、伙伴与图片均由服务端登录后提供。认证按 `AUTH.md` 对接 Google OAuth 2 + WebAuthn 通行密钥；`SE_GOOGLE_CLIENT_ID` / `SE_GOOGLE_CLIENT_SECRET` 与 `SE_WEBAUTHN_RP_ID` 在服务端配置。生产构建中**没有任何受保护内容、演示登录、模拟转账分支、示例档案或新闻夹具**；注册通过 Google 或通行密钥完成，服务端校验 ID Token / WebAuthn 签名后建立独立会员编号，不自动合并账户。

- `src/Public.jsx`：React 导航（品牌 PNG 标识 + 第二次进化 / SecondEvolution 字标）、品牌理念。
- `src/Members.jsx`：v14 产品长卷（NeuraSilk 720+、贴身层三项切换、舱内视图、三种舱口与价格明细）、会员档案与规划舱站；文案、价格、图片均来自服务端。
- `src/Calibration.jsx` + `src/Contact.jsx`：五步标定（5 组检查范围、预约资料、定金核对与银行转账、到访偏好 9 家意向医院与月份）。写入 `/api/v1/me/calibration/contact`、`/orders`、`/orders/{id}/transfer`、`/me/calibration/{id}/preferences`。
- `src/Editorial.jsx`：合作伙伴（6 家机构）、新闻（7 则）/ 论文（6 篇，DOI），图片经 `/api/v1/media/{id}` 鉴权加载。
- `src/main.js`：默认英文面向国际发布（`html lang="en"`、`en=true`），可通过页面语言按钮切换中文并记住选择；`?lang=zh-CN` 可强制中文，`?lang=en` 可强制英文。浏览器语言不触发自动翻译，页签标题始终为 `SecondEvolution · 第二次进化`。
- 后端 `../server`：`api.go`（会话、注册登录、内容、订单、会面、邀请、预约、活动）、`deposit.go`（定金、神经图谱标定、医院名单、员工核款与跟进）、`content.go` + `content.json`（内嵌会员内容）、`hospitals.json`（9 家意向医院）、`media.go`（内嵌受保护图片）。

## 本地开发

需要 Node.js 22.12+ 或 24。

```sh
npm ci
npm run build        # 输出 dist/，部署到站点根目录
npm run dev          # 开发服务器，/api 代理到 http://127.0.0.1:8099
```

先启动后端，再开前端：

```sh
SE_ADDR=127.0.0.1:8099 SE_DIST=$PWD/dist SE_DB=/tmp/se.db \
SE_SITE_URL=http://localhost:8099 SE_WEBAUTHN_RP_ID=localhost \
SE_SESSION_SECRET=dev-secret SE_STAFF_TOKEN=dev-staff-token go run ./server
```

`SE_SITE_URL` 为正式 HTTPS 地址时，后端在设置了 `SE_MAIL_DEV_OUT` 时拒绝启动；缺少员工令牌时记录告警并以受限模式启动（员工核款不可用）。

## 账号与注册（v14 AUTH.md 约定）

- 注册 / 登录只支持两种方式：**Google OAuth 2** 与 **WebAuthn 通行密钥（Passkey）**；不再有称呼 + 联系方式注册或登录。
- Google：`POST /api/v1/auth/google/start` 生成单次 state / nonce / PKCE S256，浏览器跳转 `accounts.google.com`；`GET /api/v1/auth/google/callback` 在服务端换取 token、按 Google JWKS 校验 ID Token 的 RS256 签名、`iss`、`aud`、`exp`、`nonce`，再按 `provider=google + sub` 绑定会员。未配置 `SE_GOOGLE_CLIENT_ID` / `SE_GOOGLE_CLIENT_SECRET` 时返回 503，弹窗提示暂时无法连接。
- 通行密钥：`register/begin|finish` 创建可发现凭据（`residentKey: required`、`userVerification: required`）并注册会员；`login/begin|finish` 使用可发现登录，服务端校验 challenge / origin / RP ID / 签名 / UV。用户句柄为 16 字节二进制（会员 ID 的十六进制解码），新会员 ID 随机生成，与显示名称、邮箱无关。
- 账户归属：已有 Google `sub` 或通行密钥凭据只登录原会员，不自动合并两种身份；同一浏览器内已登录再注册新通行密钥会绑定到当前会员（需先退出才能创建全新会员）。
- `GET /api/v1/me` 只向本人显示掩码后的联系方式（`contact` 为掩码；`visitContact` 为本人填写的预约资料）；完整资料不返回给任何其他成员接口。`id` 为 32 位大写十六进制展示编号（会员编号 `memberNo` 为 32 位大写十六进制）。
- 会话 Cookie 为 `se_session`（HttpOnly、SameSite=Lax、HTTPS 下 Secure），认证完成时轮换，退出时注销。
- WebAuthn RP ID 生产通过 `SE_WEBAUTHN_RP_ID=secondevolution.cn` 设置（systemd drop-in `/etc/systemd/system/se.service.d/domain.conf`）；本地开发用 `SE_WEBAUTHN_RP_ID=localhost` 并在 `http://localhost:<port>` 访问（127.0.0.1 不是合法 RP ID）。

## 可见范围（v11）

| 最低权限 | 站内路径 | 范围 |
| --- | --- | --- |
| 游客 | `#home` | 仅品牌理念、语言、登录与注册 |
| 注册会员 | `#neurasilk`、`#capsule`、`#calibration`（兼容 `#commission`） | 产品文案与图像、生命舱、标定项目、定金与转账 |
| 注册会员 | `#deposit` | 定金明细与银行转账（首次直达会先展示标定项目） |
| 注册会员 | `#journal`、`#papers`、`#partners`（兼容 `#press`、`#research`） | 新闻与论文、合作伙伴 |
| 注册会员 | `#private`（兼容 `#members`、`#circle`、`#atlas`） | 会员凭证与个人资料 |
| 注册会员 | `#membrane`、`#capsule`、`#neurasilk`、`#partners`、`#journal`、`#commission`（含 `#contact`/`#atelier`/`#visit`/`#review`/`#letter`/`#terms`） | 产品、材料、合作伙伴、72 篇前沿研究、七步标定预约函与线下定价 |


游客访问任何非首页 hash 时回到 `#home` 并弹出登录窗；注册会员访问 `#visit` / `#circle` / `#atlas` 回到 `#baseline` / `#private` 并提示所需资格。旧书签 `#commission`、`#calibration` 指向标定段落，`#assessment` 指向 `#visit`。

## 定金与神经图谱标定

- 整套参考定价由服务端固定为 **US$1,000,000**（线下签约与付款，预约无需支付费用；v18.4 不含前期定金与线上转账）。人民币与比特币金额由服务端按实时汇率换算：`GET /api/v1/rates` 返回 `priceUSD / priceCNY / priceBTC / usdCny / btcUsd / updatedAt / stale`，`/api/v1/content` 的 `product` 同样携带这些字段。汇率来源为公开接口（USD/CNY：open.er-api.com、frankfurter.dev；BTC/USD：Coinbase、Kraken、Bitstamp、CoinGecko、Binance），缓存 60 秒，全部失败时保留上次汇率并标记 `stale`。
- `POST /api/v1/orders` 需 `Idempotency-Key`（8–128 字符），返回 `{order, deposit, bank, me}`。同一会员存在待付 / 已确认订单时复用原订单（不同幂等键不会重复建单）；已取消后可按幂等键重新下单。
- `POST /api/v1/orders/{id}/transfer` 记录会员“已转账”通知，**不会升级会员**；`GET /api/v1/orders` 返回本人订单与定金状态。
- 员工通过 `X-Staff-Token` 使用 `/api/v1/staff/deposits` 查看待核款定金；`POST /api/v1/staff/confirm/{invoice}` 接收 `{verified: true, amountCNY, ref}`。金额必须与定金一致（否则 `amount_mismatch` 400）；核验通过在同一事务内：定金 `paid` → 订单 `confirmed` → 会员升级 `bespoke` 且保留会员编号并记录舱口 → 创建唯一一条神经图谱标定服务记录（`awaitingContact`）→ 写入审计事件。重复确认幂等，不重复授予。
- `GET /api/v1/me/calibration`（定制会员）返回 `{id, status:"awaitingContact", preferences:{place, month}, version, ...}`；`PATCH /api/v1/me/calibration/{id}/preferences` 接收 `{place, month, version}`，`place` 为 `hospitals.json` 中的医院 ID 或空，`month` 为 `YYYY-MM`（当月及未来 6 个月）或 `any`；版本不符返回 409 `version_conflict`。清除偏好只更新这两个字段，不影响服务、定金或会员等级；不接收健康资料。
- `GET /api/v1/calibration/hospitals`（登录会员）返回 9 家意向医院；链接在启动时校验 HTTPS 与域名白名单。
- 员工 `/api/v1/staff/calibrations` 查看服务记录与待联系任务；`POST /api/v1/staff/calibrations/{id}/followup` 接收 `{followup: pending|assigned|done, note}`。

## 接口（`/api/v1`）

所有写操作需要 `X-SE-Request: web`（跨站表单因此无法触发）；受保护响应带 `Cache-Control: private, no-store`。

| 方法与路径 | 权限 | 说明 |
| --- | --- | --- |
| `POST /auth/google/start` | 公开 | 生成 state/nonce/PKCE S256 并返回 Google 授权地址 |
| `GET /auth/google/callback` | Google 回调 | 单次 state/code、校验 ID Token 签名/签发人/受众/期限/nonce，设置会话后跳转站内 |
| `POST /auth/passkey/register/begin` / `finish` | 公开 / 已验证 | 创建可发现通行密钥并注册会员（完成签名验证前不激活） |
| `POST /auth/passkey/login/begin` / `finish` | 公开 | 可发现登录，校验 challenge/origin/RP ID/签名/UV |
| `POST /auth/logout` | 本人 | 撤销会话、清除受限内容 |
| `GET /me` | 本人 | displayName、memberNo、掩码 contact、visitContact、tier、profile、canopy、calibration、capabilities、bank |
| `GET/PUT /me/calibration/contact` | 本人 | 预约联系资料（服务端校验，不含三问回答，不写日志） |
| `GET/PATCH /me/visibility` | 本人 | 名片可见范围（0/1/2）、署名、城市 / 领域展示开关等；不改变 tier |
| `GET /content` | 会员 | 产品文案/图片地址、标定 5 组项目、合作伙伴、7 则新闻、6 篇论文 |
| `GET /media/{id}` | 会员 | 内嵌 WebP 图片；游客 401 |
| `GET /partners/{id}/stories` | 会员 | 机构相关报道 |
| `GET /calibration/hospitals` | 会员 | 9 家意向医院及其公开官网链接 |
| `GET /me/calibration`、`GET /me/calibration/{id}` | 定制会员 | 本人标定服务记录 |
| `PATCH /me/calibration/{id}/preferences` | 定制会员 | 可选的意向医院与月份（带版本） |
| `POST /orders`、`GET /orders`、`GET/PATCH/DELETE /orders/{id}` | 会员 / 本人 | 服务端定价、幂等建单、待付改舱口、取消 |
| `POST /orders/{id}/transfer` | 本人 | 通知已转账（等待财务核验） |
| `POST /commissions` | 会员 | 顾问会面意向；不改变会员权益 |
| `GET /members`、`GET/POST/DELETE /invitations` | 定制会员 | 可见会员白名单字段与邀请 |
| `GET /destinations`、`GET /slots`、`GET/POST/PATCH/DELETE /reservations` | 定制会员 | 场地、时区、时段；唯一约束防重复占用 |
| `GET /events`、`POST /rsvps/{eventId}` | 定制会员 | 私人活动与出席确认 |
| `GET /staff/orders`、`GET /staff/commissions`、`GET /staff/deposits`、`GET /staff/calibrations` | 员工 | `X-Staff-Token` |
| `POST /staff/confirm/{invoice}` | 员工 | 核验定金到账并在同一事务升级 + 建立标定记录；重复幂等 |
| `POST /staff/calibrations/{id}/followup` | 员工 | 更新团队跟进状态 |

## 后端环境变量

| 变量 | 说明 |
| --- | --- |
| `SE_ADDR`、`SE_DIST`、`SE_DB` | 监听地址、静态目录、SQLite 文件 |
| `SE_SITE_URL` | 站点正式地址；HTTPS 非本地时启用生产保护并让会话 Cookie 带 Secure |
| `SE_SESSION_SECRET` | 会话令牌哈希密钥；必须固定设置 |
| `SE_GOOGLE_CLIENT_ID`、`SE_GOOGLE_CLIENT_SECRET` | Google OAuth 2 客户端（Web 应用类型）；回调地址 `https://secondevolution.cn/api/v1/auth/google/callback`（如迁移前已建 Google 客户端，请把旧 `https://aipple.ai/api/v1/auth/google/callback` 一并保留在授权 URI 中，301 跳转与 OAuth 回调不兼容）。未设置时 Google 登录返回 503，通行密钥不受影响 |
| `SE_WEBAUTHN_RP_ID` | 通行密钥 RP ID，生产 `secondevolution.cn`，本地 `localhost` |
| `SE_STAFF_TOKEN` | 员工令牌；未设置时员工路由 403 |
| `SE_BANK_BENEFICIARY`、`SE_BANK_NAME`、`SE_BANK_ACCOUNT`、`SE_BANK_SWIFT`、`SE_BANK_NOTE` | 定金收款账户信息（可选）；`SE_BANK_BENEFICIARY` 与 `SE_BANK_ACCOUNT` 均设置后才在定金页显示，否则提示向顾问获取 |
| `SE_MAIL_DEV_OUT` | 仅本地开发保留的旧变量；生产 HTTPS 设置为非本地时拒绝启动 |

## 生产部署

1. 构建前端 `npm ci && npm run build`，把 `dist/` 传到 `/opt/se/dist`（保留旧目录备份）。
2. 把 `server/`（含 `content.json`、`hospitals.json`、`media/`、`internal/`）传到 `/opt/se/src`，在服务器上 `GOPROXY=https://goproxy.cn,direct go build -o /opt/se/se-server-new .`，确认 `file` 为 ELF。
3. 在 systemd 中配置上述环境变量（`SE_SITE_URL=https://secondevolution.cn`、`SE_WEBAUTHN_RP_ID=secondevolution.cn`、固定 `SE_SESSION_SECRET`、`SE_STAFF_TOKEN`、可选的 `SE_BANK_*`）。
4. `systemctl stop se` → 备份 `/opt/se/se-server` 与旧 `dist` → 替换 → `chown root:root /opt/se/se-server` → `systemctl start se`。若数据库来自 v7（`members.email` 带 UNIQUE 约束），首次启动会保留数据并重建表以允许无邮箱账户；旧订单会补上新列默认值，旧会员首次访问 `#deposit` 时需重新提交订单才会生成定金单据。
5. 复验：`/api/health`、`/`、`/img/se-logo.png`、`/img/se-favicon.png`；游客访问 `/#journal` 被拦；通行密钥注册、退出、再登录（可发现凭据）、下单、员工按发票核定金、到访偏好保存与清除；配置 `SE_GOOGLE_*` 后验证 Google 回调跳转。
6. nginx 无需修改（单一 `location /` 代理到 `127.0.0.1:8090`，带 `X-Forwarded-Proto`、`X-Real-IP`）。

## 验收清单

- 无会话：首页弹窗可切换中英文、可关闭；深层 hash 被重定向回首页并要求登录；`/api/v1/content`、`/api/v1/media/*`、`/api/v1/calibration/hospitals` 等返回 401。
- 游客源码/构建产物中不含产品文案、医院名单、新闻、DOI、合作伙伴或示例档案（受保护内容只在 Go 二进制的 `content.json` / `hospitals.json` / `media/` 中）。
- 注册：通行密钥或 Google 完成；`#private` 显示注册会员、大写会员编号与登录方式。
- 标定预约：七步流程（标定项目 → 联系资料 → 造型与偏好 → 到访医院 → 核对预约 → 预约函 → 线下定价），预约意向（不含三问回答）经 `GET/PUT /api/v1/me/booking` 保存；线下定价页显示固定 US$1,000,000，并显示按实时汇率换算的人民币与比特币金额及汇率更新时间。
- 到访偏好：可选城市与月份、可保存与清除，清除后仍为定制会员且定金记录不变；版本不符 409。
- 隔离：另一账号看不到他人订单、定金、标定记录（404/403）；名片不包含联系方式。
- 退出：受限 DOM 清空、`/me` 401。

## 浏览器回归

```sh
npm install --no-save playwright
npx playwright install chromium
node passkey-live-test.cjs                           # 默认 BASE=http://localhost:8099
STAFF=<token> node flow-live-test.cjs                # 通行密钥注册 → 五步标定 → 员工核款 → 到访偏好 → 档案
BASE=http://localhost:8102 STAFF=<token> node regression.cjs   # 修复包 35 项本地回归
```

`passkey-live-test.cjs` 用 Chrome 虚拟认证器验证通行密钥注册、退出、再登录；`v18-regression.cjs` 覆盖七项导航、390px 移动端无溢出、72 篇论文阅读器、七步标定预约函与服务端持久化。每次运行需要全新数据库（本地启动命令：`SE_SITE_URL=http://localhost:8099 SE_WEBAUTHN_RP_ID=localhost`）。

## 说明与待业务确认

- `MEDIA.md` 记录公开报道照片的出处与授权提示；上线前需逐项核对合作关系、人物与摄影授权。
- 医院名单取自公开网站，未确认合作关系、接诊资格或全部检查能力；`hospitals.json` 更新后需重新构建后端。
- 银行收款账户通过 `SE_BANK_*` 配置，不在代码与页面中硬编码；转账核验目前由员工按发票手工核定，未接入银行对账。
- SecondEvolution 国际神经图谱团队为服务角色，资质、合作关系、服务范围与联系方式需在正式上线前核实。
- 身份凭据完全依赖 Google 或通行密钥：Google OAuth 与通行密钥均已配置（`SE_GOOGLE_CLIENT_ID`/`SE_GOOGLE_CLIENT_SECRET` 与 `SE_WEBAUTHN_RP_ID=secondevolution.cn`）；`SE_STAFF_TOKEN` 未配置时员工核款路由 403，配置后需 `systemctl restart se`。
- v18.4 开发包中的演示登录、模拟预约函下载、BTC 参考价与预览文案均已移除；标定联系资料与三问回答分离，回答仅保留在本次页面会话，不上传或持久化。
