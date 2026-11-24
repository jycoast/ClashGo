# 代码结构与维护约定

ClashGo 使用 Go package 形成编译期边界。根目录保留 MyGo 所需的启动入口及打包配置，功能代码放在 `internal` 中。

`desktop` 只依赖自己定义的 `Backend` 接口和 `model`，不导入业务服务、内核、存储或系统代理的具体实现。`main.go` 把 `application.Service` 注入 UI，同时把 `core.Engine` 和 `systemproxy.Manager` 注入业务服务。新增页面时，先确定所需业务操作，再扩展接口与服务；不要在视图中读取文件、请求内核或调用系统 API。

`application.Service` 的互斥锁统一协调用户命令、后台刷新和退出，负责恢复代理后再结束内核。`core.Engine` 由该服务独占，调用方应串行使用；进程退出通知及日志缓冲自行同步。视图状态只在 UI 线程修改，后台结果经 `Window.Update` 回传。轮询保留代次检查，避免旧结果覆盖刚完成的用户操作。

测试与被测包放在一起：UI 使用 MyGo Tester 和模拟 Backend；业务流程使用模拟 Core / Proxy；平台恢复算法使用内存驱动；业务集成测试另外覆盖模拟进程与真实内置内核。测试不会改动真实系统代理。修改共享状态时，在具有 C 编译器的环境中补跑 `go test -race ./...`。

内置内核资源位于 `internal/bundled/resources/windows-amd64`，通过 `go:embed` 编译进程序。该目录中的固定版本二进制、许可证和源码属于构建输入，不应被 `.gitignore` 当作输出排除。更新工具应从仓库根目录运行；版本、摘要、资源与生成的 manifest 必须一起更新。

本次调整保留 `%APPDATA%\ClashGo` 下的文件名、JSON 字段、配置格式和内核缓存路径。目录重构不需要迁移用户数据。
