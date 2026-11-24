# ClashGo

使用 MyGo 原生 UI 构建的 Clash客户端。支持如下功能：

一、订阅与配置管理
- **本地 YAML 导入**：支持直接加载本地 YAML 格式的配置文件。
- **URL 订阅导入**：支持通过订阅链接拉取远程配置。
- **手动更新**：订阅内容不自动刷新，需用户手动触发更新。
- **配置校验**：导入或更新后对配置文件进行合法性校验，避免无效配置导致内核无法启动。

二、内核控制
- **启动 / 停止**：可手动控制代理内核的运行状态。
- **运行配置固定**：
  - 仅监听本机（不对外暴露端口，保证安全性）；
  - 关闭 TUN 模式（不接管系统全局网络层）；
  - 关闭额外入站（不开放除默认之外的入站端口/协议）。

三、代理策略与路由
- **策略组节点切换**：可在策略组内手动选择/切换具体代理节点。
- **三种运行模式**：
  - 规则模式：按规则分流（部分走代理、部分直连）；
  - 全局模式：所有流量统一走代理；
  - 直连模式：不走代理，全部直接访问。

四、运行状态监控
- **实时速率**：展示当前上传/下载的实时流量速率。
- **连接查看与关闭**：可查看当前活动连接列表，并手动关闭指定连接。
- **内核日志**：实时查看内核运行日志，便于排查问题。

## 目录与维护

UI、业务服务、内核、系统代理、配置解析及文件存储分别位于独立的 internal 包中；UI 通过 Backend 接口调用业务服务。

```text
main.go                       主程序入口
internal/
  desktop/                    MyGo 界面、页面状态、异步调度与托盘
    state.go                  UI 的 Backend 接口及启动信息
    actions.go                用户操作与结果回传
    polling.go                定时刷新与过期结果过滤
    *_view.go                 按页面拆分的视图
  application/                业务流程与并发控制
    service.go                Core / Proxy 接口、依赖注入与设置
    lifecycle.go              启动、停止及失败清理
    profiles.go               导入、校验和保存配置
    proxy.go                  系统代理开关
    status.go                 状态聚合与异常恢复
    commands.go               节点、模式和连接操作
  core/                       Mihomo 进程及控制 API
    engine.go                 引擎状态、路径解析及配置校验
    lifecycle.go              进程启动、健康检查和停止
    controller.go             HTTP API 通信
    process_windows.go        隐藏子进程窗口和 Windows Job Object
  systemproxy/                代理恢复记录和操作系统适配
  profile/                    订阅读取与运行 YAML 生成
  storage/                    临时文件写入与替换
  model/                      不依赖 UI 的设置及状态数据
  bundled/                    内置内核释放、校验、固定版本信息及资源
tools/fetch-mihomo/            校验并更新内置内核和对应源码
examples/                     不含凭据的示例配置
resources/                    客户端图标等 MyGo 打包资源
```

## 构建与验证

Go语言版本：Go 1.27.4 或更高兼容版本

执行 `go tool mygo dev` 启动开发模式。

```powershell
go tool mygo build -platform windows/amd64 -skip-installer -o build/integrated
$env:CGO_ENABLED = '0'
go test ./...
go tool mygo vet .
```
