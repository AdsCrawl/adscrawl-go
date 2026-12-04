<p align="center">
  <a href="https://www.adscrawl.net/?utm_source=github&utm_medium=sdk&utm_campaign=adscrawl-go">
    <img src="assets/adscrawl-logo.svg" alt="AdsCrawl" width="360" />
  </a>
</p>

<p align="center"><strong>真实浏览器。结构化提取。截图与自动化。</strong></p>

<h1 align="center">Go SDK</h1>

用 Go 获取浏览器渲染后的 HTML、Markdown、结构化数据和 PNG 截图；需要交互时，可建立远程 CDP 会话或管理持久化云浏览器。

[官网](https://www.adscrawl.net/?utm_source=github&utm_medium=sdk&utm_campaign=adscrawl-go) · [API 文档](https://www.adscrawl.net/docs/) · [获取 API Key](https://app.adscrawl.net/register/?utm_source=go&utm_medium=sdk&utm_campaign=adscrawl-go) · [English](./README.md)

- Go 1.21+，运行时无第三方依赖。
- 使用 `context.Context` 控制取消和截止时间，HTTP 默认超时 160 秒。
- 类型化请求和响应、响应校验、错误信息脱敏。
- 不自动重试计费请求或创建浏览器。


> 本分支面向 0.2.0；注册表发布前请从此仓库构建/安装。已发布的 0.1.0 不支持最新截图、JSON 与云浏览器契约。详情见 [迁移说明](./MIGRATION.md)。

## 安装

```bash
go get github.com/AdsCrawl/adscrawl-go@latest
```

## 第一个请求

注册并创建 API Key，把它设置为服务端环境变量 `ADSCRAWL_API_KEY`，然后运行：

```go
package main

import (
    "context"
    "fmt"
    "log"

    adscrawl "github.com/AdsCrawl/adscrawl-go"
)

func main() {
    client, err := adscrawl.NewClient(adscrawl.Config{})
    if err != nil { log.Fatal(err) }
    result, err := client.Markdown(context.Background(), adscrawl.ContentOptions{
        PageOptions: adscrawl.PageOptions{URL: "https://www.adscrawl.net", WaitUntil: "domcontentloaded"},
    })
    if err != nil { log.Fatal(err) }
    fmt.Println(result)
}
```

仓库提供完整可运行的 [Markdown](./examples/markdown/main.go)、[截图](./examples/screenshot/main.go)、[结构化提取](./examples/extract/main.go)、[指纹](./examples/fingerprint/main.go)、[CDP](./examples/cdp/main.go) 和 [云浏览器](./examples/cloud-browser/main.go) 示例。

## API 一览

| 方法 | 返回结果 |
| --- | --- |
| `client.HTML(ctx, options)` | 渲染后的 HTML 字符串 |
| `client.Markdown(ctx, options)` | Markdown 字符串 |
| `client.Article(ctx, options)` | 提取的 `map[string]any`（建议使用 `JSON`） |
| `client.Screenshot(ctx, options)` | PNG 字节 |
| `client.SPA.Templates/Extract/Inspect` | 模板、提取结果和提取建议 |
| `client.CDP.Create/List/Close/GetVersion/LiveToken` | 远程浏览器会话 |
| `client.CloudBrowsers.List/Create/Get/Update/Start/Stop/Delete` | 持久化云浏览器 |

页面参数支持视口、时区、语言、Cookie、代理、托管地区和浏览器指纹。自定义 `Proxy` 与 `CountryCode` 不能同时设置。`PageOptions.TimeoutMS` 是远端浏览器任务超时，`Config.Timeout` 是整个 HTTP 请求的超时。

## 代理与指纹截图

指纹示例使用真实浏览器访问 [BrowserScan](https://www.browserscan.net/) 并保存为 `browserscan.png`。默认使用托管 `GLOBAL` 路由；设置 `ADSCRAWL_PROXY_SERVER` 后改用自定义代理。需要认证时，再同时设置 `ADSCRAWL_PROXY_USERNAME` 和 `ADSCRAWL_PROXY_PASSWORD`。

```bash
go run ./examples/fingerprint
```

同样的浏览器流程也可访问 [Pixelscan](https://pixelscan.net/) 和 [IPhey](https://iphey.com/)；实际检测结果请以站点当前页面为准。

## 远程 CDP 与云浏览器

[CDP 示例](./examples/cdp/main.go)演示创建会话、发现 WebSocket 信息并关闭会话。`CDPBaseURL` 带有密钥，不要写入日志；`GetVersion` 不会转发 API Key。需要点击、输入等交互时，可将该 URL 交给兼容 CDP 的浏览器自动化库。

先创建保存的配置，再调用 start。代理、Cookie、指纹放在 create/update 的 browserSettings 中，启动时传空参数即可。旧 launch 已移除，SDK 会直接提示迁移。

启动结果可同时提供签名 CDP 链接与 Live 地址。CDP 链接为空时检查 cdpErrorCode 并重新获取 endpoint，不要重复启动。Live 需要拥有者登录；可实时查看 Agent 操作，并人工完成登录或验证码。关闭 CDP 或 Live 不会停止实例。

stop 返回 stopping 表示仍在关闭，需查询到 stopped 后才确认释放。配置在停止后保留，delete 只能删除已停止的配置。列表与详情返回摘要，不保证包含 browserSettings。

完整的创建、启动与确认停止示例：[examples/cloud-browser/main.go](./examples/cloud-browser/main.go)。新增筛选参数、CDP endpoint、文件 lease 接口与多格式采集见 [0.2 迁移说明](./MIGRATION.md)。

## 错误与配置

默认读取 `ADSCRAWL_API_KEY`。API 地址优先读取 `ADSCRAWL_BASE_URL`，然后是 `ADSCRAWL_API_URL`，最后使用 `https://api.adscrawl.net`。错误类型包括 `*adscrawl.APIError`、`*adscrawl.TimeoutError`、`*adscrawl.ConnectionError` 和 `*adscrawl.ResponseError`。API 错误正文会对凭证做脱敏。请求取消或超时不代表远端浏览器工作已经停止。

## 开发与发布

```bash
go test ./...
go vet ./...
```

测试只使用本地模拟响应，不消耗 AdsCrawl 额度。Go 包由公开 Git 仓库的版本标签发布，详见 [RELEASING.md](./RELEASING.md)。

## 许可证

MIT
