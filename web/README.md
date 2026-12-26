# InfiniteChat Web

仿 Telegram Web 的聊天前端（React + Vite + 纯 CSS，无 UI 框架）。直接对接本仓库的 user / offline / redpacket / realtime 服务。

## 环境

- Node.js 18+（本机验证：Node 26 / npm 11）
- 后端服务：至少 `gateway`（10010）+ `user-api`；聊天需要 `realtime`（9101）+ `user-rpc`

## 启动

```bash
cd web
npm install
npm run dev
# 浏览器打开 http://127.0.0.1:5173
```

Vite 把 `/api` 代理到网关 `http://127.0.0.1:10010`。如果网关端口/地址不同：

```bash
VITE_GATEWAY_URL=http://127.0.0.1:8104 npm run dev   # 例如直连 user-api
```

WebSocket 默认直连 `ws://<当前host>:9101/ws/chat`，地址不同时用 `VITE_WS_BASE` 覆盖：

```bash
VITE_WS_BASE=ws://127.0.0.1:9101/ws/chat npm run dev
```

生产构建：

```bash
npm run build          # 输出 web/dist
npm run preview        # 本地预览构建产物
```

## 已实现的产品功能

- **登录 / 注册**：邮箱验证码（手机号用开发码）、密码登录、验证码登录；token 持久化在 localStorage
- **Telegram 风格布局**：左侧会话列表（聊天 / 联系人 / 申请三个标签），右侧消息区，深色主题、气泡、未读角标、圆形头像
- **聊天**：WebSocket 连接与心跳；单聊 / 群聊消息发送、发送者回显、失败标记；群聊显示发送者昵称与头像；离线/历史消息在打开会话时加载
- **联系人**：好友列表、群聊列表、搜索用户、发送好友申请；好友申请列表支持接受/拒绝
- **群聊**：创建群聊（勾选好友）、群成员列表、成员角色、退出群聊
- **系统通知**：未读数量、未读列表、标记已读 / 全部已读
- **红包**：聊天输入框旁发红包（普通/随机）；红包气泡点击后查看详情并领取
- **个人资料**：头像、昵称、个性签名、性别修改；修改密码；余额与余额明细；退出登录
- **好友管理**：好友资料、拉黑/解除拉黑、删除好友
- **群管理**：创建群、邀请好友、移出成员、修改群名称/群头像、转让群主、解散群、退出群
- **聊天增强**：发送图片/表情、加载更早的历史消息、WS 断线自动重连、系统通知实时刷新
- **会话安全**：token 过期自动用 refreshToken 续期

## 关于雪花 ID 精度

18 位雪花 ID 在 JS 里超过了 `Number.MAX_SAFE_INTEGER`。前端做了两层处理：

1. `src/api.js` 的 `encode` 用 `RawJson` 把需要 `int64` 的字段以原始数字写入 JSON，不经过 `Number`；
2. 响应解析 `parseJson` 在 `JSON.parse` 前把 16 位以上的整数改为字符串。

所以界面展示和请求参数里的 userId / sessionId / redPacketId 都是精确的，不会像直接用 `JSON.parse` 那样末位被舍入。

## 与后端现状相关的注意点

- 目前 WebSocket 握手用 `?userId=` 识别身份（前端同时附带 `token` 参数，为后续改用 token 鉴权预留）；消息体里仍会带 `senderId`。
- 登录不再把 `wsServerUri` 写入在线状态；在线状态由 realtime 在建立/断开 WebSocket 时维护，系统通知会实时推送给在线用户，离线用户落库后在通知列表查看。
- 好友/群资料在变更后会刷新缓存，邀请刚通过的好友入群已使用查库校验。
- 红包服务的 `sessionType` 已与 realtime 对齐：`0=单聊、1=群聊`（早期相反，现已统一）。
- 头像/群头像/聊天图片上传依赖 MinIO（`Minio.URL`）。MinIO 未启动时这些功能会提示获取上传地址失败，需要先启动 MinIO 并确保 bucket 存在。
- 创建群聊 `POST /api/group/`、红包详情 `GET /api/chat/redPacket/` 的路径带尾斜杠。
- 手机号验证码需要服务端配置 `Register.DevPhoneCode` 才能在开发环境使用。
