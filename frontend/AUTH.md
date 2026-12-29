# SecondEvolution ID · React 与 Go 认证交接

## 运行方式

- 独立 HTML、npm run dev、npm run build:preview 用于离线或本地评审。每个入口在本标签页内各有一个独立的示例会员。先注册，退出后选择同一方式登录。刷新后清空。页面不会连接 Google、创建设备密钥或保存用户身份资料。
- npm run dev:server 和 npm run build 启用服务端认证客户端。未配置 API 时，身份验证失败且无法进入会员内容。部署在 HTTPS 固定域名下，由同一域名的 /api/ 代理到 Go。联调模式的模拟转账按钮已关闭。会员内容、活动和产品仍沿用原型素材，公开上线前按 README.md 完成受限资源隔离和后端鉴权。
- 认证 UI 在 src/AccessPanel.jsx 与 src/access.css。src/auth.js 封装请求、通行密钥编解码和错误处理。src/main.js 恢复会话、处理退出与返回原页面。单独替换 UI 不会改变业务权限。

## 接口契约

前端 POST 请求统一发送 JSON，并附 X-SE-Request 值 web。由服务端校验预期 Origin、内容类型、会话、CSRF 和频率限制。除 Google 的站外授权跳转外，API 均须同源，禁止跳转至登录页。敏感响应禁止共享缓存。身份票据放在 Secure、HttpOnly、SameSite=Lax 的会话 Cookie 中，登录时轮换，退出时注销。

| 方法与路径 | 请求与响应 |
| --- | --- |
| GET /api/me | 无会话返回 401。有会话返回会员对象。页面加载以及通行密钥验证后调用 |
| POST /api/auth/google/start | 接收 intent、route、locale。返回带短时 state 的 authorizationUrl |
| GET /api/auth/google/callback | 仅由 Go 处理授权回调。核验后设置会话并返回站内页面 |
| POST /api/auth/passkey/register/begin | 接收空对象，返回 flowId 和 WebAuthn 创建选项 publicKey |
| POST /api/auth/passkey/register/finish | 接收 flowId、credential，核验通过后创建会员、设置会话，返回 204 |
| POST /api/auth/passkey/login/begin | 接收空对象，返回 flowId 和 WebAuthn 登录选项 publicKey |
| POST /api/auth/passkey/login/finish | 接收 flowId、credential，验证后设置会话并返回 204 |
| POST /api/auth/logout | 接收空对象，撤销会话并清理 Cookie，返回 204 |

会员对象样例

```json
{"id":"82AC75D2194F35B1781DA3A95BC882DA","displayName":"Alex","tier":"registered","canopy":0}
```

id 为独立、随机、稳定的 32 位大写十六进制展示编号。displayName 可由后端分配化名。tier 只接受 registered 或 bespoke。定制会员必须返回已购买的 canopy，0 为全景、1 为宽幅、2 为环形。所有权益以服务端为准。首个账户一律为注册会员。定金真实到账后才在原账户升级，保持会员编号。不要将不同入口的账户按邮箱、称呼或浏览器自动合并。正式版如允许增加登录方式，需要先重新验证现有身份，再验证新凭证的所有权。

## Google

1. 在 Google Cloud 设置 Web 应用 OAuth 客户端和精确的 HTTPS 回调地址。客户端密钥仅放在 Go 服务端。前端提交的 intent 为 register 或 login，locale 为 zh-CN 或 en，route 是站内路由名。后端按白名单保存目标页面，并生成一次性的 state、nonce、PKCE S256 和短期浏览器绑定记录。
2. 返回 https://accounts.google.com/o/oauth2/v2/auth 下的授权地址，响应类型为 code。仅请求登录需要的最少范围。网页跳转到 Google，本站不收集 Google 密码或代替 Google 核验用户。
3. Go 校验 state、会话及有效期，单次使用授权码并核验 ID Token 的签名、签发人、受众、期限及 nonce。凭证主键使用规范化的签发人和 sub。注册时防止重复建号，登录时不得自动创建陌生账号。
4. 回调跳回站内已核准的路由，如 /?lang=en#private。用户取消时可返回 /?auth_error=cancel#private。不可将授权码、令牌或错误详情追加到页面 URL。身份核验成功后才允许 GET /api/me 返回有效会员。

## 通行密钥

- Go 可使用 go-webauthn/webauthn 管理注册和登录。绑定固定 RP ID 与精确允许的来源。每次产生独立随机 challenge，服务端保存短时、一次性、与当前浏览器及用途绑定的 flowId。
- 注册由后端生成独立的 user.id 和可辨识的非敏感 user.name、displayName，无需会员输入邮箱或手机号。创建可发现凭证，要求用户验证，默认不要求设备证明。完成验证之前不可激活账号。
- 登录允许凭证发现，按凭证 ID 和 userHandle 匹配同一账户，验证 challenge、来源、RP ID、签名和用户验证标志。注册与登录的 finish 均需验证，拒绝重复提交、跨账户使用和过期挑战。后端保存公钥、凭证 ID 与必要的状态。不要上传或存储设备解锁信息。
- WebAuthn JSON 中的二进制字段采用无填充 Base64URL。客户端使用浏览器内置转换方法，较旧浏览器有基础字段兼容处理。用户取消时可重试。当前没有跨账号合并、恢复及绑定备用密钥的正式服务，定制会员上线前需另行落实恢复策略和高风险操作复核。
- 会员登录不代表已授权接触健康数据。联系渠道应在需要安排服务时经本人确认，不依赖登录方式或公开会员名片。

## 验收

使用 README 的预览测试。以下测试单独运行，需安装 Playwright Chromium。测试用本机 WebAuthn 虚拟认证器、模拟接口和拦截的 Google 跳转，不使用真实身份。它不验证 Google 真实回调或 Go 服务端验签逻辑。

```sh
npm run build
npm run preview -- --host localhost --port 4174 --strictPort
```

另一终端执行

```sh
node auth.server.test.cjs http://localhost:4174/
```

生产验收还需覆盖 Google 真机注册、重复注册、拒绝访问、WebAuthn 跨设备登录、密钥丢失、回调重放防护、会话失效与后端访问控制。

## 官方资料

- [OpenID Connect for Google](https://developers.google.com/identity/openid-connect/openid-connect)
- [Google Identity 品牌规范](https://developers.google.com/identity/branding-guidelines)
- [Web Authentication](https://www.w3.org/TR/webauthn-3/)
- [go-webauthn](https://github.com/go-webauthn/webauthn)

