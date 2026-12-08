# Sakura Web · JLPT 学习平台

这是与提供的 `sakura/server` Go API 配套的 Vue 3 前端。将本目录直接放到项目根目录的 `web/`，不需要修改后端源码或数据库。

## 1. 技术栈

- Vue 3 + Composition API (`<script setup>`)，JavaScript / Vite。
- Vue Router：登录路由守卫、页面路由和历史记录。
- 原生 Fetch、HTML Audio、CSS，无额外 UI 框架或状态管理库。
- Nginx：生产静态文件、SPA 路由回退、同源反向代理。

## 2. 本地运行

建议 Node.js 22 LTS（至少 20.19）。在已启动 Go API（默认 127.0.0.1:8080）的环境中：

```bash
cd web
cp .env.example .env
npm install
npm run dev
```

浏览器访问 `http://localhost:5173`。如果使用远程开发容器或 Coder，则打开转发的 5173 端口地址。`.env` 中的 `BACKEND_URL` 必须是 **Vite 进程所在环境** 可以访问的地址，而不是浏览器地址。Go 在其他容器中运行时，需要让 Go 监听 `0.0.0.0:8080`，并配置可访问的服务名/IP。

```bash
npm test           # Node 自带测试工具，不依赖 Vue 安装
npm run build      # 构建到 dist/
npm run preview    # 本地预览，仍使用同一后端代理配置
```

本次交付环境无法解析 registry.npmjs.org，未成功安装 npm 依赖，因此没有生成 package-lock.json 或 dist/，也未实际运行浏览器或 Go/PostgreSQL 联调。首次成功安装后建议将 package-lock.json 一并提交，以便后续用 npm ci 重现依赖。已通过 Node 单元测试、API 请求模拟测试以及 JavaScript/Vue script 部分语法检查；这些测试不能替代 Vue 模板编译或真实联调。

## 3. Docker 部署

本目录含 Dockerfile 和 nginx.conf。假设现有根目录 compose 的 Go 服务名是 `api`，使用如下增量配置（保留你现有的数据库、环境变量、卷和后端配置，不要覆盖整个文件）：

```yaml
services:
  api:
    environment:
      LISTEN_ADDR: 0.0.0.0:8080
      # 保留原有 DATABASE_URL、MEDIA_ROOT 等配置
  web:
    build: ./web
    ports:
      - "5173:80"
    depends_on:
      - api
```

若后端服务名称不是 `api`，请同时修改 `web/nginx.conf` 中的两个 `proxy_pass` 及 compose 的 depends_on。两者必须在同一可互通的 Docker 网络内。Nginx 容器默认在启动时解析上游名称，需要先启动 API 服务。部署到公网时务必配置 HTTPS；源码默认以同源方式转发 API，不需要后端添加 CORS。开发阶段勿向不可信网络暴露端口。

```bash
docker compose up -d --build web
```

## 4. 功能与后端对应关系

| 页面 | API（以下均为 /api/v1 相对路径） |
|---|---|
| 注册、登录、退出 | POST /auth/register、/auth/login、/auth/logout |
| 用户与等级 | GET /me；PATCH /me/target-level |
| 题型字典 | GET /question-types |
| 模拟、真题列表 | GET /papers?kind=mock 或 past；支持 year/month |
| 五种练习创建 | POST /attempts（specialized / mistakes / favorites / mock_exam / past_exam） |
| 练习详情 | GET /attempts/{id} |
| 作答 | PUT /attempts/{id}/items/{item}/answer（option_id） |
| 交卷与结果 | POST /attempts/{id}/submit；GET /attempts/{id}/result |
| 题目收藏 | GET /me/favorites；PUT/DELETE /me/favorites/{question_id} |
| 错题本 | GET /me/mistakes；PATCH /me/mistakes/{question_id}（resolved） |
| 练习记录 | GET /me/attempts |
| 学习统计 | GET /me/statistics（level、mode、skill） |
| 音频、图片、字幕 | GET /media/{asset_id}（Bearer 鉴权） |

## 5. 关键业务设计

- 注册完成后调用登录接口；Bearer Token 保存在 sessionStorage（刷新可恢复，关闭标签页后通常需要重新登录）。后端会话本身的生命周期不变。401 清除会话；登录失败不会触发全局退出。
- 目标等级由后端账号控制；前端切换等级时刷新题型、试卷和个人题库。旧练习不因等级变化而改变。当前后端的收藏列表仅返回当前等级，所以跨等级旧练习不保证能显示收藏已有状态（仍可幂等添加）。统计跨等级时未取得的题型名称使用 type_code。
- 专项训练默认选听力能力，可切换全部/词汇/语法/阅读。题量上限 1–100，后端选择实际题数。
- 专项、错题、收藏训练：先选择再确认答案，服务端立即判分，之后锁定题目；不在前端判断正确性。
- 模拟、真题：选择即调用保存接口；分段开放时允许修改，未开放题目不会由接口下发。时间使用 attempt_sections.started_at / deadline_at，前端每秒显示倒计时、边界自动刷新、通常每 15 秒同步一次。最终由后端在读取详情时自动结算；离开页面不会暂停。前端倒计时依赖客户端时钟，建议设备启用自动时间同步，最终是否接受答案以后端为准。
- 答题卡使用 attempt item ID 提交；选项提交 option.id 而非 source_no；收藏与错题操作使用 question_id。空选项文字用原始编号展示，兼容听力中没有印刷选项文字的题。
- 音频通过带 Authorization 的 fetch 取得 Blob，再交给 audio 标签；不将 token 放在 URL。按 start_ms/end_ms 限定播放区间；同一个作答页面缓存最多 2 个音频资源、总缓存上限 64 MiB，并在离开页面时清理。首次需要完整下载文件，超大资源不能做到原生按需流式加载；若未来需要大规模听力资源，建议另行设计经过鉴权的 Range 流式访问。当前音频区间限制是客户端功能，不是防作弊安全边界。考试模式未限制重听次数，因为现有后端未定义此规则。
- 阅读材料支持现有 demo 中的 `[{"type":"text","text":"..."}]`，也兼容字符串、text/content 字段及通用 JSON 文本回退。题干和字幕纯文本展示，不执行 HTML。`questions.presentation` 在当前后端未规定结构，本版不实现未知的富文本/特殊布局。字幕文件按文本展示，不实现逐字同步。
- 统计基于服务端已交卷记录。正确率 = 正确数 / 总题数；未答计入总数。不会伪造 JLPT 官方换算分。
- 后端没有题库管理、单题独立详情、按指定错题 ID 创建训练、取消已答选项等 API，本版未伪造这些操作。错题标记掌握为用户手动操作，重新答对不自动删除错题。

## 6. 建议真实联调步骤

1. 在测试数据库启动后端 `go run ./cmd/api -demo`（在 server 目录执行，先配置 DATABASE_URL）。当前 seed 只提供 N3 原创阅读体验卷（2 题，无听力音频）。
2. 注册 N3 用户，选择模拟考试，打开体验卷。两题正确答案均是原题编号 2；故意答错一题、收藏一题后交卷。
3. 确认结果、错题本、收藏夹、学习统计和历史记录正确；从历史继续未交卷练习。
4. 通过专项训练选择阅读验证逐题判分；切回听力专项时若还未导入听力题库，后端应返回无符合条件的题目。切换 N2 验证列表按等级刷新。
5. 导入实际带 audio、image 或 subtitle 的听力材料，验证鉴权下载、切片播放、答案隐藏、交卷后字幕及原文展示。对多分段试卷验证前一段截止、后一段开放以及最终自动交卷。

## 7. 目录

```text
web/
├── src/
│   ├── api/client.js           # API 请求封装
│   ├── stores/auth.js          # 登录会话
│   ├── components/            # 通用状态、材料和鉴权媒体组件
│   ├── views/                 # 登录、首页、试卷、训练、作答、复习、历史、统计
│   ├── utils/                 # 时间、题型、正确率、音频缓存
│   ├── App.vue                # 全局布局
│   ├── router.js              # 路由
│   ├── main.js                # 入口
│   └── style.css              # 响应式样式
├── tests/                     # Node 逻辑与接口模拟测试
├── .env.example
├── package.json
├── vite.config.js
├── index.html
├── Dockerfile
├── nginx.conf
└── README.md
```
